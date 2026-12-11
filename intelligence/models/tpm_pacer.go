package models

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"time"
)

type tpmEvent struct {
	at     time.Time
	tokens int
}

type TPMPacer struct {
	mu      sync.Mutex
	window  time.Duration
	now     func() time.Time
	limits  map[string]int
	history map[string][]tpmEvent
}

func NewTPMPacer(limits map[string]int) *TPMPacer {
	cloned := make(map[string]int, len(limits))
	for k, v := range limits {
		cloned[k] = v
	}
	return &TPMPacer{
		window:  60 * time.Second,
		now:     time.Now,
		limits:  cloned,
		history: make(map[string][]tpmEvent),
	}
}

func (p *TPMPacer) TryAcquire(modelKey string, estTokens int) (bool, time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	limit := p.limits[modelKey]
	if limit <= 0 || estTokens <= 0 {
		return true, 0
	}
	now := p.now()
	cutoff := now.Add(-p.window)
	events := p.history[modelKey]
	kept := events[:0]
	used := 0
	for _, ev := range events {
		if ev.at.After(cutoff) {
			kept = append(kept, ev)
			used += ev.tokens
		}
	}
	p.history[modelKey] = kept
	if len(kept) == 0 || used+estTokens <= limit {
		p.history[modelKey] = append(kept, tpmEvent{at: now, tokens: estTokens})
		return true, 0
	}
	wait := kept[0].at.Add(p.window).Sub(now)
	if wait < time.Millisecond {
		wait = time.Millisecond
	}
	return false, wait
}

func (p *TPMPacer) Acquire(ctx context.Context, modelKey string, estTokens int) error {
	for {
		ok, wait := p.TryAcquire(modelKey, estTokens)
		if ok {
			return nil
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func EstimateTokens(text string) int {
	n := len([]rune(strings.TrimSpace(text)))
	if n == 0 {
		return 0
	}
	return max(1, (n+3)/4)
}

var (
	conjunctionRe = regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])(?:and|or|versus|vs|compare|compared|difference|between|và|hoặc|so sánh|khác nhau|giữa|tổng|bao nhiêu)(?:$|[^\p{L}\p{N}])`)
	aggKeywordRe  = regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])(?:total|sum|average|count|how many|compare|all|tổng|trung bình|đếm|so sánh|tất cả)(?:$|[^\p{L}\p{N}])`)
)

type CascadeTier string

const (
	TierFast   CascadeTier = "fast"
	TierStrong CascadeTier = "strong"
)

type ComplexityReport struct {
	Score        float64
	HasCompound  bool
	HasAggregate bool
	Recommended  CascadeTier
}

func ClassifyQueryComplexity(query string, strongThreshold float64) ComplexityReport {
	if strongThreshold <= 0 {
		strongThreshold = 0.55
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return ComplexityReport{Recommended: TierFast}
	}
	words := strings.Fields(trimmed)
	score := 0.0
	if len(words) > 12 {
		score += min(0.35, float64(len(words)-12)*0.025)
	}
	commas := strings.Count(trimmed, ",") + strings.Count(trimmed, ";")
	score += min(0.25, float64(commas)*0.10)
	qMarks := strings.Count(trimmed, "?")
	if qMarks >= 2 {
		score += 0.30
	}
	conjCount := len(conjunctionRe.FindAllString(trimmed, -1))
	score += min(0.30, float64(conjCount)*0.12)
	hasAgg := aggKeywordRe.MatchString(trimmed)
	if hasAgg {
		score += 0.20
	}
	score = min(1.0, score)
	tier := TierFast
	if score >= strongThreshold {
		tier = TierStrong
	}
	return ComplexityReport{
		Score:        score,
		HasCompound:  conjCount > 0 || qMarks >= 2 || commas >= 2,
		HasAggregate: hasAgg,
		Recommended:  tier,
	}
}
