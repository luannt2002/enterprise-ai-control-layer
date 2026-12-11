package rag

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type RetrievalStrategy string

const (
	StrategyAuto        RetrievalStrategy = "AUTO"
	StrategyRAG         RetrievalStrategy = "RAG"
	StrategyFullContext RetrievalStrategy = "FULL_CONTEXT"

	defaultMaxFullContextRunes = 32000
	maxPrefixCacheEntries      = 128
)

func (s RetrievalStrategy) Valid() bool {
	return s == StrategyAuto || s == StrategyRAG || s == StrategyFullContext
}

type cachedCorpus struct {
	prefixKey  string
	evidence   []contracts.Evidence
	totalRunes int
}

type AdaptiveRetriever struct {
	Index               *MemoryIndex
	Strategy            RetrievalStrategy
	MaxFullContextRunes int

	mu          sync.RWMutex
	prefixCache map[string]cachedCorpus
}

func NewAdaptiveRetriever(ix *MemoryIndex, strategy RetrievalStrategy, maxFullContextRunes int) *AdaptiveRetriever {
	if !strategy.Valid() {
		strategy = StrategyAuto
	}
	if maxFullContextRunes <= 0 {
		maxFullContextRunes = defaultMaxFullContextRunes
	}
	return &AdaptiveRetriever{
		Index:               ix,
		Strategy:            strategy,
		MaxFullContextRunes: maxFullContextRunes,
		prefixCache:         make(map[string]cachedCorpus),
	}
}

func (a *AdaptiveRetriever) Retrieve(ctx context.Context, pr contracts.Principal, query string, k int) ([]contracts.Evidence, error) {
	if a == nil || a.Index == nil {
		return nil, contracts.Errorf(contracts.FaultCode, "adaptive retriever requires non-nil MemoryIndex")
	}
	if string(pr.TenantID) != a.Index.tenant {
		return nil, contracts.Errorf(contracts.FaultPolicy, "principal không thuộc tenant của chỉ mục tri thức")
	}
	if a.Strategy == StrategyRAG {
		return a.Index.Retrieve(ctx, pr, query, k)
	}

	docs, totalRunes, prefixKey, conflict := a.collectVisibleCorpus(ctx, pr)
	if conflict {
		return a.Index.Retrieve(ctx, pr, query, k)
	}
	if len(docs) == 0 {
		return []contracts.Evidence{}, nil
	}
	limit := a.MaxFullContextRunes
	if limit <= 0 {
		limit = defaultMaxFullContextRunes
	}
	if totalRunes > limit {
		return a.Index.Retrieve(ctx, pr, query, k)
	}

	a.mu.RLock()
	if hit, ok := a.prefixCache[prefixKey]; ok {
		a.mu.RUnlock()
		return slices.Clone(hit.evidence), nil
	}
	a.mu.RUnlock()

	ev := make([]contracts.Evidence, 0, len(docs))
	for _, d := range docs {
		text := d.Body
		if s := strings.TrimSpace(d.Summary); s != "" {
			text = s + "\n" + text
		}
		ev = append(ev, contracts.Evidence{
			ID:         evidenceID(d, 0),
			Kind:       contracts.EvidencePassage,
			Text:       text,
			Source:     contracts.SourceRef{SourceType: "document", Name: d.Title, DocumentID: d.ID, DocumentVersion: d.Version},
			Confidence: 1.0,
		})
	}

	a.mu.Lock()
	if a.prefixCache == nil {
		a.prefixCache = make(map[string]cachedCorpus)
	}
	if len(a.prefixCache) >= maxPrefixCacheEntries {
		clear(a.prefixCache)
	}
	a.prefixCache[prefixKey] = cachedCorpus{prefixKey: prefixKey, evidence: ev, totalRunes: totalRunes}
	a.mu.Unlock()
	return slices.Clone(ev), nil
}

func (a *AdaptiveRetriever) ResolveStrategy(ctx context.Context, pr contracts.Principal) (RetrievalStrategy, string, int) {
	if a == nil || a.Index == nil || a.Strategy == StrategyRAG || string(pr.TenantID) != a.Index.tenant {
		return StrategyRAG, "", 0
	}
	docs, totalRunes, prefixKey, conflict := a.collectVisibleCorpus(ctx, pr)
	limit := a.MaxFullContextRunes
	if limit <= 0 {
		limit = defaultMaxFullContextRunes
	}
	if conflict || len(docs) == 0 || totalRunes > limit {
		return StrategyRAG, "", totalRunes
	}
	return StrategyFullContext, prefixKey, totalRunes
}

func (a *AdaptiveRetriever) collectVisibleCorpus(ctx context.Context, pr contracts.Principal) ([]*Document, int, string, bool) {
	ix := *a.Index
	epoch := ""
	if kq, ok := contracts.KnowledgeQueryFrom(ctx); ok {
		epoch = kq.EpochSignature
		if !kq.AsOf.IsZero() {
			ix.Now = func() time.Time { return kq.AsOf }
		}
		if kq.InScope != nil {
			ix.InScope = kq.InScope
		}
	}
	today := ix.today()
	serving := make(map[string]int, len(ix.docs))
	var docs []*Document
	totalRunes := 0
	for _, d := range ix.docs {
		if !ix.visible(d, pr) || !releasable(d) || !servable(d, today) || d.Hold != "" {
			continue
		}
		serving[d.ID]++
		if serving[d.ID] > 1 {
			return nil, 0, "", true
		}
		docs = append(docs, d)
		totalRunes += utf8.RuneCountInString(d.Body)
	}
	slices.SortFunc(docs, func(x, y *Document) int {
		if c := strings.Compare(x.ID, y.ID); c != 0 {
			return c
		}
		return x.Version - y.Version
	})
	roles := slices.Clone(pr.Roles)
	slices.Sort(roles)
	var b strings.Builder
	fmt.Fprintf(&b, "t=%s|w=%s|r=%s|e=%s|d=%s", pr.TenantID, pr.WorkspaceID, strings.Join(roles, ","), epoch, today)
	for _, d := range docs {
		fmt.Fprintf(&b, "|%s@v%d", d.ID, d.Version)
	}
	sum := sha256.Sum256([]byte(b.String()))
	return docs, totalRunes, hex.EncodeToString(sum[:]), false
}
