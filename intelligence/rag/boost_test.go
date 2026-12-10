package rag

import (
	"context"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestNewBoostEngineRejectsInvalidRules(t *testing.T) {
	cases := []BoostRule{
		{Name: "empty", QueryRegex: "", Bonus: 0.9},
		{Name: "bad-regex", QueryRegex: "[unclosed", Bonus: 0.9},
		{Name: "bad-doc-regex", QueryRegex: "POL-\\d+", DocRegex: "(unclosed", Bonus: 0.9},
		{Name: "bonus-over-1", QueryRegex: "POL-\\d+", Bonus: 1.5},
		{Name: "bonus-negative", QueryRegex: "POL-\\d+", Bonus: -0.1},
		{Name: "head-negative", QueryRegex: "POL-\\d+", Bonus: 0.8, HeadRunes: -5},
	}
	for _, tc := range cases {
		if _, err := NewBoostEngine([]BoostRule{tc}); err == nil {
			t.Errorf("rule %q: expected error, got nil", tc.Name)
		}
	}
}

func TestBoostEnginePrefersHeadMatch(t *testing.T) {
	eng, err := NewBoostEngine([]BoostRule{
		{Name: "code", QueryRegex: `POL-\d{4}`, Bonus: 0.80, HeadBonus: 0.96, HeadRunes: 30},
	})
	if err != nil {
		t.Fatal(err)
	}
	headScore := eng.Compute("Details of POL-2026", "POL-2026 governs travel expenses.")
	bodyScore := eng.Compute("Details of POL-2026", "General introduction text that is long enough before mentioning POL-2026 at the end.")
	missScore := eng.Compute("Details of POL-2026", "Unrelated guideline without any code.")
	if headScore != 0.96 || bodyScore != 0.80 || missScore != 0 {
		t.Fatalf("got head=%v body=%v miss=%v, want 0.96 0.80 0", headScore, bodyScore, missScore)
	}
}

func TestBoostEngineRespectsACLAndTenantIsolation(t *testing.T) {
	eng, err := NewBoostEngine([]BoostRule{
		{Name: "policy-code", QueryRegex: `SOP-\d{3}`, Bonus: 0.95},
	})
	if err != nil {
		t.Fatal(err)
	}
	docs := []Document{
		{ID: "SECRET", Tenant: "t", Version: 1, Status: StatusApproved, ACL: []string{"exec"}, Title: "SOP-999", Body: "SOP-999 executive compensation."},
		{ID: "PUBLIC", Tenant: "t", Version: 1, Status: StatusApproved, ACL: []string{"emp"}, Title: "SOP-101", Body: "SOP-101 office access card."},
	}
	ix := NewMemoryIndex("t", docs)
	ix.Now = func() time.Time { return time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC) }
	ix.Booster = eng

	emp := contracts.Principal{ID: "u1", TenantID: "t", Kind: contracts.PrincipalUser, Roles: []string{"emp"}}
	ev, err := ix.Retrieve(context.Background(), emp, "Explain SOP-999", 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ev) != 0 {
		t.Fatalf("boost leaked unauthorized document: %v", ev)
	}

	ev, err = ix.Retrieve(context.Background(), emp, "Explain SOP-101", 3)
	if err != nil || len(ev) != 1 || ev[0].Source.DocumentID != "PUBLIC" {
		t.Fatalf("expected PUBLIC boosted match, got %v err=%v", ev, err)
	}
}
