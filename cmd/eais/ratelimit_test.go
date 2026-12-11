package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestSlidingRateLimiterIsolatesPrincipalsAndReturns429(t *testing.T) {
	const tn = "rl-tenant"
	rt := loadExamplePack(t, tn)
	a := exampleApp(t, newMemStore(), rt, repoPath("examples/01-knowledge-base/docs"))
	srv := newServer(a, map[string]contracts.Principal{
		"tok-a": {ID: "u-a", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"nhan-vien"}},
		"tok-b": {ID: "u-b", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"nhan-vien"}},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv.askLimiter = newSlidingRateLimiter(2, time.Minute, 64)

	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)

	postAsk := func(tok string) *http.Response {
		t.Helper()
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/ask", bytes.NewReader([]byte(`{invalid`)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tok)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	for i := 0; i < 2; i++ {
		res := postAsk("tok-a")
		res.Body.Close()
		if res.StatusCode == http.StatusTooManyRequests {
			t.Fatalf("attempt %d should not be rate-limited", i+1)
		}
	}

	blocked := postAsk("tok-a")
	blocked.Body.Close()
	if blocked.StatusCode != http.StatusTooManyRequests || blocked.Header.Get("Retry-After") == "" {
		t.Fatalf("expected 429 with Retry-After for tok-a, got status=%d retry=%q", blocked.StatusCode, blocked.Header.Get("Retry-After"))
	}

	other := postAsk("tok-b")
	other.Body.Close()
	if other.StatusCode == http.StatusTooManyRequests {
		t.Fatalf("noisy neighbor bug: tok-b was rate-limited by tok-a")
	}
}

func TestClientIPKeyRespectsTrustedProxiesOnly(t *testing.T) {
	req, _ := http.NewRequest(http.MethodPost, "/v1/auth/sso/login", nil)
	req.RemoteAddr = "203.0.113.5:12345"
	req.Header.Set("X-Forwarded-For", "198.51.100.9")

	t.Setenv("EAIS_TRUSTED_PROXIES", "")
	if got := clientIPKey(req); got != "203.0.113.5" {
		t.Fatalf("untrusted XFF must be ignored, got %q", got)
	}

	req.RemoteAddr = "10.0.0.5:443"
	req.Header.Set("X-Forwarded-For", "198.51.100.9, 10.0.0.2")
	t.Setenv("EAIS_TRUSTED_PROXIES", "10.0.0.0/8, 127.0.0.1")
	if got := clientIPKey(req); got != "198.51.100.9" {
		t.Fatalf("expected real client IP behind trusted proxy, got %q", got)
	}
}
