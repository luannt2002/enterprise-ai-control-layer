package router

import "testing"

func TestSemanticRouterMatchesAndRespectsThreshold(t *testing.T) {
	sr := NewSemanticRouter([]SemanticRoute{
		{Name: "pricing", Utterances: [][]float32{{1, 0, 0}}},
		{Name: "hr_leave", Utterances: [][]float32{{0, 1, 0}}},
	}, 0.80)

	m := sr.Match([]float32{0.95, 0.2, 0})
	if !m.Matched || m.Route != "pricing" {
		t.Fatalf("expected pricing match, got %+v", m)
	}
	miss := sr.Match([]float32{0, 0, 1})
	if miss.Matched {
		t.Fatalf("expected orthogonal vector to miss, got %+v", miss)
	}
}
