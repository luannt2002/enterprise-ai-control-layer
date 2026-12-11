package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func TestProdReadinessConcurrencyMetricsIsolationAndJobPersistence(t *testing.T) {
	tmpDir := t.TempDir()
	jobsPath := filepath.Join(tmpDir, "jobs.json")
	flywheelPath := filepath.Join(tmpDir, "failures.jsonl")
	t.Setenv("EAIS_JOBS_STATE_PATH", jobsPath)
	t.Setenv("EAIS_FAILURE_FLYWHEEL_PATH", flywheelPath)

	const tn = "prod-tenant"
	rt := loadExamplePack(t, tn)
	rt.Policy.SetRole("ops-admin", policy.RoleDef{Capabilities: []string{policy.CapMetricsRead}, Scope: "all"})
	rt.Policy.SetRole("viewer", policy.RoleDef{Capabilities: []string{}, Scope: "all"})

	a := exampleApp(t, newMemStore(), rt, repoPath("examples/01-knowledge-base/docs"))
	srv := newServer(a, map[string]contracts.Principal{
		"tok-admin":  {ID: "u-admin", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"ops-admin"}},
		"tok-viewer": {ID: "u-viewer", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"viewer"}},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv.metrics.Record("foreign-tenant", "RESOLVED", 12*time.Millisecond, false)

	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)

	for _, route := range []string{"/debug/inspector", "/v1/inspect/ingest", "/v1/inspect/evidence", "/v1/inspect/verify"} {
		res, err := http.Get(ts.URL + route)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404 in prod mode for %s, got %d", route, res.StatusCode)
		}
	}

	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 5; i++ {
				req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/ask", bytes.NewReader([]byte(`{bad`)))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer tok-admin")
				res, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Errorf("concurrent /v1/ask failed: %v", err)
					return
				}
				res.Body.Close()
			}
		}()
	}
	wg.Wait()

	vReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v1/metrics", nil)
	vReq.Header.Set("Authorization", "Bearer tok-viewer")
	vRes, err := http.DefaultClient.Do(vReq)
	if err != nil {
		t.Fatal(err)
	}
	vRes.Body.Close()
	if vRes.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for viewer on /v1/metrics, got %d", vRes.StatusCode)
	}

	mReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v1/metrics", nil)
	mReq.Header.Set("Authorization", "Bearer tok-admin")
	mRes, err := http.DefaultClient.Do(mReq)
	if err != nil {
		t.Fatal(err)
	}
	defer mRes.Body.Close()
	var snap traces.MetricsSnapshot
	if err := json.NewDecoder(mRes.Body).Decode(&snap); err != nil {
		t.Fatal(err)
	}
	if snap.TotalRequests != 30 || snap.ByOutcome["RESOLVED"] != 0 {
		t.Fatalf("expected 30 isolated requests for %s, got %+v", tn, snap)
	}

	created, err := srv.jobs.Create(contracts.TenantID(tn), "manual.pdf")
	if err != nil {
		t.Fatalf("create job: %v", err)
	}
	reopened, err := ingestion.NewFileJobStore(jobsPath)
	if err != nil {
		t.Fatalf("reopen FileJobStore: %v", err)
	}
	loaded, err := reopened.LoadAll()
	if err != nil || len(loaded) != 1 || loaded[0].ID != created.ID {
		t.Fatalf("expected persisted job across restart, got len=%d err=%v", len(loaded), err)
	}
}
