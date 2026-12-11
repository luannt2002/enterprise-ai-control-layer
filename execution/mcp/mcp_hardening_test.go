package mcp

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestMCPHardeningJSONRPCValidationAuthAndConcurrency(t *testing.T) {
	ad := NewAdapter(nil, nil)
	pr := contracts.Principal{TenantID: "t1", ID: "u1", Roles: []string{"staff"}}

	if err := ad.RegisterTool(ToolSpec{}); err == nil {
		t.Fatal("RegisterTool must reject empty tool name/handler")
	}

	raw, ok := ad.HandleJSONRPC(context.Background(), pr, []byte(`{"jsonrpc":"1.0","id":1,"method":"ping"}`))
	if !ok {
		t.Fatal("expected error response for invalid jsonrpc version")
	}
	var resp rpcResponse
	if err := json.Unmarshal(raw, &resp); err != nil || resp.Error == nil || resp.Error.Code != -32600 {
		t.Fatalf("expected -32600 invalid jsonrpc version, got %s", raw)
	}

	if rawNotif, hasResp := ad.HandleJSONRPC(context.Background(), pr, []byte(`{"jsonrpc":"2.0","method":"notifications/progress"}`)); hasResp || rawNotif != nil {
		t.Fatalf("notifications/* without id must not emit response, got %s %v", rawNotif, hasResp)
	}

	rawUnauth, _ := ad.HandleJSONRPC(context.Background(), contracts.Principal{}, []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	var unauthResp rpcResponse
	if err := json.Unmarshal(rawUnauth, &unauthResp); err != nil || unauthResp.Error == nil || unauthResp.Error.Code != -32001 {
		t.Fatalf("tools/list must reject invalid principal with -32001, got %s", rawUnauth)
	}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = ad.RegisterTool(ToolSpec{
				Schema: ToolSchema{Name: "custom_echo"},
				Handler: func(ctx context.Context, pr contracts.Principal, args map[string]any) (map[string]any, error) {
					return map[string]any{"ok": true}, nil
				},
			})
			_ = ad.ListTools()
			_, _ = ad.CallTool(context.Background(), pr, "custom_echo", nil)
		}()
	}
	wg.Wait()
}
