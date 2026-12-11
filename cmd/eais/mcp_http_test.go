package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestMCPHTTPEndpointRequiresAuthAndServesTools(t *testing.T) {
	const tn = "mcp-tenant"
	rt := loadExamplePack(t, tn)
	a := exampleApp(t, newMemStore(), rt, repoPath("examples/01-knowledge-base/docs"))
	srv := newServer(a, map[string]contracts.Principal{
		"tok-u": {ID: "u-1", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"nhan-vien"}},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)

	unauthReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	unauthRes, err := http.DefaultClient.Do(unauthReq)
	if err != nil {
		t.Fatal(err)
	}
	unauthRes.Body.Close()
	if unauthRes.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated POST /v1/mcp = %d, want 401", unauthRes.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer tok-u")
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("authenticated POST /v1/mcp = %d, want 200", res.StatusCode)
	}
	var out struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || len(out.Result.Tools) != 3 {
		t.Fatalf("expected 3 MCP tools, got %+v err=%v", out, err)
	}
}
