package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestHandleJSONRPCProtocolMethods(t *testing.T) {
	ad := NewAdapter(nil, nil)
	pr := contracts.Principal{ID: "u1", TenantID: "t1", Kind: contracts.PrincipalUser, Roles: []string{"emp"}}

	if _, hasResp := ad.HandleJSONRPC(context.Background(), pr, []byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)); hasResp {
		t.Fatal("notification without id must not produce response")
	}

	raw, hasResp := ad.HandleJSONRPC(context.Background(), pr, []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	if !hasResp {
		t.Fatal("expected initialize response")
	}
	var initResp struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &initResp); err != nil || initResp.Result.ProtocolVersion != ProtocolVersion {
		t.Fatalf("unexpected initialize response: %s (%v)", raw, err)
	}

	rawList, _ := ad.HandleJSONRPC(context.Background(), pr, []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	var listResp struct {
		Result struct {
			Tools []ToolSchema `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rawList, &listResp); err != nil || len(listResp.Result.Tools) != 3 {
		t.Fatalf("expected 3 tools in tools/list, got %s (%v)", rawList, err)
	}

	rawCalc, _ := ad.HandleJSONRPC(context.Background(), pr, []byte(`{
		"jsonrpc":"2.0","id":3,"method":"tools/call",
		"params":{"name":"eais_calculate_table","arguments":{"markdown":"| A | B |\n| --- | --- |\n| x | 10 |\n| y | 20 |","column":"B","operation":"SUM"}}
	}`))
	var callResp struct {
		Result struct {
			IsError           bool           `json:"isError"`
			StructuredContent map[string]any `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rawCalc, &callResp); err != nil || callResp.Result.IsError || callResp.Result.StructuredContent["value"] != "30" {
		t.Fatalf("unexpected tools/call response: %s (%v)", rawCalc, err)
	}

	rawUnknown, _ := ad.HandleJSONRPC(context.Background(), pr, []byte(`{"jsonrpc":"2.0","id":4,"method":"unknown/op"}`))
	var errResp struct {
		Error *rpcError `json:"error"`
	}
	if err := json.Unmarshal(rawUnknown, &errResp); err != nil || errResp.Error == nil || errResp.Error.Code != -32601 {
		t.Fatalf("expected -32601 for unknown method, got %s", rawUnknown)
	}
}
