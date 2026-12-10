package main

import (
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"go.yaml.in/yaml/v3"
)

type worldFile struct {
	ReferenceDate string `yaml:"reference_date"`
	Tenants       []struct {
		ID         string `yaml:"id"`
		Principals []struct {
			ID          string   `yaml:"id"`
			WorkspaceID string   `yaml:"workspace_id"`
			Kind        string   `yaml:"kind"`
			Role        string   `yaml:"role"`
			Permissions []string `yaml:"permissions"`
			EntityScope string   `yaml:"entity_scope"`
			DisplayName string   `yaml:"display_name"`
			Email       string   `yaml:"email"`
			Department  string   `yaml:"department"`
		} `yaml:"principals"`
	} `yaml:"tenants"`
}

func loadWorld(path string) (worldFile, error) {
	var w worldFile
	b, err := os.ReadFile(path)
	if err != nil {
		return w, fmt.Errorf("world: %w", err)
	}
	if err := yaml.Unmarshal(b, &w); err != nil {
		return w, fmt.Errorf("world %s: %w", path, err)
	}
	return w, nil
}

const devTokenPrefix = "dev-"

func devPrincipals(w worldFile) (map[string]contracts.Principal, error) {
	out := map[string]contracts.Principal{}
	for _, tn := range w.Tenants {
		for _, p := range tn.Principals {
			if tn.ID == "" || p.ID == "" || p.Role == "" {
				return nil, fmt.Errorf("world: principal thiếu tenant, id hoặc vai (tenant %q, id %q)", tn.ID, p.ID)
			}
			kind := contracts.PrincipalUser
			if p.Kind != "" {
				kind = contracts.PrincipalKind(p.Kind)
			}
			pr := contracts.Principal{
				ID:          p.ID,
				TenantID:    contracts.TenantID(tn.ID),
				WorkspaceID: contracts.WorkspaceID(p.WorkspaceID),
				Kind:        kind,
				Roles:       []string{p.Role},
				Permissions: p.Permissions,
			}
			if p.EntityScope != "" {
				pr.Attributes = map[string]string{"entity_scope": p.EntityScope}
			}
			if err := pr.Validate(); err != nil {
				return nil, fmt.Errorf("world: principal không hợp lệ (%s/%s): %w", tn.ID, p.ID, err)
			}
			tok := devTokenPrefix + tn.ID + "-" + p.ID
			if _, dup := out[tok]; dup {
				return nil, fmt.Errorf("world: hai principal cho cùng token dev %q", tok)
			}
			out[tok] = pr
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("world: không có principal nào để cấp token dev")
	}
	return out, nil
}

func fullAccess(pol policy.Policy, pr contracts.Principal) bool {
	all := map[string]bool{}
	for _, rd := range pol.Roles {
		for _, c := range rd.Capabilities {
			all[c] = true
		}
	}
	for _, role := range pr.Roles {
		rd, ok := pol.Roles[role]
		if !ok || rd.Scope != "all" {
			continue
		}
		have := map[string]bool{}
		for _, c := range rd.Capabilities {
			have[c] = true
		}
		if len(have) == len(all) {
			return true
		}
	}
	return false
}

func checkListenAddr(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("địa chỉ nghe %q: %w", addr, err)
	}
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("địa chỉ nghe %q không phải loopback: chế độ -dev chỉ được nghe 127.0.0.1 / ::1 / localhost", addr)
}

func loopbackHost(hostHeader string) bool {
	host := hostHeader
	if h, _, err := net.SplitHostPort(hostHeader); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
