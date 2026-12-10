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
	tenant    contracts.TenantID
	expiresAt time.Time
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
	}
}

func CacheKey(ctx context.Context, pr contracts.Principal, query string, k int) string {
	roles := slices.Clone(pr.Roles)
	slices.Sort(roles)
	var scopes []string
	if pr.ActedBy != nil {
		scopes = slices.Clone(pr.ActedBy.Scopes)
		slices.Sort(scopes)
	}
	entityScope := ""
	if pr.Attributes != nil {
		entityScope = pr.Attributes["entity_scope"]
	}
	kq, _ := contracts.KnowledgeQueryFrom(ctx)
	asOf := ""
	if !kq.AsOf.IsZero() {
		asOf = kq.AsOf.UTC().Format(time.DateOnly)
	}
	normQ := strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(query))), " ")
	raw := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%t|%d|%d|%t|%d|%s",
		pr.TenantID, pr.WorkspaceID, strings.Join(roles, ","), strings.Join(scopes, ","), entityScope,
		asOf, kq.Topic, kq.WholeTables, kq.TableSlots, kq.AdjacentChunks, kq.Answer, k, normQ)
	sum := sha256.Sum256([]byte(raw))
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
		c.lru.MoveToFront(el)
		return
	}
	for c.lru.Len() >= c.maxSize {
		c.removeElementLocked(c.lru.Back())
	}
	ent := &cacheEntry{
		key:       key,
		tenant:    tenant,
		expiresAt: c.now().Add(c.ttl),
		evidence:  cloneEvidenceSlice(ev),
		report:    rep,
	}
	el := c.lru.PushFront(ent)
	c.byKey[key] = el
	if c.byTen[tenant] == nil {
		c.byTen[tenant] = make(map[string]struct{})
	}
	c.byTen[tenant][key] = struct{}{}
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
