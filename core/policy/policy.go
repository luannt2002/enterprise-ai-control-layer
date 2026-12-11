package policy

import (
	"fmt"
	"slices"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type ScopeKind string

const (
	CapMetricsRead           = "metrics.read"
	ScopeAll       ScopeKind = "all"
	ScopeAttribute ScopeKind = "attribute"
)

func (s ScopeKind) Valid() bool {
	return s == ScopeAll || s == ScopeAttribute
}

type RoleDef struct {
	Capabilities []string  `yaml:"capabilities"`
	Scope        ScopeKind `yaml:"scope"`
}

type Policy struct {
	Roles    map[string]RoleDef             `yaml:"roles"`
	capIndex map[string]map[string]struct{} `yaml:"-"`
	allRoles map[string]struct{}            `yaml:"-"`
}

func (p *Policy) Compile() {
	if p == nil {
		return
	}
	p.capIndex = make(map[string]map[string]struct{}, len(p.Roles))
	p.allRoles = make(map[string]struct{}, len(p.Roles))
	for name, rd := range p.Roles {
		if rd.Scope == ScopeAll {
			p.allRoles[name] = struct{}{}
		}
		caps := make(map[string]struct{}, len(rd.Capabilities))
		for _, c := range rd.Capabilities {
			caps[c] = struct{}{}
		}
		p.capIndex[name] = caps
	}
}

func (p *Policy) SetRole(name string, def RoleDef) {
	if p == nil {
		return
	}
	if p.Roles == nil {
		p.Roles = make(map[string]RoleDef)
	}
	p.Roles[name] = def
	if p.capIndex != nil {
		caps := make(map[string]struct{}, len(def.Capabilities))
		for _, c := range def.Capabilities {
			caps[c] = struct{}{}
		}
		p.capIndex[name] = caps
	}
	if p.allRoles != nil {
		if def.Scope == ScopeAll {
			p.allRoles[name] = struct{}{}
		} else {
			delete(p.allRoles, name)
		}
	}
}

func (p Policy) Validate() error {
	var errs []string
	if len(p.Roles) == 0 {
		errs = append(errs, "policy không có vai nào")
	}
	for name, r := range p.Roles {
		if strings.TrimSpace(name) == "" {
			errs = append(errs, "policy có tên vai rỗng")
		}
		if !r.Scope.Valid() {
			errs = append(errs, fmt.Sprintf("vai %s: scope phải là %s hoặc %s, đang là %q", name, ScopeAll, ScopeAttribute, r.Scope))
		}
		for _, cap := range r.Capabilities {
			if strings.TrimSpace(cap) == "" {
				errs = append(errs, fmt.Sprintf("vai %s: chứa capability rỗng", name))
			}
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("policy không hợp lệ:\n  - %s", strings.Join(errs, "\n  - "))
	}
	return nil
}

func (p Policy) roleHasCapability(role, capability string) bool {
	if p.capIndex != nil {
		_, ok := p.capIndex[role][capability]
		return ok
	}
	return slices.Contains(p.Roles[role].Capabilities, capability)
}

func (p Policy) roleHasAllScope(role string) bool {
	if p.allRoles != nil {
		_, ok := p.allRoles[role]
		return ok
	}
	return p.Roles[role].Scope == ScopeAll
}

func (p Policy) Allows(pr contracts.Principal, capability string) bool {
	if capability == "" || !pr.DelegationAllows(capability) {
		return false
	}
	for _, role := range pr.Roles {
		if p.roleHasCapability(role, capability) {
			return true
		}
	}
	return false
}

func (p Policy) Holding(pr contracts.Principal, capability string) contracts.Principal {
	if capability == "" {
		return pr
	}
	out := pr
	out.Roles = nil
	if !pr.DelegationAllows(capability) {
		return out
	}
	for _, role := range pr.Roles {
		if p.roleHasCapability(role, capability) {
			out.Roles = append(out.Roles, role)
		}
	}
	return out
}

func (p Policy) InScope(pr contracts.Principal, lineage []string) bool {
	if len(pr.Roles) == 0 {
		return false
	}
	for _, role := range pr.Roles {
		if p.roleHasAllScope(role) {
			return true
		}
	}
	rest := pr.Attributes["entity_scope"]
	if rest == "" || len(lineage) == 0 {
		return false
	}
	var lineageSet map[string]struct{}
	if len(lineage) > 2 {
		lineageSet = make(map[string]struct{}, len(lineage))
		for _, k := range lineage {
			lineageSet[k] = struct{}{}
		}
	}
	for rest != "" {
		var raw string
		raw, rest, _ = strings.Cut(rest, ",")
		scopeKey := strings.TrimSpace(raw)
		if scopeKey == "" {
			continue
		}
		if lineageSet != nil {
			if _, ok := lineageSet[scopeKey]; ok {
				return true
			}
			continue
		}
		if slices.Contains(lineage, scopeKey) {
			return true
		}
	}
	return false
}
