package models

import (
	"slices"
	"sync"
	"time"
)

type BackendScore struct {
	Provider string
	Weight   float64
	EWMA     time.Duration
	Samples  int
}

type AdaptiveLatencyRouter struct {
	mu      sync.RWMutex
	alpha   float64
	weights map[string]float64
	ewma    map[string]float64
	samples map[string]int
}

func NewAdaptiveLatencyRouter(weights map[string]float64, alpha float64) *AdaptiveLatencyRouter {
	if alpha <= 0 || alpha >= 1 {
		alpha = 0.25
	}
	w := make(map[string]float64, len(weights))
	for k, v := range weights {
		if v <= 0 {
			v = 1.0
		}
		w[k] = v
	}
	return &AdaptiveLatencyRouter{
		alpha:   alpha,
		weights: w,
		ewma:    make(map[string]float64),
		samples: make(map[string]int),
	}
}

func (r *AdaptiveLatencyRouter) Observe(provider string, latency time.Duration) {
	ms := float64(latency.Microseconds()) / 1000.0
	if ms < 0.1 {
		ms = 0.1
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.samples[provider] == 0 {
		r.ewma[provider] = ms
	} else {
		r.ewma[provider] = r.alpha*ms + (1.0-r.alpha)*r.ewma[provider]
	}
	r.samples[provider]++
}

func (r *AdaptiveLatencyRouter) Rank(providers []string, breaker *ProviderCircuitBreaker) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	scored := make([]struct {
		provider string
		open     bool
		cost     float64
	}, 0, len(providers))
	for _, p := range providers {
		open := breaker != nil && breaker.IsOpen(p)
		weight := r.weights[p]
		if weight <= 0 {
			weight = 1.0
		}
		lat := r.ewma[p]
		if r.samples[p] == 0 {
			lat = 500.0
		}
		scored = append(scored, struct {
			provider string
			open     bool
			cost     float64
		}{
			provider: p,
			open:     open,
			cost:     lat / weight,
		})
	}
	slices.SortStableFunc(scored, func(a, b struct {
		provider string
		open     bool
		cost     float64
	}) int {
		if a.open != b.open {
			if a.open {
				return 1
			}
			return -1
		}
		if a.cost < b.cost {
			return -1
		}
		if a.cost > b.cost {
			return 1
		}
		return 0
	})
	out := make([]string, len(scored))
	for i, s := range scored {
		out[i] = s.provider
	}
	return out
}
