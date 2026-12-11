package policy

import (
	"sync"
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

func TestPolicyInScopeDeepLineageFailClosedAndConcurrency(t *testing.T) {
	pol := Policy{Roles: map[string]RoleDef{
		"manager": {Capabilities: []string{CapMetricsRead}, Scope: ScopeAttribute},
		"admin":   {Capabilities: []string{CapMetricsRead}, Scope: ScopeAll},
	}}
	pol.Compile()

	noRole := contracts.Principal{
		ID:         "u-norole",
		TenantID:   "t-1",
		Kind:       contracts.PrincipalUser,
		Attributes: map[string]string{"entity_scope": "PRJ-A"},
	}
	if pol.InScope(noRole, []string{"EX-1", "SITE-1", "PRJ-A"}) {
		t.Fatal("principal with empty roles must be fail-closed in InScope")
	}

	mgr := contracts.Principal{
		ID:         "u-mgr",
		TenantID:   "t-1",
		Kind:       contracts.PrincipalUser,
		Roles:      []string{"manager"},
		Attributes: map[string]string{"entity_scope": " , PRJ-A , , PRJ-C "},
	}
	deepHit := []string{"EX-1", "ZONE-1", "SITE-1", "PRJ-C"}
	deepMiss := []string{"EX-2", "ZONE-2", "SITE-2", "PRJ-B"}
	if !pol.InScope(mgr, deepHit) {
		t.Fatal("deep lineage (>2) matching PRJ-C should be allowed")
	}
	if pol.InScope(mgr, deepMiss) {
		t.Fatal("deep lineage (>2) outside scope should be denied")
	}
	if pol.InScope(mgr, nil) {
		t.Fatal("empty lineage must be denied")
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			held := pol.Holding(mgr, CapMetricsRead)
			if !pol.Allows(mgr, CapMetricsRead) || !pol.InScope(held, deepHit) || pol.InScope(held, deepMiss) {
				t.Error("concurrent policy check returned inconsistent result")
			}
		}()
	}
	wg.Wait()
}
