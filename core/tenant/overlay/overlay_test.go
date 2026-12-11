package overlay

import (
	"context"
	"errors"
	"testing"
)

func TestOverlayGateContextAndVersionStore(t *testing.T) {
	if !ShouldActivateDraftOverlay("draft", true, "a1b2c3d4e5f60718293a4b5c6d7e8f90") {
		t.Fatal("expected valid 3-factor draft overlay activation")
	}
	if ShouldActivateDraftOverlay("draft", true, "12345678901234567890123456789012") {
		t.Fatal("all-digit sender must not activate draft overlay")
	}
	if ShouldActivateDraftOverlay("draft", false, "a1b2c3d4e5f60718293a4b5c6d7e8f90") {
		t.Fatal("invalid key must not activate draft overlay")
	}

	ctx := WithOverlay(context.Background(), ContextOverlay{
		Bundle:          ConfigBundle{Instructions: "Draft v1"},
		SkipSideEffects: true,
		DraftBaseVer:    0,
	})
	ov, ok := FromContext(ctx)
	if !ok || !ov.SkipSideEffects || ov.Bundle.Instructions != "Draft v1" {
		t.Fatalf("unexpected context overlay: %+v (%v)", ov, ok)
	}

	store := NewVersionStore()
	if _, err := store.SaveDraft("t1", 0, ConfigBundle{Instructions: "v1"}); err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	snap1, err := store.PublishDraft("t1", 0)
	if err != nil || snap1.Version != 1 {
		t.Fatalf("PublishDraft v1: %+v, %v", snap1, err)
	}
	if _, err := store.SaveDraft("t1", 0, ConfigBundle{Instructions: "stale"}); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("expected ErrVersionConflict on stale base, got %v", err)
	}
	if _, err := store.SaveDraft("t1", 1, ConfigBundle{Instructions: "v2"}); err != nil {
		t.Fatalf("SaveDraft v2: %v", err)
	}
	snap2, err := store.PublishDraft("t1", 1)
	if err != nil || snap2.Version != 2 {
		t.Fatalf("PublishDraft v2: %+v, %v", snap2, err)
	}
	diffs := DiffBundles(snap1.Bundle, snap2.Bundle)
	if len(diffs) != 1 || diffs[0].Field != "instructions" {
		t.Fatalf("unexpected diff: %+v", diffs)
	}
	rb, err := store.Rollback("t1", 1)
	if err != nil || rb.Version != 3 || rb.Bundle.Instructions != "v1" {
		t.Fatalf("Rollback: %+v, %v", rb, err)
	}
}
