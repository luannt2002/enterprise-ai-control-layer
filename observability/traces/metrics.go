package traces

import (
	"math"
	"slices"
	"sync"
	"time"
)

type MetricsSnapshot struct {
	TotalRequests int64            `json:"total_requests"`
	ErrorCount    int64            `json:"error_count"`
	ErrorRate     float64          `json:"error_rate"`
	P50LatencyMs  float64          `json:"p50_latency_ms"`
	P95LatencyMs  float64          `json:"p95_latency_ms"`
	ByOutcome     map[string]int64 `json:"by_outcome"`
}

type MetricsAggregator struct {
	mu        sync.Mutex
	maxWindow int
	latencies []float64
	pos       int
	full      bool
	total     int64
	errors    int64
	byOutcome map[string]int64
}

func NewMetricsAggregator(maxWindow int) *MetricsAggregator {
	if maxWindow <= 0 {
		maxWindow = 1024
	}
	return &MetricsAggregator{
		maxWindow: maxWindow,
		latencies: make([]float64, 0, maxWindow),
		byOutcome: make(map[string]int64),
	}
}

func (m *MetricsAggregator) Record(outcome string, latency time.Duration, isError bool) {
	if m == nil {
		return
	}
	ms := float64(latency.Microseconds()) / 1000.0
	if ms < 0 {
		ms = 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.total++
	if isError {
		m.errors++
	}
	if outcome != "" {
		m.byOutcome[outcome]++
	}
	if !m.full {
		m.latencies = append(m.latencies, ms)
		if len(m.latencies) == m.maxWindow {
			m.full = true
			m.pos = 0
		}
		return
	}
	m.latencies[m.pos] = ms
	m.pos = (m.pos + 1) % m.maxWindow
}

func (m *MetricsAggregator) Snapshot() MetricsSnapshot {
	if m == nil {
		return MetricsSnapshot{ByOutcome: map[string]int64{}}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	snap := MetricsSnapshot{
		TotalRequests: m.total,
		ErrorCount:    m.errors,
		ByOutcome:     make(map[string]int64, len(m.byOutcome)),
	}
	for k, v := range m.byOutcome {
		snap.ByOutcome[k] = v
	}
	if m.total > 0 {
		snap.ErrorRate = float64(m.errors) / float64(m.total)
	}
	if len(m.latencies) > 0 {
		sorted := slices.Clone(m.latencies)
		slices.Sort(sorted)
		snap.P50LatencyMs = percentile(sorted, 0.50)
		snap.P95LatencyMs = percentile(sorted, 0.95)
	}
	return snap
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 1 {
		return sorted[len(sorted)-1]
	}
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

type TenantMetricsRegistry struct {
	mu        sync.Mutex
	maxWindow int
	byTenant  map[string]*MetricsAggregator
}

func NewTenantMetricsRegistry(maxWindow int) *TenantMetricsRegistry {
	if maxWindow <= 0 {
		maxWindow = 1024
	}
	return &TenantMetricsRegistry{
		maxWindow: maxWindow,
		byTenant:  make(map[string]*MetricsAggregator),
	}
}

func (r *TenantMetricsRegistry) Record(tenant, outcome string, latency time.Duration, isError bool) {
	if r == nil || tenant == "" {
		return
	}
	r.mu.Lock()
	agg := r.byTenant[tenant]
	if agg == nil {
		agg = NewMetricsAggregator(r.maxWindow)
		r.byTenant[tenant] = agg
	}
	r.mu.Unlock()
	agg.Record(outcome, latency, isError)
}

func (r *TenantMetricsRegistry) Snapshot(tenant string) MetricsSnapshot {
	if r == nil || tenant == "" {
		return MetricsSnapshot{ByOutcome: map[string]int64{}}
	}
	r.mu.Lock()
	agg := r.byTenant[tenant]
	r.mu.Unlock()
	if agg == nil {
		return MetricsSnapshot{ByOutcome: map[string]int64{}}
	}
	return agg.Snapshot()
}
