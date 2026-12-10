package policy

import (
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestPolicySetRoleSynchronizesCompiledIndexAndEdgeCases(t *testing.T) {
	var nilPol *Policy
	nilPol.Compile()
	nilPol.SetRole("r", RoleDef{Scope: "all"})

	if !ScopeAll.Valid() || !ScopeAttribute.Valid() || ScopeKind("other").Valid() {
		t.Fatal("ScopeKind.Valid mismatch")
	}

	p := Policy{
		Roles: map[string]RoleDef{
			"manager": {Capabilities: []string{"knowledge.read"}, Scope: "all"},
			"viewer":  {Capabilities: []string{"metrics.read"}, Scope: "attribute"},
		},
	}
	p.Compile()

	pr := contracts.Principal{ID: "u-1", TenantID: "t-1", Kind: contracts.PrincipalUser, Roles: []string{"manager"}}
	if !p.Allows(pr, "knowledge.read") || !p.InScope(pr, []string{"PRJ-X"}) {
		t.Fatal("compiled manager should allow knowledge.read and all scope")
	}

	p.SetRole("manager", RoleDef{Capabilities: nil, Scope: "attribute"})
	if p.Allows(pr, "knowledge.read") {
		t.Fatal("SetRole must revoke capability in compiled capIndex")
	}
	if p.InScope(pr, []string{"PRJ-X"}) {
		t.Fatal("SetRole must revoke all-scope in compiled allRoles")
	}

	if got := p.Holding(pr, ""); len(got.Roles) != 1 {
		t.Fatalf("Holding empty capability should preserve principal roles")
	}

	uncompiled := Policy{
		Roles: map[string]RoleDef{
			"admin": {Capabilities: []string{"metrics.read"}, Scope: "all"},
		},
	}
	admin := contracts.Principal{ID: "u-2", TenantID: "t-1", Kind: contracts.PrincipalUser, Roles: []string{"admin"}}
	if !uncompiled.Allows(admin, "metrics.read") || !uncompiled.InScope(admin, []string{"PRJ-A"}) {
		t.Fatal("uncompiled policy fallback path should work identically")
	}
}
