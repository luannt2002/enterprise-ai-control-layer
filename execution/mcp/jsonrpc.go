package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

const ProtocolVersion = "2024-11-05"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func (a *Adapter) HandleJSONRPC(ctx context.Context, pr contracts.Principal, raw []byte) ([]byte, bool) {
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return marshalRPC(rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: -32700, Message: "invalid JSON-RPC payload"}}), true
	}
	id := req.ID
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	if req.JSONRPC != "2.0" {
		return marshalRPC(rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32600, Message: "invalid jsonrpc version"}}), true
	}
	method := strings.TrimSpace(req.Method)
	if method == "" {
		return marshalRPC(rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32600, Message: "missing method"}}), true
	}
	if strings.HasPrefix(method, "notifications/") && len(req.ID) == 0 {
		return nil, false
	}

	switch method {
	case "ping":
		return marshalRPC(rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{}}), true
	case "initialize":
		return marshalRPC(rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: map[string]any{
				"protocolVersion": ProtocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
				"serverInfo":      map[string]any{"name": "eais-mcp", "version": "1.0.0"},
			},
		}), true
	case "tools/list":
		if err := pr.Validate(); err != nil {
			return marshalRPC(rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32001, Message: "unauthorized"}}), true
		}
		return marshalRPC(rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result:  map[string]any{"tools": a.ListTools()},
		}), true
	case "tools/call":
		return a.handleRPCToolsCall(ctx, pr, id, req.Params), true
	default:
		return marshalRPC(rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Error:   &rpcError{Code: -32601, Message: fmt.Sprintf("method not found: %s", method)},
		}), true
	}
}

func (a *Adapter) handleRPCToolsCall(ctx context.Context, pr contracts.Principal, id, rawParams json.RawMessage) []byte {
	var params struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if len(rawParams) == 0 || json.Unmarshal(rawParams, &params) != nil {
		return marshalRPC(rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "invalid params: expected JSON object"}})
	}
	name := strings.TrimSpace(params.Name)
	if name == "" {
		return marshalRPC(rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "missing required parameter: name"}})
	}
	res, err := a.CallTool(ctx, pr, name, params.Arguments)
	if err != nil {
		_, msg := traces.SanitizeError(err)
		return marshalRPC(rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": msg}},
				"isError": true,
			},
		})
	}
	encoded, _ := json.Marshal(res)
	return marshalRPC(rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result: map[string]any{
			"content":           []map[string]any{{"type": "text", "text": string(encoded)}},
			"structuredContent": res,
			"isError":           false,
		},
	})
}

func marshalRPC(resp rpcResponse) []byte {
	b, _ := json.Marshal(resp)
	return b
}
