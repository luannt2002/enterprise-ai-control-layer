package rag

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestTieredParserAutomaticSidecarEscalation(t *testing.T) {
	var sidecarCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sidecarCalls.Add(1)
		if r.Header.Get("Authorization") != "Bearer secret-key" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var req layoutParseRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Filename == "" || req.ContentBase64 == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"pages":[{"markdown":"# Scanned Invoice\n| Item | Amount |\n|---|---|\n| Consulting | 25000000 |"}]}`))
	}))
	defer srv.Close()

	parser := &TieredParser{
		LocalPDF: func(string) (string, error) { return "   \f   ", nil },
		Sidecar: &HTTPLayoutParser{
			Endpoint: srv.URL,
			APIKey:   "secret-key",
			Client:   srv.Client(),
		},
	}

	mdCSV, repCSV, err := parser.Parse(context.Background(), "prices.csv", []byte("Item,Price\nBasic,100000\nPro,200000\n"))
	if err != nil || !strings.Contains(mdCSV, "| Basic | 100000 |") || repCSV.Status == IngestRed {
		t.Fatalf("clean CSV should parse locally: rep=%+v err=%v", repCSV, err)
	}
	if sidecarCalls.Load() != 0 {
		t.Fatalf("clean CSV must not invoke sidecar, calls=%d", sidecarCalls.Load())
	}

	mdPDF, repPDF, err := parser.Parse(context.Background(), "scan.pdf", []byte("%PDF-1.4-scan"))
	if err != nil || repPDF.Status == IngestRed || !strings.Contains(mdPDF, "25000000") {
		t.Fatalf("scanned PDF must escalate to sidecar and succeed: md=%q rep=%+v err=%v", mdPDF, repPDF, err)
	}
	if sidecarCalls.Load() != 1 {
		t.Fatalf("expected exactly 1 sidecar call for scanned PDF, got %d", sidecarCalls.Load())
	}
}

type stubSummarizer struct {
	out   string
	err   error
	calls int
}

func (s *stubSummarizer) Summarize(_ context.Context, _, _ string) (string, error) {
	s.calls++
	return s.out, s.err
}

func TestAutoContextualizerZeroTouchAndFallback(t *testing.T) {
	body := "## Pricing\n| Region | Combo 10 |\n|---|---|\n| Zone A | 899000 |"
	llm := &stubSummarizer{out: "Service pricing catalog for Combo 10 across regions."}
	ctxer := &AutoContextualizer{Model: llm}

	enriched := ctxer.Enrich(context.Background(), Document{ID: "D1", Title: "Catalog", Body: body})
	if enriched.Summary != "Service pricing catalog for Combo 10 across regions." || llm.calls != 1 {
		t.Fatalf("unexpected LLM summary: %q calls=%d", enriched.Summary, llm.calls)
	}

	preserved := ctxer.Enrich(context.Background(), Document{ID: "D1", Title: "Catalog", Summary: "Human summary", Body: body})
	if preserved.Summary != "Human summary" || llm.calls != 1 {
		t.Fatalf("existing Summary must be preserved without extra LLM call")
	}

	failing := &AutoContextualizer{Model: &stubSummarizer{err: errors.New("timeout")}}
	fallback := failing.Enrich(context.Background(), Document{ID: "D2", Title: "Catalog", Body: body})
	if !strings.Contains(fallback.Summary, "Sections: Pricing") || !strings.Contains(fallback.Summary, "Columns: Region, Combo 10") {
		t.Fatalf("expected deterministic structural fallback summary, got %q", fallback.Summary)
	}
}

type stubRewriter struct {
	queries []string
	err     error
	calls   int
}

func (r *stubRewriter) Rewrite(_ context.Context, _ string, _ int) ([]string, error) {
	r.calls++
	return r.queries, r.err
}

func TestCorrectiveRetrieverBounded1HopAndSecurityIsolation(t *testing.T) {
	docs := []Document{
		{ID: "DOC-1", Tenant: "t1", Title: "Guide", ACL: []string{"user"}, Status: StatusApproved, Body: "Chính sách hoàn trả trong vòng 14 ngày kể từ ngày nhận hàng.\nPhí vận chuyển tiêu chuẩn là 30000 VND."},
	}
	ix := NewMemoryIndex("t1", docs)
	ix.MinScore = 0.1
	pr := contracts.Principal{ID: "u1", TenantID: "t1", Kind: contracts.PrincipalUser, Roles: []string{"user"}}
	prEvil := contracts.Principal{ID: "e1", TenantID: "t2", Kind: contracts.PrincipalUser, Roles: []string{"user"}}

	rwFast := &stubRewriter{queries: []string{"unused"}}
	cragFast := &CorrectiveRetriever{Base: ix, Rewriter: rwFast, ConfidentHigh: 0.1}
	evFast, err := cragFast.Retrieve(context.Background(), pr, "chính sách hoàn trả 14 ngày", 3)
	if err != nil || len(evFast) == 0 || rwFast.calls != 0 {
		t.Fatalf("confident hit must skip rewriter: ev=%v calls=%d err=%v", evFast, rwFast.calls, err)
	}

	rwMiss := &stubRewriter{queries: []string{"chính sách hoàn trả", "phí vận chuyển", "extra-over-cap"}}
	cragMiss := &CorrectiveRetriever{Base: ix, Rewriter: rwMiss, ConfidentHigh: 999.0, MaxSubQueries: 2}
	evRecovered, err := cragMiss.Retrieve(context.Background(), pr, "doi tra hang va ship", 3)
	if err != nil || len(evRecovered) == 0 || rwMiss.calls != 1 {
		t.Fatalf("bounded 1-hop CRAG must recover evidence: ev=%v calls=%d err=%v", evRecovered, rwMiss.calls, err)
	}

	rwSec := &stubRewriter{queries: []string{"chính sách hoàn trả"}}
	cragSec := &CorrectiveRetriever{Base: ix, Rewriter: rwSec}
	if _, err := cragSec.Retrieve(context.Background(), prEvil, "hoàn trả", 3); err == nil || rwSec.calls != 0 {
		t.Fatalf("cross-tenant policy error must fail-closed without calling rewriter: err=%v calls=%d", err, rwSec.calls)
	}
}
