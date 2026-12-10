package sourceoftruth

import (
	"context"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestPhase1Fix6_AggregateLastAcrossMultipleEntities(t *testing.T) {
	cat, err := Compile([]MetricDef{
		{
			ID:        "tank_stock",
			Label:     "Tồn bồn",
			Unit:      "L",
			Aggregate: "last",
			Sources:   []SourceRank{{Type: "sensor", Authority: 1, Label: "cảm biến"}},
		},
	}, nil, func(u string) bool { return u == "L" })
	if err != nil {
		t.Fatalf("compile catalog: %v", err)
	}
	d1 := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC)
	store := MemoryStore{
		{ID: "f1", Metric: "tank_stock", EntityID: "T1", OccurredOn: d1, Value: contracts.Value{Kind: contracts.ValueQuantity, Number: "100", Unit: "L"}, Source: Observation{SourceType: "sensor", ObservedAt: d1}},
		{ID: "f2", Metric: "tank_stock", EntityID: "T1", OccurredOn: d2, Value: contracts.Value{Kind: contracts.ValueQuantity, Number: "150", Unit: "L"}, Source: Observation{SourceType: "sensor", ObservedAt: d2}},
		{ID: "f3", Metric: "tank_stock", EntityID: "T2", OccurredOn: d1, Value: contracts.Value{Kind: contracts.ValueQuantity, Number: "200", Unit: "L"}, Source: Observation{SourceType: "sensor", ObservedAt: d1}},
	}

	r1, err := cat.Query(context.Background(), store, MetricQuery{Metric: "tank_stock", EntityIDs: []string{"T1"}, From: d1, To: d2})
	if err != nil || r1.Total == nil || r1.Total.Number != "150" {
		t.Fatalf("single entity expected 150, got %+v (err=%v)", r1.Total, err)
	}

	r2, err := cat.Query(context.Background(), store, MetricQuery{Metric: "tank_stock", EntityIDs: []string{"T1", "T2"}, From: d1, To: d2})
	if err != nil || r2.Total == nil || r2.Total.Number != "350" {
		t.Fatalf("multi entity expected 350, got %+v (err=%v)", r2.Total, err)
	}
}
