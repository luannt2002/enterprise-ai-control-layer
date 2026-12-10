package contracts

import (
	"context"
	"math"
	"slices"
	"testing"
)

func TestPrincipalValidateRejectsControlCharsAndPadding(t *testing.T) {
	base := Principal{
		ID:          "u-1",
		TenantID:    "construction",
		WorkspaceID: "ws-1",
		Kind:        PrincipalUser,
		Roles:       []string{"site_engineer"},
		Permissions: []string{"metrics.read"},
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("valid principal rejected: %v", err)
	}

	cases := []struct {
		name string
		mut  func(*Principal)
	}{
		{"padded_id", func(p *Principal) { p.ID = " u-1 " }},
		{"newline_id", func(p *Principal) { p.ID = "u-1\nadmin" }},
		{"padded_tenant", func(p *Principal) { p.TenantID = " construction" }},
		{"control_workspace", func(p *Principal) { p.WorkspaceID = "ws\t1" }},
		{"blank_role", func(p *Principal) { p.Roles = []string{" "} }},
		{"padded_permission", func(p *Principal) { p.Permissions = []string{"metrics.read "} }},
		{"actor_padded_scope", func(p *Principal) {
			p.ActedBy = &Actor{ID: "agent-1", Kind: PrincipalAgent, Scopes: []string{" metrics.read "}}
		}},
		{"actor_control_delegation_id", func(p *Principal) {
			p.ActedBy = &Actor{ID: "agent-1", Kind: PrincipalAgent, DelegationID: "del\n1", Scopes: []string{"metrics.read"}}
		}},
	}
	for _, tc := range cases {
		p := base.Clone()
		tc.mut(&p)
		if err := p.Validate(); err == nil {
			t.Errorf("%s: expected validation error, got nil", tc.name)
		}
	}
}

func TestNormalizeScopesAndActorCloneIsolation(t *testing.T) {
	got := NormalizeScopes([]string{" metrics.read ", "", "docs.read", "metrics.read", "bad\nscope"})
	want := []string{"metrics.read", "docs.read"}
	if !slices.Equal(got, want) {
		t.Fatalf("NormalizeScopes = %v, want %v", got, want)
	}
	if NormalizeScopes(nil) != nil || NormalizeScopes([]string{" ", "\t"}) != nil {
		t.Fatalf("NormalizeScopes should return nil for empty/blank input")
	}

	orig := Principal{
		ID:          "u-1",
		TenantID:    "t-1",
		Kind:        PrincipalUser,
		Roles:       []string{"director"},
		Permissions: []string{"metrics.read"},
		Attributes:  map[string]string{"entity_scope": "PRJ-A"},
		ActedBy: &Actor{
			ID:     "agent-1",
			Kind:   PrincipalAgent,
			Scopes: []string{"metrics.read"},
		},
	}
	cloned := orig.Clone()
	cloned.Roles[0] = "tampered"
	cloned.Permissions[0] = "tampered"
	cloned.Attributes["entity_scope"] = "PRJ-B"
	cloned.ActedBy.Scopes[0] = "*"

	if orig.Roles[0] != "director" || orig.Permissions[0] != "metrics.read" ||
		orig.Attributes["entity_scope"] != "PRJ-A" || orig.ActedBy.Scopes[0] != "metrics.read" {
		t.Fatalf("Clone mutated original principal: %+v", orig)
	}
}

func TestExecutionModeAllBranchesAndDelegationEdgeCases(t *testing.T) {
	var nilActor *Actor
	if err := nilActor.Validate(); err != nil {
		t.Fatalf("nil actor Validate = %v", err)
	}
	if !nilActor.AllowsScope("metrics.read") {
		t.Fatalf("nil actor should allow scope")
	}
	if nilActor.Clone() != nil {
		t.Fatalf("nil actor Clone should be nil")
	}

	actor := &Actor{ID: "a-1", Kind: PrincipalAgent, Scopes: []string{"metrics.read"}}
	if actor.AllowsScope("") || actor.AllowsScope(" metrics.read ") {
		t.Fatalf("actor should reject empty/padded scope")
	}
	emptyScopeActor := &Actor{ID: "a-2", Kind: PrincipalAgent}
	if emptyScopeActor.AllowsScope("metrics.read") {
		t.Fatalf("actor with empty scopes must fail closed")
	}

	modes := []struct {
		p    Principal
		want ExecutionMode
	}{
		{Principal{Kind: PrincipalUser}, ModeHumanDirect},
		{Principal{Kind: PrincipalService}, ModeServiceDirect},
		{Principal{Kind: PrincipalAgent}, ModeAgentAutonomous},
		{Principal{Kind: PrincipalUser, ActedBy: &Actor{Kind: PrincipalAgent}}, ModeAgentOnBehalfOfHuman},
		{Principal{Kind: PrincipalService, ActedBy: &Actor{Kind: PrincipalUser}}, ModeDelegatedOther},
		{Principal{Kind: PrincipalKind("unknown")}, ModeInvalid},
		{Principal{Kind: PrincipalUser, ActedBy: &Actor{Kind: PrincipalKind("bad")}}, ModeInvalid},
	}
	for _, tc := range modes {
		if got := tc.p.ExecutionMode(); got != tc.want {
			t.Errorf("ExecutionMode(%+v) = %q, want %q", tc.p, got, tc.want)
		}
	}

	direct := Principal{ID: "u-1", Kind: PrincipalUser}
	if direct.EffectiveActorID() != "u-1" || !direct.DelegationAllows("anything") {
		t.Fatalf("direct principal effective actor or delegation mismatch")
	}
}

func TestSpanAndRoutePlanRejectNaNAndInfConfidence(t *testing.T) {
	validSpan := Span{
		Kind:       ValueNumber,
		Start:      0,
		End:        2,
		Value:      Value{Kind: ValueNumber, Number: "10"},
		Confidence: 0.9,
	}
	if err := validSpan.Validate(); err != nil {
		t.Fatalf("valid span rejected: %v", err)
	}
	for _, badConf := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -0.1, 1.1} {
		sp := validSpan
		sp.Confidence = badConf
		if err := sp.Validate(); err == nil {
			t.Errorf("Span.Validate accepted invalid confidence %v", badConf)
		}
		rp := RoutePlan{Route: RouteSQLQuery, Intent: Intent{Confidence: badConf}}
		if err := rp.Validate(); err == nil {
			t.Errorf("RoutePlan.Validate accepted invalid confidence %v", badConf)
		}
	}
}

func TestContextFailClosedOnNilAndBlankValues(t *testing.T) {
	if _, ok := TenantFrom(nil); ok {
		t.Error("TenantFrom(nil) should be false")
	}
	if _, ok := WorkspaceFrom(nil); ok {
		t.Error("WorkspaceFrom(nil) should be false")
	}
	if _, ok := KnowledgeQueryFrom(nil); ok {
		t.Error("KnowledgeQueryFrom(nil) should be false")
	}
	ctx := WithTenant(context.Background(), "   ")
	if _, ok := TenantFrom(ctx); ok {
		t.Error("TenantFrom(blank) should be false")
	}
	ctx = WithWorkspace(context.Background(), "\t ")
	if _, ok := WorkspaceFrom(ctx); ok {
		t.Error("WorkspaceFrom(blank) should be false")
	}
}

func TestEnumsEvidenceEntityAndHelpersCoverage(t *testing.T) {
	for _, s := range []Severity{SeverityS1, SeverityS2, SeverityS3, SeverityS4} {
		if !s.Valid() {
			t.Errorf("Severity %q should be valid", s)
		}
	}
	if Severity("S9").Valid() {
		t.Error("Severity S9 should be invalid")
	}

	for _, a := range []Action{ActionAccept, ActionFallback, ActionClarify, ActionEscalate} {
		if !a.Valid() {
			t.Errorf("Action %q should be valid", a)
		}
	}
	if Action("nope").Valid() {
		t.Error("Action nope should be invalid")
	}

	for _, k := range []EvidenceKind{EvidenceFact, EvidencePassage, EvidenceEvent, EvidenceCalculation, EvidencePolicy, EvidenceHistory, EvidenceQuestion} {
		if !k.Valid() {
			t.Errorf("EvidenceKind %q should be valid", k)
		}
	}
	if EvidenceKind("bogus").Valid() {
		t.Error("EvidenceKind bogus should be invalid")
	}

	for _, vk := range []ValueKind{ValueNumber, ValueQuantity, ValueMoney, ValueDate, ValuePeriod, ValueTime, ValueCode, ValueTerm} {
		if !vk.Valid() {
			t.Errorf("ValueKind %q should be valid", vk)
		}
	}
	if ValueKind("bogus").Valid() {
		t.Error("ValueKind bogus should be invalid")
	}

	var nilNotice *KnowledgeNotice
	if nilNotice.Error() != "" {
		t.Errorf("nil KnowledgeNotice.Error() = %q, want empty", nilNotice.Error())
	}
	notice := &KnowledgeNotice{Kind: NoticeVersionConflict, DocumentID: "DOC-1"}
	if notice.Error() == "" {
		t.Error("non-nil KnowledgeNotice.Error() should not be empty")
	}

	pkg := ContextPackage{Evidence: []Evidence{{ID: "ev-1"}, {ID: "ev-2"}}}
	idx := pkg.Index()
	if len(idx) != 2 || idx["ev-1"].ID != "ev-1" {
		t.Fatalf("ContextPackage.Index mismatch: %+v", idx)
	}
	if ev, ok := pkg.ByID("ev-2"); !ok || ev.ID != "ev-2" {
		t.Fatalf("ContextPackage.ByID(ev-2) failed")
	}
	if _, ok := pkg.ByID("missing"); ok {
		t.Fatalf("ContextPackage.ByID(missing) should be false")
	}

	res := Resolution{Entities: []EntityRef{{ID: "e1", Type: "machine"}}}
	if ref, ok := res.OfType("project", "machine"); !ok || ref.ID != "e1" {
		t.Fatalf("Resolution.OfType failed: %+v %v", ref, ok)
	}
	if _, ok := res.OfType("project"); ok {
		t.Fatalf("Resolution.OfType should return false when absent")
	}

	ni := NormalizedInput{Spans: []Span{{Kind: ValueDate}, {Kind: ValueQuantity}}}
	if got := ni.SpansOf(ValueQuantity); len(got) != 1 || got[0].Kind != ValueQuantity {
		t.Fatalf("NormalizedInput.SpansOf mismatch: %+v", got)
	}

	if !IsThirdParty(Errorf(ThirdParty("llm", KindTimeout), "timeout")) {
		t.Error("IsThirdParty should be true for third_party fault")
	}
	if IsThirdParty(Errorf(FaultInput, "bad")) {
		t.Error("IsThirdParty should be false for input fault")
	}
	if FaultOf(Errorf("", "fallback")) != FaultCode {
		t.Error("Errorf with empty label should default to FaultCode")
	}
	var nilFault *Fault
	if nilFault.Unwrap() != nil {
		t.Error("nil Fault.Unwrap should be nil")
	}

	if got := Brief([]string{"a", "b"}, -1, "mục"); got != " và 2 mục khác" {
		t.Errorf("Brief negative max = %q", got)
	}
}
