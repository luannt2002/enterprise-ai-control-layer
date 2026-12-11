package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

const maxUploadBytes = 20 << 20

var safeDocStemRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func sanitizeDocStem(filename string) string {
	base := filepath.Base(strings.TrimSpace(filename))
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	clean := strings.Trim(safeDocStemRe.ReplaceAllString(stem, "_"), "_")
	if clean == "" {
		return "document"
	}
	return strings.ToLower(clean)
}

func (s *server) uploadDocument(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
	deadline(w, ingestTimeout+time.Minute)
	if !s.fullAccess(pr) {
		s.cnt.IngestDenied.Add(1)
		writeJSON(w, http.StatusForbidden, errBody{Error: "vai của bạn không được phép tải lên tài liệu", Fault: contracts.FaultPolicy})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+4096)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{Error: "yêu cầu phải là multipart/form-data chứa trường file (tối đa 20MB)", Fault: contracts.FaultInput})
		return
	}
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

	md, err := rag.ConvertBytesToMarkdown(hdr.Filename, data)
	if err != nil {
		s.jobs.MarkFailed(pr.TenantID, job.ID, err.Error())
		writeJSON(w, http.StatusBadRequest, errBody{Error: err.Error(), Fault: contracts.FaultInput})
		return
	}

	docStem := sanitizeDocStem(hdr.Filename)
	docsDir := filepath.Join(s.app.tenantDir(), "docs")
	if err := os.MkdirAll(docsDir, 0o750); err != nil {
		s.jobs.MarkFailed(pr.TenantID, job.ID, err.Error())
		writeJSON(w, http.StatusInternalServerError, errBody{Error: "không tạo được thư mục lưu tài liệu", Fault: contracts.FaultCode})
		return
	}
	target := filepath.Join(docsDir, docStem+".md")
	if err := os.WriteFile(target, []byte(md), 0o600); err != nil {
		s.jobs.MarkFailed(pr.TenantID, job.ID, err.Error())
		writeJSON(w, http.StatusInternalServerError, errBody{Error: "không ghi được tệp Markdown đã chuyển đổi", Fault: contracts.FaultCode})
		return
	}

	reloaded := false
	if s.ingestMu.TryLock() {
		defer s.ingestMu.Unlock()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), ingestTimeout)
		defer cancel()
		if _, err := s.app.ingest(ctx); err != nil {
			_, msg := traces.SanitizeError(err)
			s.jobs.MarkFailed(pr.TenantID, job.ID, msg)
			writeJSON(w, contracts.HTTPStatus(err), errBody{Error: msg, Fault: publicFault(contracts.FaultOf(err))})
			return
		}
		reloaded = true
	}

	doneJob, _ := s.jobs.MarkCompleted(pr.TenantID, job.ID, docStem, len(strings.Split(strings.TrimSpace(md), "\n\n")))
	writeJSON(w, http.StatusOK, map[string]any{
		"job":      doneJob,
		"markdown": md,
		"reloaded": reloaded,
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
