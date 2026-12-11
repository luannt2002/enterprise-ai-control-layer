package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func writeSSE(w http.ResponseWriter, flusher http.Flusher, event string, payload any) {
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
	if flusher != nil {
		flusher.Flush()
		return
	}
	_ = http.NewResponseController(w).Flush()
}

func (s *server) askStream(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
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
		s.failTurn(w, r, pr, req.Text, verr, 0, false, nil, "")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, _ := w.(http.Flusher)

	writeSSE(w, flusher, "status", map[string]string{"stage": "processing"})

	acc := &usageAcc{}
	ctx = context.WithValue(ctx, usageKey{}, acc)
	out, err := s.handle(ctx, pr, contracts.AskRequest{ConversationID: req.ConversationID, MessageID: req.MessageID, Text: req.Text}, dv)
	if err != nil {
		s.metrics.Record(tenantKey, "ERROR", time.Since(start), true)
		fault, msg := traces.SanitizeError(err)
		writeSSE(w, flusher, "error", errBody{Error: publicMessage(fault, msg), Fault: publicFault(fault)})
		return
	}

	out.Decision.CodeVersion = buildRevision()
	rec := traces.NewRecord(traces.Turn{Decision: out.Decision, Spans: out.Spans, TotalMs: out.TotalMs,
		UnaccountedMs: out.UnaccountedMs, Plan: out.Plan, Response: out.Response})
	if err := s.persist(r.Context(), pr, rec, acc); err != nil {
		s.metrics.Record(tenantKey, "PERSIST_ERROR", time.Since(start), true)
		fault, _ := traces.SanitizeError(err)
		writeSSE(w, flusher, "error", errBody{Error: "không lưu được vết của lượt này nên không giao câu trả lời", Fault: publicFault(fault)})
		return
	}

	s.metrics.Record(tenantKey, string(out.Response.Outcome), time.Since(start), out.Response.Outcome == contracts.OutcomeSystemFailure)
	writeSSE(w, flusher, "result", out.Response)
}
