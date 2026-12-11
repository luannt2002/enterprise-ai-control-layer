package quota

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestMeterQuotaOverageAndRollback(t *testing.T) {
	m := NewMeter()
	m.SetWalletBalance("t1", 500)
	cfg := QuotaConfig{MonthlyQuota: 2, OveragePrice: 300}

	if d := m.Consume("t1", "2026-12", 2, cfg); !d.Allowed || d.OverageCharged != 0 {
		t.Fatalf("expected within quota, got %+v", d)
	}
	if d := m.Consume("t1", "2026-12", 1, cfg); !d.Allowed || d.OverageCharged != 300 || d.RemainingWall != 200 {
		t.Fatalf("expected overage charged from wallet, got %+v", d)
	}
	if d := m.Consume("t1", "2026-12", 1, cfg); d.Allowed || d.Used != 3 || m.BlockedCount("t1", "2026-12") != 1 {
		t.Fatalf("expected blocked with rolled-back usage when wallet insufficient, got %+v", d)
	}
}

func TestMessageCoalescerAndHistoryHelpers(t *testing.T) {
	c := NewMessageCoalescer(20 * time.Millisecond)
	var wg sync.WaitGroup
	results := make([]CoalesceResult, 3)
	msgs := []string{"hello", "hello", "need price"}
	for i, msg := range msgs {
		wg.Add(1)
		go func(idx int, text string) {
			defer wg.Done()
			res, err := c.Submit(context.Background(), "t1:u1", text)
			if err != nil {
				t.Errorf("Submit %d: %v", idx, err)
				return
			}
			results[idx] = res
		}(i, msg)
		time.Sleep(3 * time.Millisecond)
	}
	wg.Wait()

	nonCoalesced := 0
	var merged string
	for _, r := range results {
		if !r.Coalesced {
			nonCoalesced++
			merged = r.Merged
		}
	}
	if nonCoalesced != 1 || merged != "hello\nneed price" {
		t.Fatalf("expected 1 winner with deduped merged text, got winners=%d merged=%q", nonCoalesced, merged)
	}

	if got := TakeRecentHistory([]int{1, 2, 3}, 0); len(got) != 0 {
		t.Fatalf("TakeRecentHistory(limit=0) must return empty, got %v", got)
	}
	if got := TakeRecentHistory([]int{1, 2, 3}, 2); len(got) != 2 || got[0] != 2 || got[1] != 3 {
		t.Fatalf("unexpected recent history: %v", got)
	}
	reset := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	if WithinMemoryReset(reset, reset.Add(-time.Second)) || !WithinMemoryReset(reset, reset) {
		t.Fatal("unexpected WithinMemoryReset behavior")
	}
}
