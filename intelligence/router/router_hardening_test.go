package router

import (
	"sync"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

func TestRouterUnknownIntentEscalationUnresolvedAndConcurrency(t *testing.T) {
	defs := []intent.Def{
		{Name: "fuel_q", Route: string(contracts.RouteSQLQuery), Template: "tpl_fuel", Capability: "metrics.read", Terms: []string{"fuel"}, MetricByTerm: map[string]string{"fuel": "fuel"}, Keywords: []string{"nhiên liệu"}},
		{Name: "escalate_q", Route: string(contracts.RouteHumanEscalation), Template: "tpl_esc", Capability: "metrics.read", Keywords: []string{"khiếu nại"}},
		{Name: "rag_q", Route: string(contracts.RouteRAG), Template: "tpl_rag", Capability: "metrics.read", Keywords: []string{"quy định"}},
	}
	set, err := intent.Compile(defs, func(string) bool { return true }, func(m string) bool { return m == "fuel" })
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	pol := policy.Policy{Roles: map[string]policy.RoleDef{
		"mgr": {Capabilities: []string{"metrics.read"}, Scope: policy.ScopeAll},
	}}
	pol.Compile()
	pr := contracts.Principal{ID: "u-1", TenantID: "t-1", Kind: contracts.PrincipalUser, Roles: []string{"mgr"}}
	st := Settings{UnmatchedRoute: string(contracts.RouteRAG), UnmatchedTemplate: "tpl_rag"}
	lin := func(e contracts.EntityRef) []string { return []string{e.Key} }

	unknownPlan := Route(set, intent.Result{Intent: contracts.Intent{Name: "nonexistent"}}, contracts.NormalizedInput{}, pr, pol, st, lin)
	if unknownPlan.Route != contracts.RouteReject || unknownPlan.Outcome != contracts.OutcomeOutOfScope {
		t.Fatalf("unknown intent must fail closed to RouteReject/OutcomeOutOfScope, got %+v", unknownPlan)
	}

	escPlan := Route(set, intent.Result{Intent: contracts.Intent{Name: "escalate_q"}}, contracts.NormalizedInput{}, pr, pol, st, lin)
	if escPlan.Route != contracts.RouteHumanEscalation || escPlan.Outcome != contracts.OutcomeHumanReviewRequired {
		t.Fatalf("escalation intent must set OutcomeHumanReviewRequired, got %+v", escPlan)
	}

	unmatchedPlan := Route(set, intent.Result{}, contracts.NormalizedInput{}, pr, pol, st, lin)
	if unmatchedPlan.Route != contracts.RouteRAG || len(unmatchedPlan.Steps) == 0 {
		t.Fatalf("unmatched RouteRAG must populate Steps, got %+v", unmatchedPlan)
	}

	ambigPlan := Route(set, intent.Result{Ambiguous: []string{"fuel_q", "rag_q"}}, contracts.NormalizedInput{}, pr, pol, st, lin)
	if ambigPlan.Route != contracts.RouteClarification || ambigPlan.Outcome != contracts.OutcomeClarificationRequired {
		t.Fatalf("ambiguous intents must route to clarification, got %+v", ambigPlan)
	}

	needTermPlan := Route(set, intent.Result{NeedTerm: []string{"fuel_q"}}, contracts.NormalizedInput{}, pr, pol, st, lin)
	if needTermPlan.Route != contracts.RouteClarification {
		t.Fatalf("NeedTerm must route to clarification, got %+v", needTermPlan)
	}

	needMeanPlan := Route(set, intent.Result{
		NeedMeaning: []string{"fuel_q"},
		Mentioned:   []contracts.EntityRef{{Key: "PRJ-A"}},
	}, contracts.NormalizedInput{}, pr, pol, st, lin)
	if needMeanPlan.Route != contracts.RouteClarification {
		t.Fatalf("NeedMeaning in-scope must route to clarification, got %+v", needMeanPlan)
	}

	if _, ok := normalizeUnit32([]float32{0, 0, 0}); ok {
		t.Fatal("zero vector normalizeUnit32 should return ok=false")
	}

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := Route(set, intent.Result{Intent: contracts.Intent{Name: "fuel_q"}}, contracts.NormalizedInput{}, pr, pol, st, lin)
			if p.Route != contracts.RouteSQLQuery {
				t.Errorf("concurrent Route = %q, want SQL_QUERY", p.Route)
			}
		}()
	}
	wg.Wait()
}
