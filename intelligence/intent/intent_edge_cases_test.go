package intent

import (
	"slices"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestIntentSetNilSafetyAndCompileValidationEdgeCases(t *testing.T) {
	var nilSet *Set
	nilSet.SetOptions(Options{})
	if nilSet.MetricKeywords() != nil || nilSet.WeakKeywords() != nil || nilSet.Names() != nil {
		t.Fatal("nil Set accessors should return nil")
	}
	if _, ok := nilSet.Def("any"); ok {
		t.Fatal("nil Set.Def should return false")
	}

	termKnown := func(s string) bool { return s == "fuel" }
	metricKnown := func(s string) bool { return s == "fuel_issued" }

	if _, err := Compile([]Def{
		{Name: ""},
		{Name: "dup", Route: string(contracts.RouteSQLQuery), Capability: "m.read", Keywords: []string{"dầu"}},
		{Name: "dup", Route: "BOGUS", Keywords: nil, Terms: []string{"unknown_term"}, MetricByTerm: map[string]string{"bad_t": "bad_m"}, Derived: "bad_d", Slots: []SlotDef{{Name: "s1", From: "invalid", Default: "bad_def"}}},
	}, termKnown, metricKnown); err == nil {
		t.Fatal("Compile should reject malformed intent definitions")
	}

	set, err := Compile([]Def{
		{Name: "fuel_q", Route: string(contracts.RouteSQLQuery), Capability: "m.read", Keywords: []string{"cấp dầu"}, Terms: []string{"fuel"}, MetricByTerm: map[string]string{"fuel": "fuel_issued"}},
		{Name: "weak_q", Route: string(contracts.RouteClarification), Keywords: []string{"hỏi"}, Weak: true},
	}, termKnown, metricKnown)
	if err != nil {
		t.Fatalf("valid Compile failed: %v", err)
	}
	if !slices.Equal(set.Names(), []string{"fuel_q", "weak_q"}) {
		t.Fatalf("Names = %v", set.Names())
	}
	if !slices.Equal(set.MetricKeywords(), []string{"cấp dầu"}) {
		t.Fatalf("MetricKeywords = %v", set.MetricKeywords())
	}
	if !slices.Equal(set.WeakKeywords(), []string{"hỏi"}) {
		t.Fatalf("WeakKeywords = %v", set.WeakKeywords())
	}
	if d, ok := set.Def("fuel_q"); !ok || d.Name != "fuel_q" {
		t.Fatalf("Def(fuel_q) = %+v %v", d, ok)
	}
}
