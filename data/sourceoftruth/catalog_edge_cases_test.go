package sourceoftruth

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestSourceOfTruthCatalogAndErrorEdgeCases(t *testing.T) {
	var nilCat *Catalog
	if got := nilCat.SourceLabel("fuel", "erp"); got != "erp" {
		t.Fatalf("nil Catalog.SourceLabel = %q", got)
	}

	cat, err := Compile(
		[]MetricDef{
			{
				ID: "fuel_issued", Label: "Dầu cấp", Unit: "L", Min: "0", Max: "10000",
				Sources: []SourceRank{{Type: "warehouse", Authority: 1, Label: "Phiếu kho"}},
			},
			{
				ID: "hours_worked", Label: "Giờ chạy", Unit: "h",
				Sources: []SourceRank{{Type: "sensor", Authority: 1}},
			},
		},
		nil,
		func(u string) bool { return u == "L" || u == "h" },
	)
	if err != nil {
		t.Fatal(err)
	}
	if ids := cat.MetricIDs(); !slices.Equal(ids, []string{"fuel_issued", "hours_worked"}) {
		t.Fatalf("MetricIDs = %v", ids)
	}
	if lbl := cat.SourceLabel("fuel_issued", "warehouse"); lbl != "Phiếu kho" {
		t.Fatalf("SourceLabel = %q", lbl)
	}
	if lbl := cat.SourceLabel("fuel_issued", "unknown"); lbl != "unknown" {
		t.Fatalf("SourceLabel fallback = %q", lbl)
	}

	def, _ := cat.Metric("fuel_issued")
	if err := def.InRange("500"); err != nil {
		t.Fatalf("InRange valid = %v", err)
	}
	if err := def.InRange("-1"); err == nil {
		t.Error("InRange below min should error")
	}
	if err := def.InRange("10001"); err == nil {
		t.Error("InRange above max should error")
	}
	if err := def.InRange("not-a-num"); err == nil {
		t.Error("InRange non-numeric should error")
	}

	now := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
	if _, err := cat.Derive(context.Background(), MemoryStore{}, "missing", nil, now, now); err == nil {
		t.Error("Derive unknown metric should error")
	}
	if _, err := cat.Compare(context.Background(), MemoryStore{}, "fuel_issued", "hours_worked", nil, now, now); err == nil {
		t.Error("Compare different units should error")
	}
	if _, err := cat.Compare(context.Background(), MemoryStore{}, "fuel_issued", "missing", nil, now, now); err == nil {
		t.Error("Compare unknown metric should error")
	}
}
