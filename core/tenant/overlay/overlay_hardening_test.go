package overlay

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"
)

func TestOverlayDigestDeepCloneDiffAndValidation(t *testing.T) {
	temp1 := 0.2
	temp2 := 0.7
	b1 := ConfigBundle{
		Instructions: "base",
		Temperature:  &temp1,
		MaxTokens:    512,
		Extra: map[string]any{
			"nested": map[string]any{"k": "v1"},
			"list":   []any{"a", map[string]any{"x": 1}},
		},
	}
	d1 := b1.Digest()
	if len(d1) != 16 {
		t.Fatalf("expected 16-char digest, got %q", d1)
	}

	cloned := b1.Clone()
	*cloned.Temperature = 0.9
	cloned.Extra["nested"].(map[string]any)["k"] = "mutated"
	cloned.Extra["list"].([]any)[1].(map[string]any)["x"] = 99
	if *b1.Temperature != 0.2 || b1.Extra["nested"].(map[string]any)["k"] != "v1" || b1.Extra["list"].([]any)[1].(map[string]any)["x"] != 1 {
		t.Fatal("Clone must deep-copy Temperature, nested maps, and nested slices")
	}

	b2 := ConfigBundle{
		Instructions: "updated",
		Temperature:  &temp2,
		MaxTokens:    1024,
		Extra: map[string]any{
			"nested": map[string]any{"k": "v2"},
			"added":  true,
		},
	}
	diffs := DiffBundles(b1, b2)
	if len(diffs) != 6 {
		t.Fatalf("expected 6 field diffs, got %d: %+v", len(diffs), diffs)
	}
	if len(DiffBundles(b1, b1.Clone())) != 0 {
		t.Fatal("identical bundles must produce zero diffs")
	}
	bNoTemp := b1.Clone()
	bNoTemp.Temperature = nil
	if len(DiffBundles(b1, bNoTemp)) != 1 {
		t.Fatal("nil vs non-nil temperature must produce 1 diff")
	}
	if _, ok := FromContext(context.TODO()); ok {
		t.Fatal("empty context must return ok=false")
	}
	var nilCtx context.Context
	if _, ok := FromContext(nilCtx); ok {
		t.Fatal("nil context must return ok=false")
	}

	nan := math.NaN()
	neg := -0.1
	invalidBundles := []ConfigBundle{
		{Temperature: &nan},
		{Temperature: &neg},
		{MaxTokens: -1},
		{Extra: map[string]any{"bad": func() {}}},
	}
	st := NewVersionStore()
	if _, err := st.SaveDraft("  ", 0, b1); !errors.Is(err, ErrInvalidTenant) {
		t.Fatalf("expected ErrInvalidTenant on blank tenant, got %v", err)
	}
	for i, bad := range invalidBundles {
		if _, err := st.SaveDraft("t-1", 0, bad); !errors.Is(err, ErrInvalidBundle) {
			t.Errorf("invalid bundle[%d]: expected ErrInvalidBundle, got %v", i, err)
		}
	}
}

func TestVersionStoreCurrentIsolationErrorsAndConcurrency(t *testing.T) {
	st := NewVersionStore()
	if _, ok := st.Current("t-empty"); ok {
		t.Fatal("empty store must return ok=false")
	}
	if _, err := st.PublishDraft("t-empty", 0); !errors.Is(err, ErrNoDraft) {
		t.Fatalf("expected ErrNoDraft, got %v", err)
	}
	if _, err := st.Rollback("t-empty", 1); !errors.Is(err, ErrVersionNotFound) {
		t.Fatalf("expected ErrVersionNotFound, got %v", err)
	}

	temp := 0.3
	b := ConfigBundle{
		Instructions: "v1",
		Temperature:  &temp,
		Extra:        map[string]any{"tags": []any{"prod"}},
	}
	draft, err := st.SaveDraft("t-1", 0, b)
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	draft.Bundle.Extra["tags"].([]any)[0] = "tampered"

	if _, err := st.PublishDraft("t-1", 1); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("expected ErrVersionConflict on wrong expectedBase, got %v", err)
	}
	snap, err := st.PublishDraft("t-1", 0)
	if err != nil {
		t.Fatalf("PublishDraft: %v", err)
	}
	snap.Bundle.Extra["tags"].([]any)[0] = "tampered-snap"

	cur, ok := st.Current("t-1")
	if !ok || cur.Version != 1 || cur.Bundle.Extra["tags"].([]any)[0] != "prod" {
		t.Fatalf("Current returned corrupted or missing snapshot: %+v, ok=%v", cur, ok)
	}

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			tid := fmt.Sprintf("tenant-conc-%d", idx)
			_, _ = st.SaveDraft(tid, 0, b)
			_, _ = st.PublishDraft(tid, 0)
			_, _ = st.Current(tid)
			_, _ = st.Rollback(tid, 1)
		}(i)
	}
	wg.Wait()
}
