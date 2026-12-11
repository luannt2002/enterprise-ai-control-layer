package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/pgstore"
	"io"
	"mime"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
	"unicode/utf8"
)

func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.st.Ping(ctx); err != nil {
		fault, msg := traces.SanitizeError(err)
		s.log.Error("healthz: kho không trả lời", "fault", fault, "lỗi", msg)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "reason": "postgres"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) metricsGet(w http.ResponseWriter, _ *http.Request, pr contracts.Principal) {
	if pr.TenantID == "" || !s.app.rt.Policy.Allows(pr, policy.CapMetricsRead) {
		writeJSON(w, http.StatusForbidden, errBody{Error: "không có quyền xem chỉ số vận hành (cần quyền metrics.read)", Fault: contracts.FaultPolicy})
		return
	}
	writeJSON(w, http.StatusOK, s.metrics.Snapshot(string(pr.TenantID)))
}

func (s *server) ask(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
	start := time.Now()
	tenantKey := string(pr.TenantID)
	deadline(w, 2*s.askTimeout)
	ctx, cancel := context.WithTimeout(r.Context(), s.askTimeout)
	defer cancel()

	dv, verr := s.app.loadedVersion(ctx, pr.TenantID)
	req, status, err := decodeAsk(w, r)
	if err != nil {
		s.metrics.Record(tenantKey, "INVALID_INPUT", time.Since(start), true)
		s.failTurn(w, r, pr, "", err, status, true, nil, dv)
		return
	}
	if verr != nil {
		s.metrics.Record(tenantKey, "ERROR", time.Since(start), true)
		s.log.Error("không đọc được phiên bản dữ liệu của lượt", "tenant", pr.TenantID, "lỗi", traces.Sanitize(verr.Error()))
		s.failTurn(w, r, pr, req.Text, verr, 0, false, nil, "")
		return
	}
	acc := &usageAcc{}
	ctx = context.WithValue(ctx, usageKey{}, acc)
	out, err := s.handle(ctx, pr, contracts.AskRequest{ConversationID: req.ConversationID, MessageID: req.MessageID, Text: req.Text}, dv)
	if err != nil {
		s.metrics.Record(tenantKey, "ERROR", time.Since(start), true)
		s.failTurn(w, r, pr, req.Text, err, 0, false, acc, dv)
		return
	}

	out.Decision.CodeVersion = buildRevision()
	rec := traces.NewRecord(traces.Turn{Decision: out.Decision, Spans: out.Spans, TotalMs: out.TotalMs,
		UnaccountedMs: out.UnaccountedMs, Plan: out.Plan, Response: out.Response})
	if err := s.persist(r.Context(), pr, rec, acc); err != nil {
		s.metrics.Record(tenantKey, "PERSIST_ERROR", time.Since(start), true)
		fault, _ := traces.SanitizeError(err)
		status := contracts.HTTPStatus(err)

		if fault == contracts.FaultInput || fault == contracts.FaultPolicy || (fault == contracts.FaultData && pgstore.SQLState(err) != "") {
			status = http.StatusInternalServerError
		}
		writeJSON(w, status, errBody{Error: "không lưu được vết của lượt này nên không giao câu trả lời (không có trace_id; xem log của server)", Fault: publicFault(fault)})
		return
	}
	if s.failures != nil {
		s.failures.RecordFromResponse(out.Response.TraceID, pr, s.app.rt.PackVersion, req.Text, out.Response)
	}
	s.metrics.Record(tenantKey, string(out.Response.Outcome), time.Since(start), out.Response.Outcome == contracts.OutcomeSystemFailure)
	w.Header().Set("X-Trace-Id", out.Response.TraceID)
	writeJSON(w, http.StatusOK, out.Response)
}

func (s *server) evidence(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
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
		fault, msg := traces.SanitizeError(err)
		s.log.Error("lấy đoạn tài liệu lỗi", append(evidenceLog(pr, req.Text, req.K, rep, nil, start), "fault", fault, "lỗi", msg)...)
		writeJSON(w, contracts.HTTPStatus(err), errBody{Error: "không lấy được đoạn tài liệu (xem log của server)", Fault: publicFault(fault)})
		return
	}
	if ev == nil {
		ev = []contracts.Evidence{}
	}
	s.log.Info("lấy đoạn tài liệu", evidenceLog(pr, req.Text, req.K, rep, ev, start)...)
	writeJSON(w, http.StatusOK, map[string]any{"evidence": ev})
}

func evidenceLog(pr contracts.Principal, text string, k int, rep contracts.RetrievalReport, ev []contracts.Evidence, start time.Time) []any {
	sum := sha256.Sum256([]byte(text))
	cut := func(s string) string {
		r := []rune(traces.Sanitize(strings.Join(strings.Fields(s), " ")))
		return string(r[:min(80, len(r))])
	}
	head := cut(text)
	ids := make([]string, len(ev))
	for i, e := range ev {
		ids[i] = fmt.Sprintf("%s=%.3f", e.ID, e.Confidence)
	}
	return []any{"tenant", pr.TenantID, "principal", pr.ID, "câu_băm", hex.EncodeToString(sum[:6]), "câu_đầu", head, "câu_tra", cut(rep.Query), "k", k,
		"đường", rep.Path, "số đoạn", len(ev), "đoạn", strings.Join(ids, " "), "thêm", strings.ReplaceAll(rep.Added, "\n", " | "),
		"bảng", strings.ReplaceAll(rep.Tables, "\n", " | "), "im", rep.Silence, "sàn", rep.Floored, "khôi_phục_dấu", rep.Restored, "ms", time.Since(start).Milliseconds()}
}

func (s *server) handle(ctx context.Context, pr contracts.Principal, req contracts.AskRequest, dv string) (out pipeline.Outcome, err error) {
	defer func() {
		if p := recover(); p != nil {
			s.log.Error("panic trong luồng hỏi", "panic", traces.Sanitize(fmt.Sprint(p)), "stack", string(debug.Stack()))
			out, err = pipeline.Outcome{}, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("panic trong luồng hỏi: %v", p))
		}
	}()
	return s.app.askFor(dv).Handle(ctx, pr, req)
}

func (s *server) failTurn(w http.ResponseWriter, r *http.Request, pr contracts.Principal, question string, err error, status int, atAccept bool, acc *usageAcc, dv string) {
	traceID := uuid.NewString()
	rec := traces.NewErrorRecord(traceID, pr, question, s.app.now(), s.app.versions(dv), err)
	if atAccept {
		st := &rec.Steps[0]
		st.Stage, st.Name = traces.StageAccept, "accept"
		st.Reason = "thân yêu cầu bị từ chối ở lớp HTTP trước khi vào luồng hỏi"
	}
	if status == 0 {
		status = contracts.HTTPStatus(err)
	}
	body := errBody{Error: publicMessage(rec.Fault, rec.Error), Fault: publicFault(rec.Fault)}
	if s.persist(r.Context(), pr, rec, acc) == nil {
		body.TraceID = traceID
		w.Header().Set("X-Trace-Id", traceID)
		if !isCallerFault(rec.Fault) {
			body.Error += "; tra cứu vết bằng trace_id"
		}
	} else if !isCallerFault(rec.Fault) {
		body.Error += "; vết của lượt này cũng không lưu được nên không có trace_id (xem log của server)"
	}
	writeJSON(w, status, body)
}

func (s *server) persist(ctx context.Context, pr contracts.Principal, rec traces.Record, acc *usageAcc) error {
	sctx, cancel := context.WithTimeout(context.WithoutCancel(contracts.WithTenant(ctx, pr.TenantID)), saveTimeout)
	defer cancel()
	if err := retry(sctx, func() error { _, err := s.st.SaveDecision(sctx, rec); return err }); err != nil {
		s.cnt.TraceSaveFailed.Add(1)
		fault, msg := traces.SanitizeError(err)
		s.log.Error("KHÔNG lưu được vết", "trace_id", rec.Decision.TraceID, "tenant", pr.TenantID, "fault", fault, "lỗi", msg)
		return err
	}
	if acc == nil {
		acc = &usageAcc{}
	}
	u := acc.record(rec.Decision.TraceID, s.app.model.name)
	if err := retry(sctx, func() error { _, err := s.st.SaveUsage(sctx, u); return err }); err != nil {
		s.cnt.UsageSaveFailed.Add(1)
		fault, msg := traces.SanitizeError(err)
		s.log.Error("KHÔNG lưu được usage", "trace_id", rec.Decision.TraceID, "tenant", pr.TenantID, "fault", fault, "lỗi", msg)
	}
	return nil
}

func retry(ctx context.Context, fn func() error) error {
	var err error
	for attempt := 1; attempt <= 3; attempt++ {
		if err = fn(); err == nil || !contracts.Retryable(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(time.Duration(attempt) * 50 * time.Millisecond):
		}
	}
	return err
}

func inputErr(msg string) error { return contracts.Errorf(contracts.FaultInput, msg) }

func decodeAsk(w http.ResponseWriter, r *http.Request) (askRequest, int, error) {
	var req askRequest
	status, err := decodeStrict(w, r, &req, "text, conversation_id, message_id")
	return req, status, err
}

func decodeStrict(w http.ResponseWriter, r *http.Request, req any, fields string) (int, error) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return http.StatusUnsupportedMediaType, inputErr("Content-Type phải là application/json")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAskBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(req); err != nil {
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &tooBig):
			return http.StatusRequestEntityTooLarge, inputErr(fmt.Sprintf("thân yêu cầu quá %d byte", maxAskBody))
		case errors.Is(err, io.EOF):
			return http.StatusBadRequest, inputErr("thân yêu cầu rỗng")
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			return http.StatusBadRequest, inputErr(unknownFieldMessage(strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`), fields))
		}
		return http.StatusBadRequest, inputErr("thân yêu cầu không phải JSON hợp lệ: " + err.Error())
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return http.StatusBadRequest, inputErr("thân yêu cầu có nội dung thừa sau đối tượng JSON")
	}
	return 0, nil
}

func unknownFieldMessage(name, fields string) string {
	lower := strings.ToLower(name)
	for _, k := range []string{"tenant", "principal", "role", "scope", "user", "token", "auth"} {
		if strings.Contains(lower, k) {
			return fmt.Sprintf("thân yêu cầu không được mang %q: tenant, principal, vai và phạm vi chỉ lấy từ token, không bao giờ từ thân", name)
		}
	}
	return fmt.Sprintf("trường lạ %q: thân chỉ nhận %s", name, fields)
}
