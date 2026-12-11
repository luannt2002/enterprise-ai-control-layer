package rag

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
)

func TestRAGHardeningCacheEpochDiversityTableCalcAndConcurrency(t *testing.T) {
	if d := DigestPrompt("system prompt v1"); len(d) != 16 {
		t.Fatalf("expected 16-char prompt digest, got %q", d)
	}
	ep1 := CacheEpoch{PromptDigest: DigestPrompt("p1"), CorpusVersion: "c1", ModelID: "m1"}
	ep2 := CacheEpoch{PromptDigest: DigestPrompt("p2"), CorpusVersion: "c1", ModelID: "m1"}
	if ep1.Signature() == "" || !ep1.Changed(ep2) || ep1.Changed(ep1) {
		t.Fatalf("CacheEpoch Signature/Changed mismatch: %q vs %q", ep1.Signature(), ep2.Signature())
	}
	ctx := WithCacheEpoch(context.Background(), ep1)
	if got, ok := CacheEpochFrom(ctx); !ok || got.Signature() != ep1.Signature() {
		t.Fatalf("CacheEpochFrom = %+v, %v", got, ok)
	}
	if dir := HistoryFenceDirective(ep1, ep2); dir == "" {
		t.Fatal("HistoryFenceDirective must be non-empty when epoch changed")
	}
	if dir := HistoryFenceDirective(ep1, ep1); dir != "" {
		t.Fatal("HistoryFenceDirective must be empty when epoch unchanged")
	}

	chunks := []RankedChunk{
		{ID: "c1", Content: "quy định an toàn lao động công trường xây dựng", Score: 0.9},
		{ID: "c2", Content: "quy định an toàn lao động công trường xây dựng bản sao", Score: 0.85},
		{ID: "c3", Content: "hướng dẫn thanh toán hợp đồng vật tư thiết bị", Score: 0.8},
	}
	filtered := MMRFilter(chunks, 0.7, 0.75, 2, 1)
	if len(filtered) != 2 || filtered[0].ID != "c1" || filtered[1].ID != "c3" {
		t.Fatalf("MMRFilter text-trigram dedup failed: %+v", filtered)
	}
	capped := ApplyCharCapAndReorder(chunks, 60)
	if len(capped) == 0 {
		t.Fatal("ApplyCharCapAndReorder should retain at least one chunk")
	}

	for raw, want := range map[string]string{
		"0.125": "0.125",
		"0,125": "0.125",
		"1.250": "1250",
		"1,250": "1250",
		"12,5":  "12.5",
	} {
		r, ok := parseTableNumber(raw)
		if !ok || decimal.Format(r) != want {
			t.Errorf("parseTableNumber(%q) = %v (%v), want %s", raw, r, ok, want)
		}
	}
	rats := []*big.Rat{big.NewRat(10, 1), big.NewRat(20, 1), big.NewRat(30, 1)}
	for op, want := range map[TableOp]string{TableOpSum: "60", TableOpAvg: "20", TableOpMin: "10", TableOpMax: "30", TableOpMedian: "20"} {
		got, err := aggregateRats(rats, op)
		if err != nil || decimal.Format(got) != want {
			t.Errorf("aggregateRats(%q) = %v (%v), want %s", op, got, err, want)
		}
	}

	if s := idfScore(&chunk{terms: map[string]int{"=test": 1}}, []string{"=test"}, map[string]int{}, 10); math.IsInf(s, 0) || math.IsNaN(s) {
		t.Fatalf("idfScore must not return Inf/NaN when df[t]==0, got %v", s)
	}

	docs := []Document{{ID: "d1", Tenant: "t1", Title: "Safety", Body: "Quy định an toàn.", Status: "published"}}
	ix := NewMemoryIndex("t1", docs)
	docs[0].Title = "Mutated"
	if ix.docs[0].Title != "Safety" {
		t.Fatal("NewMemoryIndex must not alias caller docs slice")
	}
	pr := contracts.Principal{ID: "u1", TenantID: "t1", Kind: contracts.PrincipalUser, Roles: []string{"user"}}
	if ev, err := ix.Retrieve(context.Background(), pr, "an toàn", 0); err != nil || len(ev) != 0 {
		t.Fatalf("Retrieve with k<=0 must return empty slice without error, got %v, %v", ev, err)
	}

	cache := NewRetrievalCache(time.Minute, 32)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			q := fmt.Sprintf("query-%d", idx)
			k := CacheKey(ctx, pr, q, 3)
			sc := CacheScope(ctx, pr, 3)
			cache.PutWithVector("t1", k, sc, []float32{1, 0}, []contracts.Evidence{{ID: "e1"}}, contracts.RetrievalReport{})
			_, _, _ = cache.GetSemantic(sc, []float32{1, 0}, 0.95)
		}(i)
	}
	wg.Wait()
	cache.InvalidateTenant("t1")
}
