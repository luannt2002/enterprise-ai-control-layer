package rag

import (
	"slices"
	"strings"
	"unicode"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

type glossaryEntry struct {
	foldedKey string
	expansion string
}

type WorkspaceGlossary struct {
	tenantID    contracts.TenantID
	workspaceID contracts.WorkspaceID
	epoch       string
	entries     []glossaryEntry
}

func NewWorkspaceGlossary(tenantID contracts.TenantID, workspaceID contracts.WorkspaceID, epoch string, terms map[string]string) *WorkspaceGlossary {
	entries := make([]glossaryEntry, 0, len(terms))
	seen := make(map[string]struct{}, len(terms))
	for k, v := range terms {
		fk := foldGlossaryKey(k)
		ev := strings.TrimSpace(v)
		if fk == "" || ev == "" {
			continue
		}
		if _, dup := seen[fk]; dup {
			continue
		}
		seen[fk] = struct{}{}
		entries = append(entries, glossaryEntry{foldedKey: fk, expansion: ev})
	}
	slices.SortFunc(entries, func(a, b glossaryEntry) int {
		if len(a.foldedKey) != len(b.foldedKey) {
			return len(b.foldedKey) - len(a.foldedKey)
		}
		return strings.Compare(a.foldedKey, b.foldedKey)
	})
	return &WorkspaceGlossary{
		tenantID:    tenantID,
		workspaceID: contracts.WorkspaceID(strings.TrimSpace(string(workspaceID))),
		epoch:       strings.TrimSpace(epoch),
		entries:     entries,
	}
}

func (g *WorkspaceGlossary) Expand(pr contracts.Principal, epoch, query string) (string, bool) {
	if g == nil || len(g.entries) == 0 || strings.TrimSpace(query) == "" {
		return query, false
	}
	if pr.TenantID != g.tenantID {
		return query, false
	}
	if g.workspaceID != "" && contracts.WorkspaceID(strings.TrimSpace(string(pr.WorkspaceID))) != g.workspaceID {
		return query, false
	}
	if g.epoch != "" && strings.TrimSpace(epoch) != "" && strings.TrimSpace(epoch) != g.epoch {
		return query, false
	}

	foldedQuery := " " + foldGlossaryKey(query) + " "
	var matched []string
	for _, e := range g.entries {
		if strings.Contains(foldedQuery, " "+e.foldedKey+" ") {
			matched = append(matched, e.expansion)
		}
	}
	if len(matched) == 0 {
		return query, false
	}
	return query + " (" + strings.Join(matched, "; ") + ")", true
}

func foldGlossaryKey(s string) string {
	s = normalization.Fold(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	inSpace := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			inSpace = false
		} else if !inSpace && b.Len() > 0 {
			b.WriteByte(' ')
			inSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}
