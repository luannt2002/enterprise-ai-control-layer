package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestEAISHardeningStatusWriterFlushRecoverPanicRateLimitAndMCPGuard(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := &statusWriter{ResponseWriter: rec}
	if _, ok := any(sw).(http.Flusher); !ok {
		t.Fatal("statusWriter must implement http.Flusher for SSE streaming")
	}
	sw.Flush()
	if !rec.Flushed {
		t.Fatal("statusWriter.Flush must propagate to underlying ResponseWriter")
	}

	s := &server{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	h := s.recoverPanic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom handler")
	}))
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/boom", nil))
	if rec2.Code != http.StatusInternalServerError {
		t.Fatalf("recoverPanic expected 500, got %d", rec2.Code)
	}

	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	lim := newSlidingRateLimiter(2, time.Minute, 2)
	lim.now = func() time.Time { return now }
	if ok, _ := lim.Allow("old-key"); !ok {
		t.Fatal("old-key first hit should pass")
	}
	now = now.Add(5 * time.Second)
	if ok, _ := lim.Allow("hot-key"); !ok {
		t.Fatal("hot-key first hit should pass")
	}
	now = now.Add(5 * time.Second)
	if ok, _ := lim.Allow("new-key"); !ok {
		t.Fatal("new-key should evict old-key and pass")
	}
	if _, exists := lim.buckets["old-key"]; exists {
		t.Fatal("expected oldest key to be evicted, not hot-key")
	}
	if _, exists := lim.buckets["hot-key"]; !exists {
		t.Fatal("expected hot-key to remain in limiter")
	}

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = lim.Allow("hot-key")
		}()
	}
	wg.Wait()

	g := guardedMCPRetriever{app: &app{}}
	if _, err := g.Retrieve(context.Background(), contracts.Principal{}, "q", 3); err == nil {
		t.Fatal("guardedMCPRetriever must reject invalid Principal")
	}
}
