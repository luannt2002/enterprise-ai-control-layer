package contracts

import "testing"

func TestRoutePlanAndOutcomeValidation(t *testing.T) {
	routes := AllRoutes()
	for _, r := range routes {
		if !r.Valid() {
			t.Errorf("AllRoutes chứa route không Valid: %q", r)
		}
	}
	routes[0] = RouteKind("MUTATED")
	if AllRoutes()[0] == RouteKind("MUTATED") {
		t.Fatal("AllRoutes() must return an immutable copy")
	}
	if RouteKind("BOGUS").Valid() {
		t.Fatal("route bậy không được Valid")
	}
	impl := ImplementedRoutes()
	if len(impl) != 7 {
		t.Fatalf("ImplementedRoutes = %d; muốn 7", len(impl))
	}
	impl[0] = RouteKind("MUTATED")
	if ImplementedRoutes()[0] == RouteKind("MUTATED") {
		t.Fatal("ImplementedRoutes() must return an immutable copy")
	}
	if !RouteSQLQuery.Implemented() || RouteAgent.Implemented() {
		t.Fatal("Implemented() phân loại sai route đã cài vs chưa cài")
	}
	if RouteSQLQuery.NeedsModel() || !RouteRAG.NeedsModel() {
		t.Fatal("NeedsModel() sai luật cứng 1")
	}
	outcomes := AllOutcomes()
	for _, o := range outcomes {
		if !o.Valid() {
			t.Errorf("AllOutcomes chứa outcome không Valid: %q", o)
		}
	}
	outcomes[0] = Outcome("MUTATED")
	if AllOutcomes()[0] == Outcome("MUTATED") {
		t.Fatal("AllOutcomes() must return an immutable copy")
	}
	if !ClaimEvidence.Valid() || !ClaimExpert.Valid() || ClaimKind("unknown").Valid() {
		t.Fatal("ClaimKind.Valid() mismatch")
	}
	if k, ok := ParseClaimKind("evidence"); !ok || k != ClaimEvidence {
		t.Fatalf("ParseClaimKind(evidence) = %q, %v", k, ok)
	}
	if k, ok := ParseClaimKind("expert"); !ok || k != ClaimExpert {
		t.Fatalf("ParseClaimKind(expert) = %q, %v", k, ok)
	}
	if _, ok := ParseClaimKind("bogus"); ok {
		t.Fatal("ParseClaimKind(bogus) must return false")
	}
	if Outcome("BOGUS").Valid() {
		t.Fatal("outcome bậy không được Valid")
	}
	if !EntryQuery.Valid() || EntryType("BOGUS").Valid() {
		t.Fatal("EntryType.Valid() sai")
	}
	if !StepRetrieve.Valid() || StepKind("BOGUS").Valid() {
		t.Fatal("StepKind.Valid() sai")
	}

	okPlan := RoutePlan{
		Route:   RouteRAG,
		Outcome: OutcomeResolved,
		Steps:   []Step{{Kind: StepRetrieve, Name: "knowledge"}, {Kind: StepGenerate, Name: "answer"}},
	}
	if err := okPlan.Validate(); err != nil {
		t.Fatalf("RoutePlan hợp lệ lại lỗi: %v", err)
	}

	badPlans := []RoutePlan{
		{Route: "INVALID"},
		{Route: RouteSQLQuery, Outcome: "INVALID"},
		{Route: RouteSQLQuery, Steps: []Step{{Kind: "INVALID", Name: "x"}}},
		{Route: RouteSQLQuery, Steps: []Step{{Kind: StepTool, Name: "   "}}},
	}
	for _, bp := range badPlans {
		if err := bp.Validate(); err == nil {
			t.Errorf("RoutePlan không hợp lệ %+v phải báo lỗi", bp)
		}
	}
}

func BenchmarkContextPackageIndexVsByID(b *testing.B) {
	pkg := ContextPackage{Evidence: make([]Evidence, 200)}
	for i := range pkg.Evidence {
		pkg.Evidence[i] = Evidence{ID: string(rune('A'+i%26)) + "-" + string(rune('0'+i%10)) + "-" + string(rune('a'+i/26))}
	}
	target := pkg.Evidence[199].ID

	b.Run("ByID_Linear_ON", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = pkg.ByID(target)
		}
	})
	b.Run("Index_Map_O1", func(b *testing.B) {
		idx := pkg.Index()
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = idx[target]
		}
	})
}
