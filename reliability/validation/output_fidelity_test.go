package validation

import (
	"strings"
	"testing"
)

func TestOutputFidelityDegenerationCritiqueAndCrossRow(t *testing.T) {
	loop := strings.Repeat("please wait a moment ", 15)
	if res := DetectDegeneration(loop, 20, 0.28, 0.45); !res.Degenerated {
		t.Fatalf("expected repetition loop detected, got %+v", res)
	}
	table := "| Plan | Price |\n|---|---|\n| Basic | 100 |\n| Standard | 200 |\n| Enterprise | 500 |"
	if res := DetectDegeneration(table, 20, 0.28, 0.45); res.Degenerated {
		t.Fatalf("legitimate table must not trigger degeneration: %+v", res)
	}

	cr := ParseCritiqueTokens("Annual leave is 12 days [Supported]. Bonus is 50% [Unsupported].")
	if cr.SupportedCount != 1 || cr.UnsupportedCount != 1 || !ShouldRefuseCritique(cr, 0.5) {
		t.Fatalf("unexpected critique parse: %+v", cr)
	}
	if strings.Contains(cr.Cleaned, "[Supported]") || strings.Contains(cr.Cleaned, "[Unsupported]") {
		t.Fatalf("markers not stripped: %q", cr.Cleaned)
	}

	rows := []string{
		"Starter package costs 2500000 VND per year",
		"Enterprise package costs 9800000 VND per year",
	}
	if m := DetectCrossRowMisattribution("Starter package costs 9800000 VND", rows); len(m) == 0 {
		t.Fatal("expected cross-row misattribution detected")
	}
	if m := DetectCrossRowMisattribution("Starter package costs 2500000 VND", rows); len(m) != 0 {
		t.Fatalf("valid attribution must not fail: %+v", m)
	}
}
