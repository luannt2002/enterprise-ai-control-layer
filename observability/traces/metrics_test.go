package traces

import (
	"sync"
	"testing"
	"time"
)

func TestMetricsAggregatorPercentilesAndErrorRate(t *testing.T) {
	agg := NewMetricsAggregator(10)
	for i := 1; i <= 10; i++ {
		agg.Record("RESOLVED", time.Duration(i*10)*time.Millisecond, i == 10)
	}
	snap := agg.Snapshot()
	if snap.TotalRequests != 10 || snap.ErrorCount != 1 {
		t.Fatalf("unexpected totals: %+v", snap)
	}
	if snap.ErrorRate < 0.099 || snap.ErrorRate > 0.101 {
		t.Fatalf("expected error_rate=0.1, got %.4f", snap.ErrorRate)
	}
	if snap.P50LatencyMs != 50 || snap.P95LatencyMs != 100 {
		t.Fatalf("expected P50=50ms P95=100ms, got P50=%.1f P95=%.1f", snap.P50LatencyMs, snap.P95LatencyMs)
	}
	if snap.ByOutcome["RESOLVED"] != 10 {
		t.Fatalf("expected RESOLVED=10, got %+v", snap.ByOutcome)
	}
}

func TestMetricsAggregatorRingBufferAndConcurrency(t *testing.T) {
	agg := NewMetricsAggregator(4)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				agg.Record("OUT_OF_SCOPE", 25*time.Millisecond, false)
			}
		}()
	}
	wg.Wait()
	snap := agg.Snapshot()
	if snap.TotalRequests != 160 || snap.P50LatencyMs != 25 || snap.P95LatencyMs != 25 {
		t.Fatalf("unexpected concurrent snapshot: %+v", snap)
	}
}
