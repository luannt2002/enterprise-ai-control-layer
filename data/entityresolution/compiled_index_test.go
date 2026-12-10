package entityresolution

import (
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestPhase1Fix4_CompiledIndexMatchesResolve(t *testing.T) {
	entities := []Entity{
		{ID: "EX-03", Type: "machine", Key: "EX-03", Name: "Máy xúc 03", Aliases: []Alias{{Text: "máy 03", Source: "master"}}},
		{ID: "EX-04", Type: "machine", Key: "EX-04", Name: "Máy xúc 04", Aliases: []Alias{{Text: "máy 04", Source: "master"}}},
	}
	ci := Compile(entities)
	res := ci.Resolve(contracts.NormalizedInput{Raw: "Hôm nay máy 03 và EX-04 chạy tốt"})
	if len(res.Entities) != 2 {
		t.Fatalf("expected 2 entities, got %d (%+v)", len(res.Entities), res.Entities)
	}
	if res.Entities[0].ID != "EX-03" || res.Entities[1].ID != "EX-04" {
		t.Fatalf("unexpected resolved IDs: %+v", res.Entities)
	}
}
