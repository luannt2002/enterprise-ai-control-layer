package models

import (
	"testing"
	"time"
)

func TestAdaptiveLatencyRouterRanksFastAndHealthyFirst(t *testing.T) {
	r := NewAdaptiveLatencyRouter(map[string]float64{"p1": 1.0, "p2": 1.0, "p3": 2.0}, 0.5)
	r.Observe("p1", 800*time.Millisecond)
	r.Observe("p2", 120*time.Millisecond)
	r.Observe("p3", 200*time.Millisecond)

	cb := NewProviderCircuitBreaker(time.Minute)
	cb.Trip("p3")

	order := r.Rank([]string{"p1", "p2", "p3"}, cb)
	if order[0] != "p2" || order[1] != "p1" || order[2] != "p3" {
		t.Fatalf("expected [p2 p1 p3], got %v", order)
	}
}
