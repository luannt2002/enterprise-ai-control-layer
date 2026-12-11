package quota

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestQuotaHardeningCoalescerCancellationAndConcurrency(t *testing.T) {
	c := NewMessageCoalescer(30 * time.Millisecond)

	ctx1, cancel1 := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel1()
	ctx2, cancel2 := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	var res1 CoalesceResult
	var err1 error
	wg.Add(1)
	go func() {
		defer wg.Done()
		res1, err1 = c.Submit(ctx1, "conv-1", "hello")
	}()

	time.Sleep(10 * time.Millisecond)
	var err2 error
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err2 = c.Submit(ctx2, "conv-1", "world")
	}()

	time.Sleep(5 * time.Millisecond)
	cancel2()
	wg.Wait()

	if err2 == nil {
		t.Fatal("expected canceled second waiter to return context error")
	}
	if err1 != nil || res1.Coalesced || res1.Merged != "hello\nworld" {
		t.Fatalf("first live waiter must receive merged message when last waiter cancels, got res=%+v err=%v", res1, err1)
	}

	m := NewMeter()
	m.SetWalletBalance("t1", 100)
	var mwg sync.WaitGroup
	for i := 0; i < 10; i++ {
		mwg.Add(1)
		go func() {
			defer mwg.Done()
			_ = m.Consume("t1", "2026-12", 2, QuotaConfig{MonthlyQuota: 5, OveragePrice: 10})
		}()
	}
	mwg.Wait()
	if m.BlockedCount("t1", "2026-12") == 0 {
		t.Fatal("expected some overage requests to be blocked once wallet is exhausted")
	}

	if got := TakeRecentHistory([]int{1, 2, 3, 4}, 2); len(got) != 2 || got[0] != 3 || got[1] != 4 {
		t.Fatalf("TakeRecentHistory unexpected: %v", got)
	}
	if got := TakeRecentHistory([]int{1, 2}, 0); got != nil {
		t.Fatalf("TakeRecentHistory(0) should be nil, got %v", got)
	}
}
