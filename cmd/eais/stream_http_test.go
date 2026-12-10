package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestAskStreamSSEEmitsStatusAndVerifiedEvent(t *testing.T) {
	const tn = "sse-tenant"
	rt := loadExamplePack(t, tn)
	a := exampleApp(t, newMemStore(), rt, repoPath("examples/01-knowledge-base/docs"))
	srv := newServer(a, map[string]contracts.Principal{
		"tok-u": {ID: "u-1", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"nhan-vien"}},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/ask/stream", bytes.NewReader([]byte(`{"text":"hello"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer tok-u")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("expected text/event-stream, got %q", ct)
	}
	raw, _ := io.ReadAll(res.Body)
	body := string(raw)
	if !strings.Contains(body, "event: status\n") {
		t.Fatalf("expected SSE status event in:\n%s", body)
	}
	if !strings.Contains(body, "event: result\n") && !strings.Contains(body, "event: error\n") {
		t.Fatalf("expected terminal SSE result or error event in:\n%s", body)
	}
}
