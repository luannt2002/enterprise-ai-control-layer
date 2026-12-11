package main

import (
	"context"
	"io"
	"net/http"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/execution/mcp"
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
		dv, err := s.app.loadedVersion(c, p.TenantID)
		if err != nil {
			return pipeline.Outcome{}, err
		}
		return s.handle(c, p, req, dv)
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
