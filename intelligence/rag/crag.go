package rag

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const (
	defaultCRAGConfidentHigh = 0.65
	defaultCRAGMaxSubQueries = 2
	defaultCRAGTimeout       = 5 * time.Second
)

type Retriever interface {
	Retrieve(ctx context.Context, pr contracts.Principal, query string, k int) ([]contracts.Evidence, error)
}

type QueryRewriter interface {
	Rewrite(ctx context.Context, query string, maxQueries int) ([]string, error)
}

type CorrectiveRetriever struct {
	Base          Retriever
	Rewriter      QueryRewriter
	ConfidentHigh float64
	MaxSubQueries int
	Timeout       time.Duration
}

func (c *CorrectiveRetriever) Retrieve(ctx context.Context, pr contracts.Principal, query string, k int) ([]contracts.Evidence, error) {
	if c == nil || c.Base == nil {
		return nil, contracts.Errorf(contracts.FaultCode, "corrective retriever requires non-nil Base retriever")
	}
	initial, err := c.Base.Retrieve(ctx, pr, query, k)
	if err != nil {
		return nil, err
	}
	high := c.ConfidentHigh
	if high <= 0 {
		high = defaultCRAGConfidentHigh
	}
	if len(initial) > 0 && initial[0].Confidence >= high {
		return initial, nil
	}
	if c.Rewriter == nil {
		return initial, nil
	}

	maxSub := c.MaxSubQueries
	if maxSub <= 0 || maxSub > defaultCRAGMaxSubQueries {
		maxSub = defaultCRAGMaxSubQueries
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = defaultCRAGTimeout
	}
	rctx, cancel := context.WithTimeout(ctx, timeout)
	rewritten, rwErr := c.Rewriter.Rewrite(rctx, query, maxSub)
	cancel()
	if rwErr != nil || len(rewritten) == 0 {
		return initial, nil
	}

	byID := make(map[string]contracts.Evidence, len(initial)+k)
	for _, ev := range initial {
		byID[ev.ID] = ev
	}
	seenQ := map[string]struct{}{strings.ToLower(strings.TrimSpace(query)): {}}
	executed := 0
	for _, sub := range rewritten {
		sq := strings.TrimSpace(sub)
		key := strings.ToLower(sq)
		if sq == "" {
			continue
		}
		if _, dup := seenQ[key]; dup {
			continue
		}
		seenQ[key] = struct{}{}
		subEv, subErr := c.Base.Retrieve(ctx, pr, sq, k)
		if subErr != nil {
			continue
		}
		for _, ev := range subEv {
			if cur, exists := byID[ev.ID]; !exists || ev.Confidence > cur.Confidence {
				byID[ev.ID] = ev
			}
		}
		executed++
		if executed >= maxSub {
			break
		}
	}

	merged := make([]contracts.Evidence, 0, len(byID))
	for _, ev := range byID {
		merged = append(merged, ev)
	}
	slices.SortFunc(merged, func(a, b contracts.Evidence) int {
		if a.Confidence != b.Confidence {
			if a.Confidence > b.Confidence {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	if k > 0 && len(merged) > k {
		merged = merged[:k]
	}
	return merged, nil
}
