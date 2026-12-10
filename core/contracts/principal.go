package contracts

import (
	"fmt"
	"slices"
	"strings"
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
	if strings.TrimSpace(a.ID) == "" {
		return Errorf(FaultPolicy, "actor ủy quyền thiếu id")
	}
	if !a.Kind.Valid() {
		return Errorf(FaultPolicy, fmt.Sprintf("actor kind không hợp lệ: %q", a.Kind))
	}
	if len(a.Scopes) == 0 {
		return Errorf(FaultPolicy, "actor ủy quyền phải khai báo scopes tường minh (không được để rỗng)")
	}
	for _, sc := range a.Scopes {
		if strings.TrimSpace(sc) == "" {
			return Errorf(FaultPolicy, "actor ủy quyền chứa scope rỗng")
		}
	}
	return nil
}

func (a *Actor) AllowsScope(scope string) bool {
	if a == nil {
		return true
	}
	if scope == "" || len(a.Scopes) == 0 {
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
	if strings.TrimSpace(p.ID) == "" {
		return Errorf(FaultPolicy, "principal thiếu id")
	}
	if strings.TrimSpace(string(p.TenantID)) == "" {
		return Errorf(FaultPolicy, "principal thiếu tenant_id")
	}
	if !p.Kind.Valid() {
		return Errorf(FaultPolicy, fmt.Sprintf("principal kind không hợp lệ: %q", p.Kind))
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
	return slices.Contains(p.Roles, role)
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
	if p.Attributes != nil {
		m := make(map[string]string, len(p.Attributes))
		for k, v := range p.Attributes {
			m[k] = v
		}
		p.Attributes = m
	}
	return p
}
