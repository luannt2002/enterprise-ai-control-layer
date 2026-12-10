package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func TestMetricsHTTPEnforcesRBACAndTenantIsolation(t *testing.T) {
	const tn = "metrics-tenant"
	rt := loadExamplePack(t, tn)
	rt.Policy.SetRole("ops-admin", policy.RoleDef{Capabilities: []string{policy.CapMetricsRead}, Scope: "all"})
	rt.Policy.SetRole("guest-user", policy.RoleDef{Capabilities: []string{}, Scope: "all"})

	a := exampleApp(t, newMemStore(), rt, repoPath("examples/01-knowledge-base/docs"))
	srv := newServer(a, map[string]contracts.Principal{
		"tok-admin": {ID: "u-admin", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"ops-admin"}},
		"tok-guest": {ID: "u-guest", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"guest-user"}},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv.metrics.Record("other-tenant", "RESOLVED", 50*time.Millisecond, false)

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

	guestReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v1/metrics", nil)
	guestReq.Header.Set("Authorization", "Bearer tok-guest")
	guestRes, err := http.DefaultClient.Do(guestReq)
	if err != nil {
		t.Fatal(err)
	}
	guestRes.Body.Close()
	if guestRes.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for role without metrics.read, got %d", guestRes.StatusCode)
	}

	badReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/ask", bytes.NewReader([]byte(`{invalid`)))
	badReq.Header.Set("Content-Type", "application/json")
	badReq.Header.Set("Authorization", "Bearer tok-admin")
	badRes, err := http.DefaultClient.Do(badReq)
	if err != nil {
		t.Fatal(err)
	}
	badRes.Body.Close()

	mReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v1/metrics", nil)
	mReq.Header.Set("Authorization", "Bearer tok-admin")
	mRes, err := http.DefaultClient.Do(mReq)
	if err != nil {
		t.Fatal(err)
	}
	defer mRes.Body.Close()
	if mRes.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from /v1/metrics for ops-admin, got %d", mRes.StatusCode)
	}
	var snap traces.MetricsSnapshot
	if err := json.NewDecoder(mRes.Body).Decode(&snap); err != nil {
		t.Fatalf("decode metrics snapshot: %v", err)
	}
	if snap.TotalRequests != 1 || snap.ByOutcome["INVALID_INPUT"] != 1 || snap.ByOutcome["RESOLVED"] != 0 {
		t.Fatalf("expected isolated tenant metrics (Total=1, INVALID_INPUT=1, no other-tenant leak), got %+v", snap)
	}
}
