package pipeline

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestPipelineHardeningHistoryConnectorAndEvidenceGuards(t *testing.T) {
	if !claimConnector(" (hoặc là) ") || !claimConnector("so với") || claimConnector("") || claimConnector("khác") {
		t.Fatal("claimConnector precompiled lookup mismatch")
	}
	if dashTail("abc", -1, 2) || dashTail("abc", 2, 1) || !dashTail("a-b", 1, 2) {
		t.Fatal("dashTail boundary check mismatch")
	}

	h := NewMemoryHistory(2)
	h.maxConvs = 2
	ctx := context.Background()
	_ = h.Append(ctx, "t1", "u1", "c1", Turn{Question: strings.Repeat("a", 1200), Answer: "a1"})
	_ = h.Append(ctx, "t1", "u1", "c2", Turn{Question: "q2", Answer: "a2"})
	recentC1, _ := h.Recent(ctx, "t1", "u1", "c1", 2)
	if len(recentC1) != 1 || len([]rune(recentC1[0].Question)) != maxStoredRunes {
		t.Fatalf("expected clipped 1000-rune turn for c1, got %+v", recentC1)
	}
	_ = h.Append(ctx, "t1", "u1", "c3", Turn{Question: "q3", Answer: "a3"})
	if stillC1, _ := h.Recent(ctx, "t1", "u1", "c1", 2); len(stillC1) != 1 {
		t.Fatal("LRU must retain recently read c1 and evict c2")
	}
	if evictedC2, _ := h.Recent(ctx, "t1", "u1", "c2", 2); len(evictedC2) != 0 {
		t.Fatal("LRU must have evicted least recently used c2")
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			cid := fmt.Sprintf("conv-%d", idx%4)
			_ = h.Append(ctx, "t1", "u1", cid, Turn{Question: "q", Answer: "a"})
			_, _ = h.Recent(ctx, "t1", "u1", cid, 2)
		}(i)
	}
	wg.Wait()
}

func BenchmarkMemoryHistoryAppendAndRecent(b *testing.B) {
	ctx := context.Background()
	h := NewMemoryHistory(128)
	for i := 0; i < 128; i++ {
		_ = h.Append(ctx, "t1", "u1", fmt.Sprintf("conv-%d", i), Turn{Question: "q", Answer: "a"})
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		conv := fmt.Sprintf("conv-%d", i%256)
		_ = h.Append(ctx, "t1", "u1", conv, Turn{Question: "q", Answer: "a"})
		_, _ = h.Recent(ctx, "t1", "u1", conv, 5)
	}
}
