package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

const maxUploadBytes = 20 << 20

var safeDocStemRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func sanitizeDocStem(filename string) string {
	base := filepath.Base(strings.TrimSpace(filename))
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	folded := normalization.Fold(stem)
	clean := strings.Trim(safeDocStemRe.ReplaceAllString(folded, "_"), "_")
	if clean == "" {
		return "document"
	}
	return strings.ToLower(clean)
}

func writeFileAtomic(dir, filename string, data []byte) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".upload-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, filepath.Join(dir, filename)); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func (s *server) uploadDocument(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
	deadline(w, ingestTimeout+time.Minute)
	if !s.fullAccess(pr) {
		s.cnt.IngestDenied.Add(1)
		writeJSON(w, http.StatusForbidden, errBody{Error: "vai của bạn không được phép tải lên tài liệu", Fault: contracts.FaultPolicy})
		return
	}
	tmu := s.tenantIngestMutex(pr.TenantID)
	if !tmu.TryLock() {
		writeJSON(w, http.StatusConflict, errBody{Error: "đang có một lần nạp hoặc tải lên khác; thử lại sau", Fault: contracts.FaultData})
		return
	}
	defer tmu.Unlock()

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+64*1024)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, errBody{Error: "tệp tải lên vượt quá giới hạn 20MB", Fault: contracts.FaultInput})
			return
		}
		writeJSON(w, http.StatusBadRequest, errBody{Error: "yêu cầu phải là multipart/form-data chứa trường file (tối đa 20MB)", Fault: contracts.FaultInput})
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{Error: "thiếu trường file trong yêu cầu tải lên", Fault: contracts.FaultInput})
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxUploadBytes+1))
	if err != nil || len(data) > maxUploadBytes {
		writeJSON(w, http.StatusRequestEntityTooLarge, errBody{Error: "tệp tải lên vượt quá giới hạn 20MB", Fault: contracts.FaultInput})
		return
	}

	job, err := s.jobs.Create(pr.TenantID, hdr.Filename)
	if err != nil {
		writeJSON(w, contracts.HTTPStatus(err), errBody{Error: err.Error(), Fault: contracts.FaultOf(err)})
		return
	}
	s.jobs.MarkRunning(pr.TenantID, job.ID)

	pdfReader := ingestion.PdfToText{}
	parser := BuildTieredParser(s.enterpriseCfg, func(p string) (string, error) {
		return pdfReader.PDFTextContext(r.Context(), p)
	})
	md, dryRunRep, err := parser.Parse(r.Context(), hdr.Filename, data)
	if err != nil {
		s.jobs.MarkFailed(pr.TenantID, job.ID, err.Error())
		writeJSON(w, http.StatusBadRequest, errBody{Error: err.Error(), Fault: contracts.FaultInput})
		return
	}
	if dryRunRep.Status == rag.IngestRed {
		reason := strings.Join(dryRunRep.BlockReasons, "; ")
		if reason == "" {
			reason = "tệp không đạt cổng kiểm tra chất lượng đầu vào"
		}
		s.jobs.MarkFailed(pr.TenantID, job.ID, reason)
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":         reason,
			"fault":         contracts.FaultInput,
			"ingest_report": dryRunRep,
		})
		return
	}

	docStem := sanitizeDocStem(hdr.Filename)
	docsDir := filepath.Join(s.app.tenantDir(), "docs")
	targetPath := filepath.Join(docsDir, docStem+".md")
	prevData, prevErr := os.ReadFile(targetPath)
	if err := writeFileAtomic(docsDir, docStem+".md", []byte(md)); err != nil {
		s.jobs.MarkFailed(pr.TenantID, job.ID, err.Error())
		writeJSON(w, http.StatusInternalServerError, errBody{Error: "không ghi được tệp Markdown đã chuyển đổi", Fault: contracts.FaultCode})
		return
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), ingestTimeout)
	defer cancel()
	if _, err := s.app.ingest(ctx); err != nil {
		if prevErr == nil {
			_ = writeFileAtomic(docsDir, docStem+".md", prevData)
		} else {
			_ = os.Remove(targetPath)
		}
		_, msg := traces.SanitizeError(err)
		s.jobs.MarkFailed(pr.TenantID, job.ID, msg)
		writeJSON(w, contracts.HTTPStatus(err), errBody{Error: msg, Fault: publicFault(contracts.FaultOf(err))})
		return
	}

	doneJob, _ := s.jobs.MarkCompleted(pr.TenantID, job.ID, docStem, dryRunRep.TotalChunks)
	writeJSON(w, http.StatusOK, map[string]any{
		"job":           doneJob,
		"markdown":      md,
		"reloaded":      true,
		"ingest_report": dryRunRep,
	})
}

func (s *server) jobGet(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
	id := r.PathValue("id")
	job, ok := s.jobs.Get(pr.TenantID, id)
	if !ok {
		writeJSON(w, http.StatusNotFound, errBody{Error: "không tìm thấy tác vụ nạp với mã này", Fault: contracts.FaultInput})
		return
	}
	writeJSON(w, http.StatusOK, job)
}
