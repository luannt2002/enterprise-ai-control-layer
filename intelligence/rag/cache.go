package rag

import (
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type cacheEntry struct {
	key       string
	scope     string
	tenant    contracts.TenantID
	expiresAt time.Time
	vec       []float32
	evidence  []contracts.Evidence
	report    contracts.RetrievalReport
}

type RetrievalCache struct {
	mu      sync.Mutex
	ttl     time.Duration
	maxSize int
	now     func() time.Time
	lru     *list.List
	byKey   map[string]*list.Element
	byTen   map[contracts.TenantID]map[string]struct{}
	byScope map[string]map[string]struct{}
}

func NewRetrievalCache(ttl time.Duration, maxSize int) *RetrievalCache {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	if maxSize <= 0 {
		maxSize = 512
	}
	return &RetrievalCache{
		ttl:     ttl,
		maxSize: maxSize,
		now:     time.Now,
		lru:     list.New(),
		byKey:   make(map[string]*list.Element, maxSize),
		byTen:   make(map[contracts.TenantID]map[string]struct{}),
		byScope: make(map[string]map[string]struct{}),
	}
}

func CacheScope(ctx context.Context, pr contracts.Principal, k int) string {
	roles := slices.Clone(pr.Roles)
	slices.Sort(roles)
	var scopes []string
	if pr.ActedBy != nil {
		scopes = slices.Clone(pr.ActedBy.Scopes)
		slices.Sort(scopes)
	}
	var attrPairs []string
	for ak, av := range pr.Attributes {
		attrPairs = append(attrPairs, ak+"="+av)
	}
	slices.Sort(attrPairs)
	attrSig := strings.Join(attrPairs, ",")
	kq, _ := contracts.KnowledgeQueryFrom(ctx)
	asOf := ""
	if !kq.AsOf.IsZero() {
		asOf = kq.AsOf.UTC().Format(time.DateOnly)
	}
	epochSig := kq.EpochSignature
	if ep, ok := CacheEpochFrom(ctx); ok {
		if epochSig != "" {
			epochSig += "|" + ep.Signature()
		} else {
			epochSig = ep.Signature()
		}
	}
	raw := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%t|%d|%d|%t|%d|%s",
		pr.TenantID, pr.WorkspaceID, strings.Join(roles, ","), strings.Join(scopes, ","), attrSig,
		asOf, kq.Topic, kq.WholeTables, kq.TableSlots, kq.AdjacentChunks, kq.Answer, k, epochSig)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func CacheKey(ctx context.Context, pr contracts.Principal, query string, k int) string {
	if kq, ok := contracts.KnowledgeQueryFrom(ctx); ok && kq.ForceFresh {
		return ""
	}
	if ep, ok := CacheEpochFrom(ctx); ok && ep.ForceFresh {
		return ""
	}
	scope := CacheScope(ctx, pr, k)
	normQ := strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(query))), " ")
	sum := sha256.Sum256([]byte(scope + "|" + normQ))
	return hex.EncodeToString(sum[:])
}

func (c *RetrievalCache) Get(key string) ([]contracts.Evidence, contracts.RetrievalReport, bool) {
	if c == nil || key == "" {
		return nil, contracts.RetrievalReport{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.byKey[key]
	if !ok {
		return nil, contracts.RetrievalReport{}, false
	}
	ent := el.Value.(*cacheEntry)
	if !c.now().Before(ent.expiresAt) {
		c.removeElementLocked(el)
		return nil, contracts.RetrievalReport{}, false
	}
	c.lru.MoveToFront(el)
	return cloneEvidenceSlice(ent.evidence), ent.report, true
}

func (c *RetrievalCache) Put(tenant contracts.TenantID, key string, ev []contracts.Evidence, rep contracts.RetrievalReport) {
	c.PutWithVector(tenant, key, "", nil, ev, rep)
}

func (c *RetrievalCache) PutWithVector(tenant contracts.TenantID, key, scope string, vec []float32, ev []contracts.Evidence, rep contracts.RetrievalReport) {
	if c == nil || key == "" || tenant == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.byKey[key]; ok {
		ent := el.Value.(*cacheEntry)
		ent.expiresAt = c.now().Add(c.ttl)
		ent.evidence = cloneEvidenceSlice(ev)
		ent.report = rep
		if len(vec) > 0 {
			ent.vec = slices.Clone(vec)
		}
		if scope != "" && ent.scope != scope {
			c.detachScopeLocked(ent)
			ent.scope = scope
			c.attachScopeLocked(ent)
		}
		c.lru.MoveToFront(el)
		return
	}
	for c.lru.Len() >= c.maxSize {
		c.removeElementLocked(c.lru.Back())
	}
	ent := &cacheEntry{
		key:       key,
		scope:     scope,
		tenant:    tenant,
		expiresAt: c.now().Add(c.ttl),
		vec:       slices.Clone(vec),
		evidence:  cloneEvidenceSlice(ev),
		report:    rep,
	}
	el := c.lru.PushFront(ent)
	c.byKey[key] = el
	if c.byTen[tenant] == nil {
		c.byTen[tenant] = make(map[string]struct{})
	}
	c.byTen[tenant][key] = struct{}{}
	c.attachScopeLocked(ent)
}

func (c *RetrievalCache) GetSemantic(scope string, queryVec []float32, minSim float64) ([]contracts.Evidence, contracts.RetrievalReport, bool) {
	if c == nil || scope == "" || len(queryVec) == 0 {
		return nil, contracts.RetrievalReport{}, false
	}
	if minSim <= 0 {
		minSim = 0.96
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	keys := c.byScope[scope]
	if len(keys) == 0 {
		return nil, contracts.RetrievalReport{}, false
	}
	now := c.now()
	var bestEl *list.Element
	bestSim := minSim
	var expired []*list.Element
	for k := range keys {
		el, ok := c.byKey[k]
		if !ok {
			continue
		}
		ent := el.Value.(*cacheEntry)
		if !now.Before(ent.expiresAt) {
			expired = append(expired, el)
			continue
		}
		if len(ent.vec) != len(queryVec) {
			continue
		}
		if sim := cosine(queryVec, ent.vec); sim >= bestSim {
			bestSim = sim
			bestEl = el
		}
	}
	for _, el := range expired {
		c.removeElementLocked(el)
	}
	if bestEl == nil {
		return nil, contracts.RetrievalReport{}, false
	}
	c.lru.MoveToFront(bestEl)
	ent := bestEl.Value.(*cacheEntry)
	return cloneEvidenceSlice(ent.evidence), ent.report, true
}

func (c *RetrievalCache) attachScopeLocked(ent *cacheEntry) {
	if ent.scope == "" {
		return
	}
	if c.byScope[ent.scope] == nil {
		c.byScope[ent.scope] = make(map[string]struct{})
	}
	c.byScope[ent.scope][ent.key] = struct{}{}
}

func (c *RetrievalCache) detachScopeLocked(ent *cacheEntry) {
	if ent.scope == "" {
		return
	}
	if set := c.byScope[ent.scope]; set != nil {
		delete(set, ent.key)
		if len(set) == 0 {
			delete(c.byScope, ent.scope)
		}
	}
}

func (c *RetrievalCache) InvalidateTenant(tenant contracts.TenantID) int {
	if c == nil || tenant == "" {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	keys := c.byTen[tenant]
	removed := 0
	for k := range keys {
		if el, ok := c.byKey[k]; ok {
			c.removeElementLocked(el)
			removed++
		}
	}
	delete(c.byTen, tenant)
	return removed
}

func (c *RetrievalCache) removeElementLocked(el *list.Element) {
	if el == nil {
		return
	}
	ent := c.lru.Remove(el).(*cacheEntry)
	delete(c.byKey, ent.key)
	c.detachScopeLocked(ent)
	if set := c.byTen[ent.tenant]; set != nil {
		delete(set, ent.key)
		if len(set) == 0 {
			delete(c.byTen, ent.tenant)
		}
	}
}

func cloneEvidenceSlice(in []contracts.Evidence) []contracts.Evidence {
	if in == nil {
		return nil
	}
	out := make([]contracts.Evidence, len(in))
	for i, e := range in {
		e.Values = slices.Clone(e.Values)
		out[i] = e
	}
	return out
}
