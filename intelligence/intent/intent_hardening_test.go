package intent

import (
	"sync"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

func TestIntentSetOptionsAdjacentDefaultPeriodAndConcurrency(t *testing.T) {
	defs := []Def{
		{
			Name:         "fuel_total",
			Route:        string(contracts.RouteSQLQuery),
			Template:     "fuel_tpl",
			Capability:   "metrics.read",
			MetricByTerm: map[string]string{"fuel": "fuel"},
			Keywords:     []string{"nhiên liệu", "dầu"},
			Terms:        []string{"fuel"},
			Slots:        []SlotDef{{Name: "entity", From: "entity", Types: []string{"project"}, Required: true}, {Name: "period", From: "period", Default: "this_month", Required: true}},
		},
		{
			Name:       "policy_rag",
			Route:      string(contracts.RouteRAG),
			Template:   "rag_tpl",
			Capability: "knowledge.read",
			Keywords:   []string{"quy định", "chính sách"},
		},
	}
	set, err := Compile(defs, func(term string) bool { return term == "fuel" }, func(m string) bool { return m == "fuel" })
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	set.SetOptions(Options{
		Unsupported:           []Unsupported{{Name: "forecast", Template: "unsup_tpl", Cues: []string{"dự báo"}}},
		IgnorePhrases:         []string{"xin chào"},
		DefaultTerms:          []string{"fuel"},
		FocusMarkers:          []string{"đúng không"},
		QuantityMarkers:       []string{"bao nhiêu"},
		ComparisonMarkers:     []string{"so với"},
		DismissMarkers:        []string{"bỏ qua"},
		PurposeMarkers:        []string{"để báo cáo"},
		NegationMarkers:       []string{"không phải"},
		ConditionMarkers:      []string{"nếu"},
		ConditionCloseMarkers: []string{"thì"},
		SourceVerbs:           []string{"ghi nhận"},
		NeutralWords:          []string{"thông tin"},
		QuantityFits:          func(metric string, v contracts.Value) bool { return metric == "fuel" && v.Unit == "L" },
		ValueInRange:          func(metric string, v contracts.Value) bool { return metric == "fuel" && v.Number != "999999" },
		DerivedOperands:       func(id string) (string, string, bool) { return "", "", false },
		UnitAliases:           func(dim string) []string { return []string{"lít"} },
		Measurable:            func(term string) bool { return term == "fuel" },
		SourceNames:           func(metric string) []string { return []string{"ERP"} },
	})

	if adjacent("abc", contracts.Span{Start: -2, End: -1}, contracts.Span{Start: 1, End: 2}) {
		t.Fatal("adjacent must return false for negative span end")
	}
	rawNest := "ngày 1 trong tháng 10"
	end1 := len("ngày 1")
	start2 := len("ngày 1 trong ")
	if !adjacent(rawNest, contracts.Span{Start: 0, End: end1}, contracts.Span{Start: start2, End: len(rawNest)}) {
		t.Fatal("adjacent must recognize folded nesting word 'trong'")
	}
	rawNoNest := "ngày 1 và tháng 10"
	if adjacent(rawNoNest, contracts.Span{Start: 0, End: len("ngày 1")}, contracts.Span{Start: len("ngày 1 và "), End: len(rawNoNest)}) {
		t.Fatal("adjacent must reject non-nesting word 'và'")
	}

	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	if v, ok := defaultPeriod("today", now); !ok || v.Text != "2026-12-11" {
		t.Fatalf("defaultPeriod today = %+v, %v", v, ok)
	}
	if v, ok := defaultPeriod("this_month", now); !ok || v.Text != "2026-12-01/2026-12-31" {
		t.Fatalf("defaultPeriod this_month = %+v, %v", v, ok)
	}
	if _, ok := defaultPeriod("unknown", now); ok {
		t.Fatal("unknown defaultPeriod must return ok=false")
	}

	if !set.inRange("fuel", contracts.Value{Kind: contracts.ValueQuantity, Number: "100", Unit: "L"}) {
		t.Fatal("inRange should accept valid fuel value")
	}
	if set.inRange("fuel", contracts.Value{Kind: contracts.ValueQuantity, Number: "999999", Unit: "L"}) {
		t.Fatal("inRange should reject out-of-range fuel value")
	}
	if !set.fitsAnyMetric(contracts.Value{Kind: contracts.ValueQuantity, Number: "100", Unit: "L"}) {
		t.Fatal("fitsAnyMetric should match fuel unit L")
	}
	if set.fitsAnyMetric(contracts.Value{Kind: contracts.ValueQuantity, Number: "100", Unit: "kg"}) {
		t.Fatal("fitsAnyMetric should reject non-matching unit kg")
	}
	if !set.UnsupportedCue("dự báo nhiên liệu tháng sau") {
		t.Fatal("UnsupportedCue should detect 'dự báo'")
	}
	if !requires(defs[0], "fuel") || requires(defs[0], "other") {
		t.Fatal("requires mismatch")
	}

	eng, _ := normalization.Compile(normalization.Lexicon{
		Units: []normalization.UnitDef{{Unit: "L", Kind: "quantity", Dimension: "volume", ToBase: "1", Aliases: []string{"lít"}}},
		Terms: []normalization.TermDef{{Term: "fuel", Label: "nhiên liệu", DefaultUnit: "L", Aliases: []string{"nhiên liệu", "dầu"}}},
	})
	in := eng.Normalize("nhiên liệu PRJ-A 100 lít để báo cáo", normalization.Options{Now: now})
	res := contracts.Resolution{Entities: []contracts.EntityRef{{ID: "PRJ-A", Type: "project", Key: "PRJ-A", Name: "PRJ-A", Start: 11, End: 16}}}
	_ = set.backgroundRanges(in.Raw)
	_ = set.neutralOnly("thông tin", "fuel_total")
	_ = set.volumeFigure(in)
	_ = set.metricWord("nhiên liệu")

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got := set.Classify(in, res, now)
			if got.Intent.Name != "fuel_total" {
				t.Errorf("concurrent Classify = %q, want fuel_total", got.Intent.Name)
			}
		}()
	}
	wg.Wait()
}
