package quota

import (
	"context"
	"strings"
	"sync"
	"time"
)

type ConsumeDecision struct {
	Allowed        bool
	Used           int64
	Quota          int64
	OverageCharged int64
	RemainingWall  int64
}

type QuotaConfig struct {
	MonthlyQuota int64
	OveragePrice int64
}

type Meter struct {
	mu      sync.Mutex
	usage   map[string]int64
	blocked map[string]int64
	wallets map[string]int64
}

func NewMeter() *Meter {
	return &Meter{
		usage:   make(map[string]int64),
		blocked: make(map[string]int64),
		wallets: make(map[string]int64),
	}
}

func (m *Meter) SetWalletBalance(tenantID string, balance int64) {
	m.mu.Lock()
	m.wallets[tenantID] = balance
	m.mu.Unlock()
}

func (m *Meter) BlockedCount(tenantID, period string) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.blocked[tenantID+"|"+period]
}

func (m *Meter) Consume(tenantID, period string, amount int64, cfg QuotaConfig) ConsumeDecision {
	if amount <= 0 {
		return ConsumeDecision{Allowed: true, Quota: cfg.MonthlyQuota}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	key := tenantID + "|" + period
	nextUsed := m.usage[key] + amount
	if cfg.MonthlyQuota <= 0 || nextUsed <= cfg.MonthlyQuota {
		m.usage[key] = nextUsed
		return ConsumeDecision{
			Allowed:       true,
			Used:          nextUsed,
			Quota:         cfg.MonthlyQuota,
			RemainingWall: m.wallets[tenantID],
		}
	}
	if cfg.OveragePrice <= 0 {
		m.blocked[key]++
		return ConsumeDecision{Allowed: false, Used: m.usage[key], Quota: cfg.MonthlyQuota}
	}
	overageUnits := nextUsed - max(m.usage[key], cfg.MonthlyQuota)
	cost := overageUnits * cfg.OveragePrice
	if m.wallets[tenantID] < cost {
		m.blocked[key]++
		return ConsumeDecision{
			Allowed:       false,
			Used:          m.usage[key],
			Quota:         cfg.MonthlyQuota,
			RemainingWall: m.wallets[tenantID],
		}
	}
	m.wallets[tenantID] -= cost
	m.usage[key] = nextUsed
	return ConsumeDecision{
		Allowed:        true,
		Used:           nextUsed,
		Quota:          cfg.MonthlyQuota,
		OverageCharged: cost,
		RemainingWall:  m.wallets[tenantID],
	}
}

type coalesceWaiter struct {
	ch        chan CoalesceResult
	cancelled bool
}

type coalesceSlot struct {
	seq      int
	messages []string
	started  time.Time
	timer    *time.Timer
	waiters  []*coalesceWaiter
	flushed  bool
}

type CoalesceResult struct {
	Coalesced bool
	Merged    string
}

type MessageCoalescer struct {
	mu      sync.Mutex
	delay   time.Duration
	maxWait time.Duration
	slots   map[string]*coalesceSlot
}

func NewMessageCoalescer(delay time.Duration) *MessageCoalescer {
	if delay <= 0 {
		delay = 500 * time.Millisecond
	}
	return &MessageCoalescer{
		delay:   delay,
		maxWait: delay * 4,
		slots:   make(map[string]*coalesceSlot),
	}
}

func (c *MessageCoalescer) Submit(ctx context.Context, key, message string) (CoalesceResult, error) {
	w := &coalesceWaiter{ch: make(chan CoalesceResult, 1)}
	c.mu.Lock()
	slot, ok := c.slots[key]
	now := time.Now()
	if !ok || slot.flushed {
		slot = &coalesceSlot{started: now}
		c.slots[key] = slot
	}
	slot.seq++
	slot.messages = append(slot.messages, strings.TrimSpace(message))
	slot.waiters = append(slot.waiters, w)
	if slot.timer != nil {
		slot.timer.Stop()
	}
	wait := c.delay
	if elapsed := now.Sub(slot.started); elapsed >= c.maxWait {
		wait = 0
	} else if remaining := c.maxWait - elapsed; wait > remaining {
		wait = remaining
	}
	slot.timer = time.AfterFunc(wait, func() {
		c.flush(key, slot)
	})
	c.mu.Unlock()

	select {
	case res := <-w.ch:
		return res, nil
	case <-ctx.Done():
		c.mu.Lock()
		w.cancelled = true
		c.mu.Unlock()
		return CoalesceResult{}, ctx.Err()
	}
}

func (c *MessageCoalescer) flush(key string, slot *coalesceSlot) {
	c.mu.Lock()
	if slot.flushed {
		c.mu.Unlock()
		return
	}
	slot.flushed = true
	if c.slots[key] == slot {
		delete(c.slots, key)
	}
	live := make([]chan CoalesceResult, 0, len(slot.waiters))
	for _, w := range slot.waiters {
		if !w.cancelled {
			live = append(live, w.ch)
		}
	}
	merged := DedupeJoin(slot.messages)
	c.mu.Unlock()

	for i, ch := range live {
		if i == len(live)-1 {
			ch <- CoalesceResult{Coalesced: false, Merged: merged}
		} else {
			ch <- CoalesceResult{Coalesced: true}
		}
	}
}

func DedupeJoin(msgs []string) string {
	seen := make(map[string]struct{}, len(msgs))
	out := make([]string, 0, len(msgs))
	for _, m := range msgs {
		trimmed := strings.TrimSpace(m)
		if trimmed == "" {
			continue
		}
		if _, dup := seen[trimmed]; dup {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return strings.Join(out, "\n")
}

func WithinMemoryReset(resetAt, msgAt time.Time) bool {
	if resetAt.IsZero() {
		return true
	}
	return !msgAt.Before(resetAt)
}

func TakeRecentHistory[T any](items []T, limit int) []T {
	if limit <= 0 || len(items) == 0 {
		return nil
	}
	if len(items) <= limit {
		out := make([]T, len(items))
		copy(out, items)
		return out
	}
	out := make([]T, limit)
	copy(out, items[len(items)-limit:])
	return out
}
