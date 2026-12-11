package models

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type hardeningStubGateway struct {
	name  string
	delay time.Duration
	draft contracts.Draft
	err   error
}

func (s hardeningStubGateway) Name() string { return s.name }
func (s hardeningStubGateway) Generate(ctx context.Context, _ Request) (contracts.Draft, error) {
	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return contracts.Draft{}, ctx.Err()
		}
	}
	return s.draft, s.err
}

func TestModelsHardeningTPMPacerPromptCacheHedgedFailoverAndRefusal(t *testing.T) {
	pacer := NewTPMPacer(map[string]int{"p": 1000})
	if err := pacer.Acquire(context.Background(), "p", 100); err != nil {
		t.Fatalf("TPMPacer Acquire: %v", err)
	}
	if got := EstimateTokens(""); got != 0 {
		t.Fatalf("EstimateTokens('') = %d, want 0", got)
	}
	if got := EstimateTokens("xin chào thế giới"); got <= 0 {
		t.Fatalf("EstimateTokens positive text = %d", got)
	}
	rep := ClassifyQueryComplexity("so sánh tổng nhiên liệu và đếm tất cả thiết bị của dự án", 0.55)
	if !rep.HasCompound || !rep.HasAggregate {
		t.Fatalf("Unicode Vietnamese keywords should match HasCompound & HasAggregate, got %+v", rep)
	}

	stripped := StripCacheMarker("static" + CacheBreakMarker + "dynamic")
	if stripped != "static\n\ndynamic" {
		t.Fatalf("StripCacheMarker = %q", stripped)
	}
	singleMsg := []PromptMessage{{Role: "system", Content: "static" + CacheBreakMarker + "dynamic"}}
	split := SplitDynamicAfterHistory(singleMsg, 0)
	if len(split) != 2 || split[0].Content != "static" || split[1].Content != "dynamic" {
		t.Fatalf("SplitDynamicAfterHistory single msg = %+v", split)
	}

	if isGatewayOutage(contracts.Errorf(contracts.ThirdParty("p", contracts.KindBadResponse), "bad json")) {
		t.Fatal("KindBadResponse must NOT trip gateway outage circuit breaker")
	}
	if !isGatewayOutage(contracts.Errorf(contracts.ThirdParty("p", contracts.KindRateLimit), "429")) {
		t.Fatal("KindRateLimit must be treated as gateway outage")
	}
	if !IsQuickRetryable(503, "") || IsQuickRetryable(400, "") {
		t.Fatal("IsQuickRetryable mismatch")
	}

	hedged := &HedgedGateway{
		Primary:    hardeningStubGateway{name: "p", err: contracts.Errorf(contracts.ThirdParty("p", contracts.KindBadResponse), "bad")},
		Backup:     hardeningStubGateway{name: "b", draft: contracts.Draft{Text: "backup"}},
		HedgeDelay: 50 * time.Millisecond,
	}
	if _, err := hedged.Generate(context.Background(), Request{}); err == nil {
		t.Fatal("HedgedGateway must not early-failover to backup on non-outage KindBadResponse")
	}

	hedgedSlow := &HedgedGateway{
		Primary:    hardeningStubGateway{name: "p", delay: 80 * time.Millisecond, draft: contracts.Draft{Text: "slow"}},
		Backup:     hardeningStubGateway{name: "b", delay: 5 * time.Millisecond, draft: contracts.Draft{Text: "fast-backup"}},
		HedgeDelay: 10 * time.Millisecond,
	}
	d, err := hedgedSlow.Generate(context.Background(), Request{})
	if err != nil || d.Text != "fast-backup" {
		t.Fatalf("HedgedGateway expected fast-backup, got %+v, err=%v", d, err)
	}

	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := hedgedSlow.Generate(cctx, Request{}); err == nil {
		t.Fatal("HedgedGateway must respect canceled context")
	}

	cb := NewProviderCircuitBreaker(time.Minute)
	fg := &FailoverGateway{
		Backends: []ProviderBackend{{Provider: "p1", Gateway: hardeningStubGateway{name: "p1", draft: contracts.Draft{Text: "ok"}}}},
		Breaker:  cb,
	}
	if fg.Name() != "p1" {
		t.Fatalf("FailoverGateway.Name = %q, want p1", fg.Name())
	}
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cb.Trip("p-conc")
			_ = cb.IsOpen("p-conc")
			cb.Reset("p-conc")
		}()
	}
	wg.Wait()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"content":     []map[string]any{{"type": "text", "text": `{"answer":"","evidence_ids":[]}`}},
			"stop_reason": "end_turn",
		})
	}))
	defer srv.Close()

	if SystemPrompt() == "" {
		t.Fatal("SystemPrompt must be non-empty")
	}
	m := &Messages{Provider: "test", BaseURL: srv.URL, Model: "m1", MaxTokens: 64, Client: srv.Client()}
	refusedDraft, err := m.Generate(context.Background(), Request{Question: "q"})
	if err != nil || !refusedDraft.Refused {
		t.Fatalf("Messages.Generate empty JSON answer must set Draft.Refused=true, got %+v, err=%v", refusedDraft, err)
	}
	m.Reset()
}
