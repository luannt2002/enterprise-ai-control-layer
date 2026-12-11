package tenant

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestTenantRuntimeNowPlaceholdersAndIntentOptions(t *testing.T) {
	var nilRT *Runtime
	if nilRT.Now().IsZero() {
		t.Fatal("nil Runtime.Now() must return non-zero UTC time")
	}
	emptyRT := &Runtime{}
	if emptyRT.Now().IsZero() {
		t.Fatal("Runtime with nil Location must return non-zero UTC time")
	}

	names := AllowedPlaceholderNames()
	if len(names) == 0 || !slices.Contains(names, "metric_label") {
		t.Fatalf("unexpected AllowedPlaceholderNames: %v", names)
	}
	names[0] = "mutated"
	if !IsAllowedPlaceholder("metric_label") || IsAllowedPlaceholder("mutated") {
		t.Fatal("AllowedPlaceholderNames must return a defensive clone")
	}

	rt, err := Load(filepath.Join("..", "..", "tenants", "construction", "pack"))
	if err != nil {
		t.Fatalf("Load construction pack: %v", err)
	}
	opts := buildIntentOptions(rt, intentsFile{})
	if len(opts.SourceNames("")) == 0 {
		t.Fatal("SourceNames('') should return all precompiled source names")
	}
	ids := rt.Metrics.MetricIDs()
	if len(ids) == 0 {
		t.Fatal("expected metrics in construction pack")
	}
	firstID := ids[0]
	def, _ := rt.Metrics.Metric(firstID)
	_ = opts.SourceNames(firstID)
	if !opts.QuantityFits(firstID, contracts.Value{Kind: contracts.ValueQuantity, Number: "10", Unit: def.Unit}) {
		t.Fatal("QuantityFits must accept matching unit")
	}
	if opts.QuantityFits("nonexistent_metric", contracts.Value{Kind: contracts.ValueQuantity, Number: "10", Unit: def.Unit}) {
		t.Fatal("QuantityFits must reject unknown metric")
	}
	_ = opts.ValueInRange(firstID, contracts.Value{Kind: contracts.ValueQuantity, Number: "10", Unit: def.Unit})
	if opts.ValueInRange("nonexistent_metric", contracts.Value{Kind: contracts.ValueQuantity, Number: "10", Unit: def.Unit}) {
		t.Fatal("ValueInRange must reject unknown metric")
	}
	_, _, _ = opts.DerivedOperands("nonexistent_derived")
	for _, u := range rt.Normalizer.Units() {
		if len(opts.UnitAliases(u.Dimension)) > 0 {
			break
		}
	}
	_ = opts.Measurable("nonexistent_term")
	_ = opts.Labels("hello", 0, 5)
}
