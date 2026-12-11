package main

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/execution/mcp"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

const maxMCPBodyBytes = 1 << 20

func (s *server) mcpPost(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
	deadline(w, 2*s.askTimeout)
	ctx, cancel := context.WithTimeout(r.Context(), s.askTimeout)
	defer cancel()

	body, err := io.ReadAll(io.LimitReader(r.Body, maxMCPBodyBytes+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{Error: "không đọc được thân yêu cầu MCP", Fault: contracts.FaultInput})
		return
	}
	if len(body) > maxMCPBodyBytes {
		writeJSON(w, http.StatusRequestEntityTooLarge, errBody{Error: "thân yêu cầu MCP quá lớn", Fault: contracts.FaultInput})
		return
	}

	adapter := mcp.NewAdapter(s.app.st, func(c context.Context, p contracts.Principal, req contracts.AskRequest) (pipeline.Outcome, error) {
		return s.executeAndPersistMCPAsk(c, r.Context(), p, req)
	})
	respBytes, hasResp := adapter.HandleJSONRPC(ctx, pr, body)
	if !hasResp {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(respBytes)
}

func (s *server) executeAndPersistMCPAsk(ctx, reqCtx context.Context, pr contracts.Principal, req contracts.AskRequest) (pipeline.Outcome, error) {
	start := time.Now()
	tenantKey := string(pr.TenantID)
	dv, err := s.app.loadedVersion(ctx, pr.TenantID)
	if err != nil {
		s.metrics.Record(tenantKey, "ERROR", time.Since(start), true)
		return pipeline.Outcome{}, err
	}
	acc := &usageAcc{}
	ctx = context.WithValue(ctx, usageKey{}, acc)
	out, err := s.handle(ctx, pr, req, dv)
	if err != nil {
		s.metrics.Record(tenantKey, "ERROR", time.Since(start), true)
		return pipeline.Outcome{}, err
	}
	out.Decision.CodeVersion = buildRevision()
	rec := traces.NewRecord(traces.Turn{
		Decision:      out.Decision,
		Spans:         out.Spans,
		TotalMs:       out.TotalMs,
		UnaccountedMs: out.UnaccountedMs,
		Plan:          out.Plan,
		Response:      out.Response,
	})
	if err := s.persist(reqCtx, pr, rec, acc); err != nil {
		s.metrics.Record(tenantKey, "PERSIST_ERROR", time.Since(start), true)
		return pipeline.Outcome{}, contracts.Errorf(contracts.FaultOf(err), "không lưu được vết của lượt MCP này nên không giao câu trả lời")
	}
	s.metrics.Record(tenantKey, string(out.Response.Outcome), time.Since(start), out.Response.Outcome == contracts.OutcomeSystemFailure)
	return out, nil
}
