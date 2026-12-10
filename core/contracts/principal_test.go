package contracts

import (
	"context"
	"testing"
)

func TestPrincipalDualIdentityAndValidation(t *testing.T) {
	human := Principal{
		ID:          "u-01",
		TenantID:    "tenant-alpha",
		WorkspaceID: "ws-ops",
		Kind:        PrincipalUser,
		Roles:       []string{"manager"},
		Permissions: []string{"metrics.read", "approval.sign"},
		Attributes:  map[string]string{"entity_scope": "SCOPE-A"},
	}
	if err := human.Validate(); err != nil {
		t.Fatalf("human principal hợp lệ lại lỗi: %v", err)
	}
	if human.ExecutionMode() != ModeHumanDirect || !human.IsHumanDirect() || human.IsDelegated() || human.IsAgentActing() {
		t.Fatalf("nhận diện sai human direct: mode=%q direct=%v delegated=%v agent=%v",
			human.ExecutionMode(), human.IsHumanDirect(), human.IsDelegated(), human.IsAgentActing())
	}
	if got := human.AuditIdentity(); got != "u-01" {
		t.Fatalf("AuditIdentity = %q; muốn %q", got, "u-01")
	}
	if !human.HasRole("manager") || !human.HasPermission("approval.sign") || human.HasPermission("admin.all") {
		t.Fatal("HasRole / HasPermission trả sai")
	}

	// Kịch bản AI Agent hành động thay mặt con người (Dual Identity)
	delegated := human.Clone()
	delegated.ActedBy = &Actor{
		ID:           "agent-assistant-01",
		Kind:         PrincipalAgent,
		DelegationID: "del-123",
		Scopes:       []string{"metrics.read"},
	}
	if err := delegated.Validate(); err != nil {
		t.Fatalf("delegated principal hợp lệ lại lỗi: %v", err)
	}
	if delegated.ExecutionMode() != ModeAgentOnBehalfOfHuman || delegated.IsHumanDirect() || !delegated.IsDelegated() || !delegated.IsAgentActing() {
		t.Fatalf("nhận diện sai AI agent thay mặt người: mode=%q direct=%v delegated=%v agent=%v",
			delegated.ExecutionMode(), delegated.IsHumanDirect(), delegated.IsDelegated(), delegated.IsAgentActing())
	}
	if got := delegated.EffectiveActorID(); got != "agent-assistant-01" {
		t.Fatalf("EffectiveActorID = %q; muốn %q", got, "agent-assistant-01")
	}
	if got := delegated.AuditIdentity(); got != "u-01 (acted_by: agent:agent-assistant-01)" {
		t.Fatalf("AuditIdentity = %q", got)
	}
	if !delegated.DelegationAllows("metrics.read") || delegated.DelegationAllows("approval.sign") {
		t.Fatal("DelegationAllows không khóa đúng scope thu hẹp của AI agent")
	}

	// Clone phải độc lập bộ nhớ
	delegated.Roles[0] = "mutated"
	delegated.Attributes["entity_scope"] = "SCOPE-B"
	if human.Roles[0] != "manager" || human.Attributes["entity_scope"] != "SCOPE-A" {
		t.Fatal("Clone() không sao chép sâu Roles/Attributes")
	}
}

func TestPrincipalValidateFailures(t *testing.T) {
	cases := []struct {
		name string
		pr   Principal
	}{
		{"missing id", Principal{TenantID: "t1", Kind: PrincipalUser}},
		{"missing tenant", Principal{ID: "u1", Kind: PrincipalUser}},
		{"invalid kind", Principal{ID: "u1", TenantID: "t1", Kind: "bot"}},
		{"self delegation", Principal{ID: "u1", TenantID: "t1", Kind: PrincipalUser, ActedBy: &Actor{ID: "u1", Kind: PrincipalAgent, Scopes: []string{"metrics.read"}}}},
		{"actor missing id", Principal{ID: "u1", TenantID: "t1", Kind: PrincipalUser, ActedBy: &Actor{Kind: PrincipalAgent, Scopes: []string{"metrics.read"}}}},
		{"actor invalid kind", Principal{ID: "u1", TenantID: "t1", Kind: PrincipalUser, ActedBy: &Actor{ID: "a1", Kind: "unknown", Scopes: []string{"metrics.read"}}}},
		{"actor empty scopes fail-closed", Principal{ID: "u1", TenantID: "t1", Kind: PrincipalUser, ActedBy: &Actor{ID: "a1", Kind: PrincipalAgent}}},
		{"actor blank scope fail-closed", Principal{ID: "u1", TenantID: "t1", Kind: PrincipalUser, ActedBy: &Actor{ID: "a1", Kind: PrincipalAgent, Scopes: []string{"  "}}}},
	}
	for _, tc := range cases {
		if err := tc.pr.Validate(); err == nil {
			t.Errorf("%s: kỳ vọng lỗi Validate nhưng trả nil", tc.name)
		}
	}
	invalid := Principal{ID: "u1", TenantID: "t1", Kind: "bot"}
	if got := invalid.ExecutionMode(); got != ModeInvalid {
		t.Fatalf("ExecutionMode của kind không hợp lệ = %q; muốn %q", got, ModeInvalid)
	}
}

func TestWorkspaceContextFailClosed(t *testing.T) {
	ctx := context.Background()
	if _, ok := WorkspaceFrom(ctx); ok {
		t.Fatal("context trống không được trả ok=true")
	}
	if _, ok := WorkspaceFrom(WithWorkspace(ctx, "")); ok {
		t.Fatal("workspace rỗng không được trả ok=true")
	}
	ws, ok := WorkspaceFrom(WithWorkspace(ctx, "ws-finance"))
	if !ok || ws != "ws-finance" {
		t.Fatalf("WorkspaceFrom = %q, %v; muốn ws-finance, true", ws, ok)
	}
}

func TestFaultNilSafeError(t *testing.T) {
	var nilFault *Fault
	if nilFault.Error() != "" || nilFault.Unwrap() != nil {
		t.Fatal("nil *Fault phải an toàn không panic")
	}
	f := &Fault{Label: FaultPolicy, Err: nil}
	if got := f.Error(); got != FaultPolicy {
		t.Fatalf("Fault với Err=nil: Error() = %q; muốn %q", got, FaultPolicy)
	}
}
