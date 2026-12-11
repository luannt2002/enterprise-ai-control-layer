package sourceoftruth

import (
	"context"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestSourceOfTruthBoundsDerivedCollisionsCalendarAndTieBreak(t *testing.T) {
	unitOK := func(u string) bool { return u == "L" || u == "kg" }
	baseMetrics := []MetricDef{
		{ID: "plan", Label: "Plan", Unit: "L", Aggregate: AggSum, Sources: []SourceRank{{Type: "erp", Authority: 1}}},
		{ID: "actual", Label: "Actual", Unit: "L", Aggregate: AggSum, Sources: []SourceRank{{Type: "iot", Authority: 1}}},
	}

	if _, err := Compile([]MetricDef{{ID: "m1", Unit: "L", Aggregate: AggSum, Tolerance: "-1", Sources: []SourceRank{{Type: "erp", Authority: 1}}}}, nil, unitOK); err == nil {
		t.Fatal("negative tolerance must be rejected")
	}
	if _, err := Compile([]MetricDef{{ID: "m1", Unit: "L", Aggregate: AggSum, Min: "100", Max: "10", Sources: []SourceRank{{Type: "erp", Authority: 1}}}}, nil, unitOK); err == nil {
		t.Fatal("min > max must be rejected")
	}
	if _, err := Compile(baseMetrics, []DerivedDef{{ID: "plan", Left: "actual", Right: "plan", Op: OpSubtract}}, unitOK); err == nil {
		t.Fatal("derived ID colliding with metric ID must be rejected")
	}
	if _, err := Compile(baseMetrics, []DerivedDef{
		{ID: "diff", Left: "actual", Right: "plan", Op: OpSubtract},
		{ID: "diff", Left: "actual", Right: "plan", Op: OpSubtract},
	}, unitOK); err == nil {
		t.Fatal("duplicate derived ID must be rejected")
	}

	cat, err := Compile(baseMetrics, []DerivedDef{{ID: "diff", Label: "Diff", Left: "actual", Right: "plan", Op: OpSubtract}}, unitOK)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if d, ok := cat.Derived("diff"); !ok || d.ID != "diff" {
		t.Fatalf("Derived('diff') = %+v, %v", d, ok)
	}
	uncompiled := MetricDef{Sources: []SourceRank{{Type: "erp", Authority: 2}}}
	if got := uncompiled.authorityOf("erp"); got != 2 {
		t.Fatalf("uncompiled authorityOf(erp) = %d, want 2", got)
	}
	if got := uncompiled.authorityOf("unknown"); got != unknownAuthority {
		t.Fatalf("uncompiled authorityOf(unknown) = %d, want %d", got, unknownAuthority)
	}

	day := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	sameObs := time.Date(2026, 12, 11, 14, 30, 0, 0, time.UTC)
	store := MemoryStore{
		{ID: "f-2", Metric: "actual", EntityID: "E-1", OccurredOn: sameObs, Value: contracts.Value{Kind: contracts.ValueQuantity, Number: "120", Unit: "L"}, Source: Observation{ID: "s2", SourceType: "iot", ObservedAt: sameObs}},
		{ID: "f-1", Metric: "plan", EntityID: "E-1", OccurredOn: sameObs, Value: contracts.Value{Kind: contracts.ValueQuantity, Number: "100", Unit: "L"}, Source: Observation{ID: "s1", SourceType: "erp", ObservedAt: sameObs}},
	}
	res, err := cat.Derive(context.Background(), store, "diff", []string{"E-1"}, day, day)
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}
	if res.Total == nil || res.Total.Number != "20" {
		t.Fatalf("expected Derive total 20 on same calendar day with 14:30 timestamp, got %+v", res.Total)
	}
	if len(res.UsedSources) != 2 {
		t.Fatalf("expected merged UsedSources from both operands, got %v", res.UsedSources)
	}
}

func TestReconcileGroupApproxDoesNotPolluteHigherAuthorityExact(t *testing.T) {
	cat, err := Compile([]MetricDef{
		{ID: "rev", Unit: "VND", Aggregate: AggSum, Tolerance: "0", Sources: []SourceRank{{Type: "erp", Authority: 1}, {Type: "draft", Authority: 2}}},
	}, nil, func(string) bool { return true })
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	day := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	store := MemoryStore{
		{ID: "f-erp", Metric: "rev", EntityID: "e1", OccurredOn: day, Value: contracts.Value{Number: "100", Unit: "VND", Approx: false}, Source: Observation{SourceType: "erp"}},
		{ID: "f-draft", Metric: "rev", EntityID: "e1", OccurredOn: day, Value: contracts.Value{Number: "100", Unit: "VND", Approx: true}, Source: Observation{SourceType: "draft"}},
	}
	res, err := cat.Query(context.Background(), store, MetricQuery{Metric: "rev", EntityIDs: []string{"e1"}, From: day, To: day})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if res.Approx {
		t.Fatal("lower-authority approximate source must not mark authoritative exact result as Approx")
	}
}
