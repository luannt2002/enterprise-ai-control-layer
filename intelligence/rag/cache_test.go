package rag

import (
	"context"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestRetrievalCacheIsolatesTenantRoleScopeAndAsOf(t *testing.T) {
	ctx := context.Background()
	p1 := contracts.Principal{ID: "u1", TenantID: "t1", Kind: contracts.PrincipalUser, Roles: []string{"emp"}}
	p2 := contracts.Principal{ID: "u2", TenantID: "t1", Kind: contracts.PrincipalUser, Roles: []string{"exec"}}
	p3 := contracts.Principal{ID: "u3", TenantID: "t2", Kind: contracts.PrincipalUser, Roles: []string{"emp"}}
	p4 := contracts.Principal{ID: "u4", TenantID: "t1", Kind: contracts.PrincipalUser, Roles: []string{"emp"}, Attributes: map[string]string{"entity_scope": "PRJ-A"}}

	k1 := CacheKey(ctx, p1, "  Leave Policy ", 3)
	k1Same := CacheKey(ctx, p1, "leave policy", 3)
	k2 := CacheKey(ctx, p2, "leave policy", 3)
	k3 := CacheKey(ctx, p3, "leave policy", 3)
	k4 := CacheKey(ctx, p4, "leave policy", 3)
	kAsOf := CacheKey(contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{AsOf: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}), p1, "leave policy", 3)

	if k1 != k1Same {
		t.Fatal("normalized query should share cache key")
	}
	for name, other := range map[string]string{"role": k2, "tenant": k3, "scope": k4, "asOf": kAsOf} {
		if k1 == other {
			t.Errorf("cache key collision across %s boundary", name)
		}
	}
}

func TestRetrievalCacheTTLEvictionAndTenantInvalidation(t *testing.T) {
	now := time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC)
	c := NewRetrievalCache(time.Minute, 2)
	c.now = func() time.Time { return now }

	ev := []contracts.Evidence{{ID: "D1#0", Text: "original"}}
	c.Put("t1", "k1", ev, contracts.RetrievalReport{Path: "bm25"})
	c.Put("t2", "k2", ev, contracts.RetrievalReport{Path: "bm25"})

	got, rep, ok := c.Get("k1")
	if !ok || len(got) != 1 || got[0].ID != "D1#0" || rep.Path != "bm25" {
		t.Fatalf("expected cache hit, got ok=%v ev=%v rep=%+v", ok, got, rep)
	}
	got[0].Text = "mutated"
	got2, _, _ := c.Get("k1")
	if got2[0].Text != "original" {
		t.Fatal("cache must deep-copy evidence to prevent caller mutation")
	}

	c.Put("t1", "k3", ev, contracts.RetrievalReport{})
	if _, _, ok := c.Get("k2"); ok {
		t.Fatal("expected LRU eviction of k2 when maxSize=2")
	}

	if n := c.InvalidateTenant("t1"); n != 2 {
		t.Fatalf("expected 2 invalidated entries for t1, got %d", n)
	}
	if _, _, ok := c.Get("k1"); ok {
		t.Fatal("expected k1 invalidated")
	}

	c.Put("t1", "k4", ev, contracts.RetrievalReport{})
	now = now.Add(2 * time.Minute)
	if _, _, ok := c.Get("k4"); ok {
		t.Fatal("expected k4 expired after TTL")
	}
}
