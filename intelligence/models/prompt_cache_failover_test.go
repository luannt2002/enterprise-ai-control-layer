package models

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestPromptCacheSplitBreakpointsAndToolSort(t *testing.T) {
	sys := ComposeSystemPrompt("Static rules.", "Current time: 12:30")
	msgs := []PromptMessage{
		{Role: "system", Content: sys},
		{Role: "user", Content: "u1"},
		{Role: "assistant", Content: "a1"},
		{Role: "user", Content: "u2"},
		{Role: "assistant", Content: "a2"},
		{Role: "user", Content: "current question"},
	}
	reordered := SplitDynamicAfterHistory(msgs, 5)
	if len(reordered) != 7 {
		t.Fatalf("expected 7 messages, got %d", len(reordered))
	}
	if reordered[0].Content != "Static rules." {
		t.Fatalf("expected static prefix at 0, got %q", reordered[0].Content)
	}
	if reordered[5].Role != "system" || reordered[5].Content != "Current time: 12:30" {
		t.Fatalf("expected dynamic system right before current user, got %+v", reordered[5])
	}
	if reordered[6].Content != "current question" {
		t.Fatalf("expected current user last, got %+v", reordered[6])
	}

	bp := ApplyCacheBreakpoints(reordered, 6)
	if !bp[0].CacheBreakpoint || !bp[3].CacheBreakpoint || !bp[5].CacheBreakpoint {
		t.Fatalf("expected breakpoints at 0, 3, 5; got %+v", bp)
	}

	tools := []string{"zeta", "alpha", "mid"}
	sorted := CanonicalizeTools(tools, func(s string) string { return s })
	if sorted[0] != "alpha" || sorted[1] != "mid" || sorted[2] != "zeta" {
		t.Fatalf("unexpected tool order: %+v", sorted)
	}
	h1, h2 := CachePrefixHash(`["alpha"]`, "Static rules.")
	if len(h1) != 8 || len(h2) != 8 {
		t.Fatalf("expected 8-char hashes, got %q %q", h1, h2)
	}

	temp := 0.2
	adapted := AdaptRequestParams(ModelParamProfile{
		UseMaxCompletionTokens: true,
		StripTemperature:       true,
		DefaultReasoningEffort: "none",
		MinReplyTokens:         4000,
	}, 1000, &temp, "")
	if adapted.MaxCompletionTokens != 4000 || adapted.MaxTokens != 0 || adapted.Temperature != nil || adapted.ReasoningEffort != "none" {
		t.Fatalf("unexpected adapted params: %+v", adapted)
	}
}

type stubGateway struct {
	name  string
	calls int
	err   error
	text  string
}

func (s *stubGateway) Name() string { return s.name }
func (s *stubGateway) Generate(_ context.Context, _ Request) (contracts.Draft, error) {
	s.calls++
	if s.err != nil {
		return contracts.Draft{}, s.err
	}
	return contracts.Draft{Text: s.text, Model: s.name}, nil
}

func TestFailoverCircuitBreakerAndBYOKStrict(t *testing.T) {
	if !IsProviderOutage(400, "usage limit exceeded") {
		t.Fatal("expected 400 quota to count as outage")
	}
	if IsProviderOutage(400, "invalid json schema") {
		t.Fatal("expected normal 400 not to count as outage")
	}
	if IsQuickRetryable(0, "context deadline exceeded") {
		t.Fatal("timeout must not quick-retry")
	}

	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	cb := NewProviderCircuitBreaker(60 * time.Second)
	cb.now = func() time.Time { return now }

	primary := &stubGateway{name: "p1", err: contracts.Errorf(contracts.ThirdParty("primary", contracts.KindUnavailable), "HTTP 503 overloaded")}
	backup := &stubGateway{name: "p2", text: "ok from backup"}

	fg := &FailoverGateway{
		Backends: []ProviderBackend{
			{Provider: "primary", Gateway: primary},
			{Provider: "backup", Gateway: backup},
		},
		Breaker: cb,
	}

	draft, err := fg.Generate(context.Background(), Request{Question: "q"})
	if err != nil || draft.Text != "ok from backup" {
		t.Fatalf("expected failover to backup, got %+v, %v", draft, err)
	}
	if !cb.IsOpen("primary") {
		t.Fatal("expected primary circuit breaker to be open")
	}

	draft2, err := fg.Generate(context.Background(), Request{Question: "q2"})
	if err != nil || draft2.Text != "ok from backup" || primary.calls != 1 {
		t.Fatalf("expected primary skipped while open (calls=%d), got %+v, %v", primary.calls, draft2, err)
	}

	byokPrimary := &stubGateway{name: "byok", err: errors.New("HTTP 429 quota exceeded")}
	byokBackup := &stubGateway{name: "platform", text: "should not run"}
	strict := &FailoverGateway{
		Backends: []ProviderBackend{
			{Provider: "byok", Gateway: byokPrimary},
			{Provider: "platform", Gateway: byokBackup},
		},
		BYOKStrict: true,
	}
	if _, err := strict.Generate(context.Background(), Request{Question: "q"}); err == nil || byokBackup.calls != 0 {
		t.Fatalf("BYOKStrict must never fallback to platform backend (backup calls=%d)", byokBackup.calls)
	}
}
