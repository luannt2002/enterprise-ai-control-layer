package rag

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestBM25ScorerNormalizesChunkLengthAndTFSaturation(t *testing.T) {
	filler := strings.Repeat("alpha beta gamma delta epsilon zeta ", 12)
	docs := []Document{
		{ID: "LONG", Tenant: "t", Version: 1, Status: StatusApproved, ACL: []string{"emp"}, Title: "Notes", Body: filler + "warranty claim process."},
		{ID: "SHORT", Tenant: "t", Version: 1, Status: StatusApproved, ACL: []string{"emp"}, Title: "Notes", Body: "warranty claim warranty claim."},
		{ID: "OTHER", Tenant: "t", Version: 1, Status: StatusApproved, ACL: []string{"emp"}, Title: "Notes", Body: "unrelated shipping schedule."},
	}
	ix := NewMemoryIndex("t", docs)
	ix.Now = func() time.Time { return time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC) }
	ix.LexicalScorer = DefaultBM25Scorer()
	ix.MinScore = 0.1

	pr := contracts.Principal{ID: "u1", TenantID: "t", Kind: contracts.PrincipalUser, Roles: []string{"emp"}}
	ev, err := ix.Retrieve(context.Background(), pr, "warranty claim", 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ev) < 2 {
		t.Fatalf("expected at least 2 hits, got %d", len(ev))
	}
	if ev[0].Source.DocumentID != "SHORT" {
		t.Fatalf("expected SHORT to outrank LONG under BM25 length normalization, got %s first (scores %.4f vs %.4f)",
			ev[0].Source.DocumentID, ev[0].Confidence, ev[1].Confidence)
	}
}
