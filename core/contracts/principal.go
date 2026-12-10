package contracts

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
)

type TenantID string
type WorkspaceID string
type PrincipalKind string

const (
	PrincipalUser    PrincipalKind = "user"
	PrincipalService PrincipalKind = "service"
	PrincipalAgent   PrincipalKind = "agent"
)

func (k PrincipalKind) Valid() bool {
	return k == PrincipalUser || k == PrincipalService || k == PrincipalAgent
}

const (
	DefaultWorkspaceID WorkspaceID = "default"
	ScopeInheritAll                = "*"
)

type ExecutionMode string

const (
	ModeHumanDirect          ExecutionMode = "human_direct"
	ModeAgentOnBehalfOfHuman ExecutionMode = "agent_on_behalf_of_human"
	ModeServiceDirect        ExecutionMode = "service_direct"
	ModeAgentAutonomous      ExecutionMode = "agent_autonomous"
	ModeDelegatedOther       ExecutionMode = "delegated_other"
	ModeInvalid              ExecutionMode = "invalid"
)

func isCleanIdentifier(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && !strings.ContainsFunc(s, unicode.IsControl)
}

func NormalizeScopes(scopes []string) []string {
	if len(scopes) == 0 {
		return nil
	}
	out := make([]string, 0, len(scopes))
	seen := make(map[string]struct{}, len(scopes))
	for _, raw := range scopes {
		sc := strings.TrimSpace(raw)
		if sc == "" || strings.ContainsFunc(sc, unicode.IsControl) {
			continue
		}
		if _, dup := seen[sc]; dup {
			continue
		}
		seen[sc] = struct{}{}
		out = append(out, sc)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

type Actor struct {
	ID           string        `json:"id"`
	Kind         PrincipalKind `json:"kind"`
	DelegationID string        `json:"delegation_id,omitempty"`
	Scopes       []string      `json:"scopes"`
}

func (a *Actor) Validate() error {
	if a == nil {
		return nil
	}
	if !isCleanIdentifier(a.ID) {
		return Errorf(FaultPolicy, "actor ủy quyền có id rỗng, chứa khoảng trắng thừa hoặc ký tự điều khiển")
	}
	if !a.Kind.Valid() {
		return Errorf(FaultPolicy, fmt.Sprintf("actor kind không hợp lệ: %q", a.Kind))
	}
	if a.DelegationID != "" && !isCleanIdentifier(a.DelegationID) {
		return Errorf(FaultPolicy, "actor delegation_id chứa khoảng trắng thừa hoặc ký tự điều khiển")
	}
	if len(a.Scopes) == 0 {
		return Errorf(FaultPolicy, "actor ủy quyền phải khai báo scopes tường minh (không được để rỗng)")
	}
	for _, sc := range a.Scopes {
		if !isCleanIdentifier(sc) {
			return Errorf(FaultPolicy, "actor ủy quyền chứa scope rỗng, khoảng trắng thừa hoặc ký tự điều khiển")
		}
	}
	return nil
}

func (a *Actor) AllowsScope(scope string) bool {
	if a == nil {
		return true
	}
	if !isCleanIdentifier(scope) || len(a.Scopes) == 0 {
		return false
	}
	return slices.Contains(a.Scopes, ScopeInheritAll) || slices.Contains(a.Scopes, scope)
}

func (a *Actor) Clone() *Actor {
	if a == nil {
		return nil
	}
	cp := *a
	cp.Scopes = slices.Clone(a.Scopes)
	return &cp
}

type Principal struct {
	ID          string            `json:"id"`
	TenantID    TenantID          `json:"tenant_id"`
	WorkspaceID WorkspaceID       `json:"workspace_id,omitempty"`
	Kind        PrincipalKind     `json:"kind"`
	ActedBy     *Actor            `json:"acted_by,omitempty"`
	Roles       []string          `json:"roles"`
	Permissions []string          `json:"permissions,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}

func (p Principal) Validate() error {
	if !isCleanIdentifier(p.ID) {
		return Errorf(FaultPolicy, "principal có id rỗng, chứa khoảng trắng thừa hoặc ký tự điều khiển")
	}
	if !isCleanIdentifier(string(p.TenantID)) {
		return Errorf(FaultPolicy, "principal có tenant_id rỗng, chứa khoảng trắng thừa hoặc ký tự điều khiển")
	}
	if p.WorkspaceID != "" && !isCleanIdentifier(string(p.WorkspaceID)) {
		return Errorf(FaultPolicy, "principal có workspace_id chứa khoảng trắng thừa hoặc ký tự điều khiển")
	}
	if !p.Kind.Valid() {
		return Errorf(FaultPolicy, fmt.Sprintf("principal kind không hợp lệ: %q", p.Kind))
	}
	for _, role := range p.Roles {
		if !isCleanIdentifier(role) {
			return Errorf(FaultPolicy, "principal chứa role rỗng, khoảng trắng thừa hoặc ký tự điều khiển")
		}
	}
	for _, perm := range p.Permissions {
		if !isCleanIdentifier(perm) {
			return Errorf(FaultPolicy, "principal chứa permission rỗng, khoảng trắng thừa hoặc ký tự điều khiển")
		}
	}
	if p.ActedBy != nil {
		if err := p.ActedBy.Validate(); err != nil {
			return err
		}
		if p.ActedBy.ID == p.ID {
			return Errorf(FaultPolicy, "actor ủy quyền không được trùng id với principal")
		}
	}
	return nil
}

func (p Principal) HasRole(role string) bool {
	return role != "" && slices.Contains(p.Roles, role)
}

func (p Principal) HasPermission(perm string) bool {
	return perm != "" && slices.Contains(p.Permissions, perm)
}

func (p Principal) ExecutionMode() ExecutionMode {
	if !p.Kind.Valid() {
		return ModeInvalid
	}
	if p.ActedBy == nil {
		switch p.Kind {
		case PrincipalUser:
			return ModeHumanDirect
		case PrincipalService:
			return ModeServiceDirect
		case PrincipalAgent:
			return ModeAgentAutonomous
		default:
			return ModeInvalid
		}
	}
	if !p.ActedBy.Kind.Valid() {
		return ModeInvalid
	}
	if p.Kind == PrincipalUser && p.ActedBy.Kind == PrincipalAgent {
		return ModeAgentOnBehalfOfHuman
	}
	return ModeDelegatedOther
}

func (p Principal) IsHumanDirect() bool {
	return p.ExecutionMode() == ModeHumanDirect
}

func (p Principal) IsDelegated() bool {
	return p.ActedBy != nil
}

func (p Principal) IsAgentActing() bool {
	mode := p.ExecutionMode()
	return mode == ModeAgentOnBehalfOfHuman || mode == ModeAgentAutonomous
}

func (p Principal) EffectiveActorID() string {
	if p.ActedBy != nil && p.ActedBy.ID != "" {
		return p.ActedBy.ID
	}
	return p.ID
}

func (p Principal) DelegationAllows(scope string) bool {
	if p.ActedBy == nil {
		return true
	}
	return p.ActedBy.AllowsScope(scope)
}

func (p Principal) AuditIdentity() string {
	if p.ActedBy != nil {
		return fmt.Sprintf("%s (acted_by: %s:%s)", p.ID, p.ActedBy.Kind, p.ActedBy.ID)
	}
	return p.ID
}

func (p Principal) Clone() Principal {
	p.Roles = slices.Clone(p.Roles)
	p.Permissions = slices.Clone(p.Permissions)
	p.ActedBy = p.ActedBy.Clone()
	p.Attributes = maps.Clone(p.Attributes)
	return p
}
