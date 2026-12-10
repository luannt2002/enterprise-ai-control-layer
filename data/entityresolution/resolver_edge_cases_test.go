package entityresolution

import (
	"context"
	"slices"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestEntityResolutionExpandLineageCycleAndEdgeCases(t *testing.T) {
	var nilIdx *CompiledIndex
	if got := nilIdx.Resolve(contracts.NormalizedInput{Raw: "EX-03"}); len(got.Entities) != 0 {
		t.Fatalf("nil CompiledIndex should return empty resolution")
	}

	dir := MemoryDirectory{
		{ID: "PRJ-A", Type: "project", Key: "PRJ-A", Name: "Dự án A"},
		{ID: "EX-03", Type: "machine", Key: "EX-03", Name: "Máy xúc 03", Parent: "PRJ-A"},
		{ID: "CYC-1", Type: "machine", Key: "CYC-1", Name: "C1", Parent: "CYC-2"},
		{ID: "CYC-2", Type: "machine", Key: "CYC-2", Name: "C2", Parent: "CYC-1"},
	}

	ctx := context.Background()
	if got, err := Expand(ctx, dir, ""); err != nil || len(got) != 0 {
		t.Fatalf("Expand empty id = %v %v", got, err)
	}
	if got, err := Lineage(ctx, dir, ""); err != nil || len(got) != 0 {
		t.Fatalf("Lineage empty id = %v %v", got, err)
	}

	expanded, err := Expand(ctx, dir, "PRJ-A")
	if err != nil || !slices.Equal(expanded, []string{"PRJ-A", "EX-03"}) {
		t.Fatalf("Expand(PRJ-A) = %v %v", expanded, err)
	}
	lin, err := Lineage(ctx, dir, "EX-03")
	if err != nil || !slices.Equal(lin, []string{"EX-03", "PRJ-A"}) {
		t.Fatalf("Lineage(EX-03) = %v %v", lin, err)
	}

	cycExp, err := Expand(ctx, dir, "CYC-1")
	if err != nil || len(cycExp) != 2 {
		t.Fatalf("Expand cyclic graph = %v %v", cycExp, err)
	}
	cycLin, err := Lineage(ctx, dir, "CYC-1")
	if err != nil || len(cycLin) != 2 {
		t.Fatalf("Lineage cyclic graph = %v %v", cycLin, err)
	}

	machines, err := dir.Entities(ctx, "machine")
	if err != nil || len(machines) != 3 {
		t.Fatalf("MemoryDirectory filter = %d %v", len(machines), err)
	}
}
