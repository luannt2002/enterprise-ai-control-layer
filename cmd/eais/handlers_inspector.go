package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	inspectorui "github.com/luannt2002/enterprise-ai-control-layer/ui/inspector"
)

func (s *server) inspectorUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, inspectorui.LiveWorkbenchHTML)
}

func (s *server) inspectIngest(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
	if !s.fullAccess(pr) {
		writeJSON(w, http.StatusForbidden, errBody{Error: "vai của bạn không được phép kiểm tra tài liệu", Fault: contracts.FaultPolicy})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+64*1024)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, errBody{Error: "tệp vượt quá giới hạn 20MB", Fault: contracts.FaultInput})
			return
		}
		writeJSON(w, http.StatusBadRequest, errBody{Error: "yêu cầu phải là multipart/form-data chứa trường file", Fault: contracts.FaultInput})
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{Error: "thiếu trường file", Fault: contracts.FaultInput})
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxUploadBytes+1))
	if err != nil || len(data) > maxUploadBytes {
		writeJSON(w, http.StatusRequestEntityTooLarge, errBody{Error: "tệp vượt quá giới hạn 20MB", Fault: contracts.FaultInput})
		return
	}

	start := time.Now()
	pdfReader := ingestion.PdfToText{}
	parser := BuildTieredParser(s.enterpriseCfg, func(p string) (string, error) {
		return pdfReader.PDFTextContext(r.Context(), p)
	})
	md, _, err := parser.Parse(r.Context(), hdr.Filename, data)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{Error: err.Error(), Fault: contracts.FaultInput})
		return
	}
	stem := sanitizeDocStem(hdr.Filename)
	doc := rag.Document{
		ID:     stem,
		Title:  hdr.Filename,
		Tenant: string(pr.TenantID),
		ACL:    []string{"*"},
		Body:   md,
	}
	if ctxer := BuildAutoContextualizer(nil); ctxer != nil {
		doc = ctxer.Enrich(r.Context(), doc)
	}
	inspect := rag.InspectDocument(doc, 200)
	preview := md
	if utf8.RuneCountInString(preview) > 4000 {
		preview = string([]rune(preview)[:4000]) + "\n..."
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"filename":         hdr.Filename,
		"format":           strings.ToLower(strings.TrimPrefix(filepath.Ext(hdr.Filename), ".")),
		"raw_bytes":        len(data),
		"elapsed_ms":       time.Since(start).Milliseconds(),
		"inspect":          inspect,
		"markdown_preview": preview,
	})
}

func (s *server) inspectEvidence(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
	ctx, cancel := context.WithTimeout(r.Context(), s.askTimeout)
	defer cancel()
	var req evidenceRequest
	if status, err := decodeStrict(w, r, &req, "text, k"); err != nil {
		writeJSON(w, status, errBody{Error: err.Error(), Fault: publicFault(contracts.FaultInput)})
		return
	}
	switch n := utf8.RuneCountInString(strings.TrimSpace(req.Text)); {
	case n == 0 || n > pipeline.MaxTextRunes:
		writeJSON(w, http.StatusBadRequest, errBody{Error: fmt.Sprintf("text phải có 1–%d ký tự", pipeline.MaxTextRunes), Fault: publicFault(contracts.FaultInput)})
		return
	case req.K < 0 || req.K > maxEvidenceK:
		writeJSON(w, http.StatusBadRequest, errBody{Error: fmt.Sprintf("k phải trong 0–%d (0 = %d)", maxEvidenceK, defaultEvidenceK), Fault: publicFault(contracts.FaultInput)})
		return
	case req.K == 0:
		req.K = defaultEvidenceK
	}
	name := s.app.rt.KnowledgeFallback
	if name == "" {
		writeJSON(w, http.StatusNotFound, errBody{Error: "pack chưa khai ý định tri thức (knowledge_fallback)"})
		return
	}
	start := time.Now()
	ev, rep, err := s.app.askFor(s.app.dataVersionNow()).Evidence(ctx, pr, name, req.Text, req.K)
	if err != nil {
		fault, _ := traces.SanitizeError(err)
		writeJSON(w, contracts.HTTPStatus(err), errBody{Error: "không lấy được đoạn tài liệu", Fault: publicFault(fault)})
		return
	}
	if ev == nil {
		ev = []contracts.Evidence{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"raw_query":  req.Text,
		"elapsed_ms": time.Since(start).Milliseconds(),
		"evidence":   ev,
		"report": map[string]any{
			"query":    rep.Query,
			"path":     rep.Path,
			"added":    rep.Added,
			"tables":   rep.Tables,
			"silence":  rep.Silence,
			"floored":  rep.Floored,
			"beyond":   rep.Beyond,
			"restored": rep.Restored,
		},
	})
}

func (s *server) inspectVerify(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
	if !s.fullAccess(pr) {
		writeJSON(w, http.StatusForbidden, errBody{Error: "vai của bạn không được phép xác minh luồng", Fault: contracts.FaultPolicy})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+64*1024)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{Error: "yêu cầu phải là multipart/form-data chứa trường file", Fault: contracts.FaultInput})
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{Error: "thiếu trường file", Fault: contracts.FaultInput})
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxUploadBytes+1))
	if err != nil || len(data) > maxUploadBytes {
		writeJSON(w, http.StatusRequestEntityTooLarge, errBody{Error: "tệp vượt quá giới hạn 20MB", Fault: contracts.FaultInput})
		return
	}

	t0 := time.Now()
	pdfReader := ingestion.PdfToText{}
	parser := BuildTieredParser(s.enterpriseCfg, func(p string) (string, error) {
		return pdfReader.PDFTextContext(r.Context(), p)
	})
	md, dry, err := parser.Parse(r.Context(), hdr.Filename, data)
	parseMs := time.Since(t0).Milliseconds()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{Error: err.Error(), Fault: contracts.FaultInput})
		return
	}

	t1 := time.Now()
	stem := sanitizeDocStem(hdr.Filename)
	doc := rag.Document{ID: stem, Title: hdr.Filename, Tenant: string(pr.TenantID), ACL: []string{"*"}, Body: md}
	if ctxer := BuildAutoContextualizer(nil); ctxer != nil {
		doc = ctxer.Enrich(r.Context(), doc)
	}
	ins := rag.InspectDocument(doc, 100)
	chunkMs := time.Since(t1).Milliseconds()

	var brokenTbl, ghost, oversized, dup int
	for _, d := range ins.Audit.Defects {
		switch d.Code {
		case rag.DefectBrokenTableHeader:
			brokenTbl++
		case rag.DefectGhostHeading:
			ghost++
		case rag.DefectOversizedChunk:
			oversized++
		case rag.DefectDuplicateChunk:
			dup++
		}
	}

	query := strings.TrimSpace(r.FormValue("query"))
	vIn := validation.PipelineVerifyInput{
		DocumentID: stem,
		Query:      query,
		Parse: &validation.ParseVerifyInput{
			RawBytes:          len(data),
			ParsedRunes:       utf8.RuneCountInString(md),
			Coverage:          ins.Scorecard.Coverage,
			DefangedInjection: ins.DryRun.Sanitize.DefangedInjection,
			Blocked:           dry.Status == rag.IngestRed,
			DurationMs:        parseMs,
		},
		Chunk: &validation.ChunkVerifyInput{
			TotalChunks:        ins.Scorecard.TotalChunks,
			TinyChunks:         ins.Scorecard.TinyChunks,
			LowQualityChunks:   ins.Scorecard.LowQualityChunks,
			BrokenTableHeaders: brokenTbl,
			GhostHeadings:      ghost,
			OversizedChunks:    oversized,
			DuplicateChunks:    dup,
			DurationMs:         chunkMs,
		},
	}

	if query != "" {
		t2 := time.Now()
		ix := rag.NewMemoryIndex(doc.Tenant, []rag.Document{doc})
		ev, _ := ix.Retrieve(r.Context(), pr, query, 5)
		ids := make([]string, 0, len(ev))
		scores := make([]float64, 0, len(ev))
		for _, e := range ev {
			ids = append(ids, e.ID)
			scores = append(scores, e.Confidence)
		}
		vIn.Retrieval = &validation.RetrievalVerifyInput{
			Query:            query,
			ExpectOutOfScope: strings.EqualFold(strings.TrimSpace(r.FormValue("expect_ood")), "true"),
			RetrievedIDs:     ids,
			Scores:           scores,
			MinScore:         0.20,
			DurationMs:       time.Since(t2).Milliseconds(),
		}
	}

	report := validation.VerifyPipeline(vIn)
	writeJSON(w, http.StatusOK, map[string]any{
		"filename":     hdr.Filename,
		"verification": report,
		"inspect":      ins,
	})
}
