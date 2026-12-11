package auth

import (
	"errors"
	"testing"
	"time"
)

func TestPKCEAndPendingStateStoreSingleUse(t *testing.T) {
	verifier, err := GeneratePKCEVerifier()
	if err != nil || len(verifier) < 40 {
		t.Fatalf("GeneratePKCEVerifier: %q, %v", verifier, err)
	}
	ch := PKCEChallengeS256(verifier)
	if ch == "" || ch == verifier {
		t.Fatalf("unexpected challenge: %q", ch)
	}
	state, err := GenerateOAuthState()
	if err != nil || len(state) < 30 {
		t.Fatalf("GenerateOAuthState: %q, %v", state, err)
	}

	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	store := NewPendingStateStore(5*time.Minute, 2)
	store.now = func() time.Time { return now }

	if err := store.Put("s1", verifier, "/a"); err != nil {
		t.Fatalf("Put s1: %v", err)
	}
	if err := store.Put("s2", verifier, "/b"); err != nil {
		t.Fatalf("Put s2: %v", err)
	}
	if err := store.Put("s3", verifier, "/c"); err != nil {
		t.Fatalf("Put s3: %v", err)
	}

	if _, err := store.Take("s1"); !errors.Is(err, ErrStateNotFound) {
		t.Fatalf("expected oldest state s1 evicted, got %v", err)
	}
	got, err := store.Take("s2")
	if err != nil || got.Redirect != "/b" {
		t.Fatalf("Take s2: %+v, %v", got, err)
	}
	if _, err := store.Take("s2"); !errors.Is(err, ErrStateNotFound) {
		t.Fatalf("expected single-use replay protection on s2, got %v", err)
	}
	now = now.Add(6 * time.Minute)
	if _, err := store.Take("s3"); !errors.Is(err, ErrStateNotFound) {
		t.Fatalf("expected expired state s3 rejected, got %v", err)
	}
}
