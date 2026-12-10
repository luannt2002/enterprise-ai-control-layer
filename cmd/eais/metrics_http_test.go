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
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func TestMetricsHTTPRequiresAuthAndRecordsAskRequests(t *testing.T) {
	const tn = "metrics-tenant"
	rt := loadExamplePack(t, tn)
	a := exampleApp(t, newMemStore(), rt, repoPath("examples/01-knowledge-base/docs"))
	srv := newServer(a, map[string]contracts.Principal{
		"tok-user": {ID: "u-1", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"nhan-vien"}},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)

	unauthRes, err := http.Get(ts.URL + "/v1/metrics")
	if err != nil {
		t.Fatal(err)
	}
	unauthRes.Body.Close()
	if unauthRes.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /v1/metrics, got %d", unauthRes.StatusCode)
	}

	askReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/ask", bytes.NewReader([]byte(`{"text":"hello"}`)))
	askReq.Header.Set("Content-Type", "application/json")
	askReq.Header.Set("Authorization", "Bearer tok-user")
	askRes, err := http.DefaultClient.Do(askReq)
	if err != nil {
		t.Fatal(err)
	}
	askRes.Body.Close()

	badReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/ask", bytes.NewReader([]byte(`{invalid`)))
	badReq.Header.Set("Content-Type", "application/json")
	badReq.Header.Set("Authorization", "Bearer tok-user")
	badRes, err := http.DefaultClient.Do(badReq)
	if err != nil {
		t.Fatal(err)
	}
	badRes.Body.Close()

	mReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v1/metrics", nil)
	mReq.Header.Set("Authorization", "Bearer tok-user")
	mRes, err := http.DefaultClient.Do(mReq)
	if err != nil {
		t.Fatal(err)
	}
	defer mRes.Body.Close()
	if mRes.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from /v1/metrics, got %d", mRes.StatusCode)
	}
	var snap traces.MetricsSnapshot
	if err := json.NewDecoder(mRes.Body).Decode(&snap); err != nil {
		t.Fatalf("decode metrics snapshot: %v", err)
	}
	if snap.TotalRequests != 2 || snap.ErrorCount < 1 {
		t.Fatalf("expected TotalRequests=2 ErrorCount>=1, got %+v", snap)
	}
	if snap.ByOutcome["INVALID_INPUT"] != 1 {
		t.Fatalf("expected INVALID_INPUT=1 in ByOutcome, got %+v", snap.ByOutcome)
	}
	if snap.P95LatencyMs <= 0 {
		t.Fatalf("expected positive P95LatencyMs, got %+v", snap)
	}
}
