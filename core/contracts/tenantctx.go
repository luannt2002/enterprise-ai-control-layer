package contracts

import (
	"context"
	"strings"
	"time"
)

type tenantKey struct{}
type workspaceKey struct{}
type knowledgeKey struct{}

func WithTenant(ctx context.Context, id TenantID) context.Context {
	return context.WithValue(ctx, tenantKey{}, id)
}

func TenantFrom(ctx context.Context) (TenantID, bool) {
	if ctx == nil {
		return "", false
	}
	id, ok := ctx.Value(tenantKey{}).(TenantID)
	return id, ok && strings.TrimSpace(string(id)) != ""
}

func WithWorkspace(ctx context.Context, id WorkspaceID) context.Context {
	return context.WithValue(ctx, workspaceKey{}, id)
}

func WorkspaceFrom(ctx context.Context) (WorkspaceID, bool) {
	if ctx == nil {
		return "", false
	}
	id, ok := ctx.Value(workspaceKey{}).(WorkspaceID)
	return id, ok && strings.TrimSpace(string(id)) != ""
}

type KnowledgeQuery struct {
	AsOf           time.Time
	InScope        func(pr Principal, keys []string) bool
	Topic          string
	Report         *RetrievalReport
	WholeTables    bool
	TableSlots     int
	AdjacentChunks int
	Answer         bool
	EpochSignature string
	ForceFresh     bool
}

type RetrievalReport struct {
	Path        string
	Docs        int
	Chunks      int
	NotServable int
	Beyond      int
	Silence     string
	Restored    string
	Tables      string
	Added       string
	Floored     string
	Query       string
}

func WithKnowledgeQuery(ctx context.Context, q KnowledgeQuery) context.Context {
	return context.WithValue(ctx, knowledgeKey{}, q)
}

func KnowledgeQueryFrom(ctx context.Context) (KnowledgeQuery, bool) {
	if ctx == nil {
		return KnowledgeQuery{}, false
	}
	q, ok := ctx.Value(knowledgeKey{}).(KnowledgeQuery)
	return q, ok
}
