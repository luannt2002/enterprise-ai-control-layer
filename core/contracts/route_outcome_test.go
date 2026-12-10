package contracts

import "testing"

func TestRoutePlanAndOutcomeValidation(t *testing.T) {
	for _, r := range AllRoutes {
		if !r.Valid() {
			t.Errorf("AllRoutes chứa route không Valid: %q", r)
		}
	}
	if RouteKind("BOGUS").Valid() {
		t.Fatal("route bậy không được Valid")
	}
	if len(ImplementedRoutes) != 7 {
		t.Fatalf("ImplementedRoutes = %d; muốn 7", len(ImplementedRoutes))
	}
	if !RouteSQLQuery.Implemented() || RouteAgent.Implemented() {
		t.Fatal("Implemented() phân loại sai route đã cài vs chưa cài")
	}
	if RouteSQLQuery.NeedsModel() || !RouteRAG.NeedsModel() {
		t.Fatal("NeedsModel() sai luật cứng 1")
	}
	for _, o := range AllOutcomes {
		if !o.Valid() {
			t.Errorf("AllOutcomes chứa outcome không Valid: %q", o)
		}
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
