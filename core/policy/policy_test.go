package policy

import (
	"slices"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestPolicyValidate(t *testing.T) {
	valid := Policy{Roles: map[string]RoleDef{
		"director":     {Capabilities: []string{CapMetricsRead, "documents.read"}, Scope: string(ScopeAll)},
		"site_manager": {Capabilities: []string{CapMetricsRead}, Scope: string(ScopeAttribute)},
	}}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid policy, got %v", err)
	}
	valid.Compile()
	if !valid.Allows(contracts.Principal{ID: "u-1", TenantID: "t-1", Kind: contracts.PrincipalUser, Roles: []string{"director"}}, CapMetricsRead) {
		t.Fatal("compiled O(1) policy index must allow director")
	}

	invalidCases := map[string]Policy{
		"empty roles":      {},
		"invalid scope":    {Roles: map[string]RoleDef{"a": {Scope: "wildcard"}}},
		"empty role name":  {Roles: map[string]RoleDef{" ": {Scope: string(ScopeAll)}}},
		"blank capability": {Roles: map[string]RoleDef{"a": {Capabilities: []string{" "}, Scope: string(ScopeAll)}}},
	}
	for name, pol := range invalidCases {
		if err := pol.Validate(); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
}

func TestPolicyAllowsDefaultDenyAndDelegation(t *testing.T) {
	pol := Policy{Roles: map[string]RoleDef{
		"director": {Capabilities: []string{CapMetricsRead, "documents.read"}, Scope: string(ScopeAll)},
		"viewer":   {Scope: string(ScopeAll)},
	}}
	pol.Compile()

	director := contracts.Principal{
		ID: "u-dir", TenantID: "t-1", Kind: contracts.PrincipalUser,
		Roles: []string{"director"},
	}
	if pol.Allows(director, "") {
		t.Fatal("empty capability must be denied (fail-closed)")
	}
	if !pol.Allows(director, CapMetricsRead) || !pol.Allows(director, "documents.read") {
		t.Fatal("director must be allowed metrics.read and documents.read")
	}
	if pol.Allows(director, "commands.write") {
		t.Fatal("unlisted capability must be denied")
	}

	delegated := director.Clone()
	delegated.ActedBy = &contracts.Actor{
		ID: "agent-1", Kind: contracts.PrincipalAgent, Scopes: []string{CapMetricsRead},
	}
	if !pol.Allows(delegated, CapMetricsRead) {
		t.Fatal("delegated agent must be allowed explicitly delegated scope")
	}
	if pol.Allows(delegated, "documents.read") {
		t.Fatal("delegated agent must be blocked outside delegated scopes even if subject has role")
	}
}

func TestPolicyHoldingPreventsCrossRoleScopeBorrowing(t *testing.T) {
	pol := Policy{Roles: map[string]RoleDef{
		"site_manager": {Capabilities: []string{CapMetricsRead}, Scope: string(ScopeAttribute)},
		"viewer":       {Scope: string(ScopeAll)},
	}}
	pol.Compile()

	pr := contracts.Principal{
		ID: "u-a", TenantID: "t-1", Kind: contracts.PrincipalUser,
		Roles:      []string{"site_manager", "viewer"},
		Attributes: map[string]string{"entity_scope": "PRJ-A"},
	}

	held := pol.Holding(pr, CapMetricsRead)
	if !slices.Equal(held.Roles, []string{"site_manager"}) {
		t.Fatalf("expected only site_manager to remain, got %v", held.Roles)
	}
	if !pol.InScope(held, []string{"EX-03", "PRJ-A"}) {
		t.Fatal("PRJ-A equipment must be in scope")
	}
	if pol.InScope(held, []string{"EX-09", "PRJ-B"}) {
		t.Fatal("viewer scope:all must NOT leak into metrics.read for PRJ-B")
	}
}

func TestPolicyInScopeMultiAttribute(t *testing.T) {
	pol := Policy{Roles: map[string]RoleDef{
		"manager": {Capabilities: []string{CapMetricsRead}, Scope: string(ScopeAttribute)},
	}}
	pol.Compile()
	pr := contracts.Principal{
		ID: "u-m", TenantID: "t-1", Kind: contracts.PrincipalUser,
		Roles:      []string{"manager"},
		Attributes: map[string]string{"entity_scope": " PRJ-A , PRJ-C "},
	}
	if !pol.InScope(pr, []string{"EX-01", "PRJ-C"}) {
		t.Fatal("comma-separated entity_scope must allow PRJ-C")
	}
	if pol.InScope(pr, []string{"EX-02", "PRJ-B"}) {
		t.Fatal("PRJ-B must be out of scope")
	}
	if pol.InScope(contracts.Principal{Roles: []string{"manager"}}, []string{"PRJ-A"}) {
		t.Fatal("missing entity_scope must be fail-closed")
	}
}
