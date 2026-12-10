package pipeline

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func TestTrimContextBudgetKeepsTopAndDropsOverflow(t *testing.T) {
	ev := []contracts.Evidence{
		{ID: "D1#0", Text: strings.Repeat("a", 300)},
		{ID: "D1#1", Text: strings.Repeat("b", 300)},
		{ID: "D1#2", Text: strings.Repeat("c", 300)},
	}
	var why traces.Why
	kept := trimContextBudget(ev, 210, "", &why)
	if len(kept) != 2 || kept[0].ID != "D1#0" || kept[1].ID != "D1#1" {
		t.Fatalf("got %v, want D1#0 and D1#1", kept)
	}
	if len(why.Context.Rejected) != 1 || !strings.Contains(why.Context.Rejected[0], "D1#2") {
		t.Fatalf("expected D1#2 rejection trace, got %v", why.Context.Rejected)
	}
}

func TestTrimContextBudgetAlwaysPreservesTopChunk(t *testing.T) {
	ev := []contracts.Evidence{
		{ID: "D1#0", Text: strings.Repeat("x", 1500)},
		{ID: "D1#1", Text: strings.Repeat("y", 300)},
	}
	var why traces.Why
	kept := trimContextBudget(ev, 200, "", &why)
	if len(kept) != 1 || kept[0].ID != "D1#0" {
		t.Fatalf("expected top chunk preserved even when exceeding budget, got %v", kept)
	}
}
