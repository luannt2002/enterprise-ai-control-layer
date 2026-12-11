package mcp

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

type ToolSchema struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type ToolHandler func(ctx context.Context, pr contracts.Principal, args map[string]any) (map[string]any, error)

type ToolSpec struct {
	Schema  ToolSchema
	Handler ToolHandler
}

type Adapter struct {
	retriever pipeline.KnowledgeRetriever
	asker     func(ctx context.Context, pr contracts.Principal, req contracts.AskRequest) (pipeline.Outcome, error)
	mu        sync.RWMutex
	tools     map[string]ToolSpec
}

func NewAdapter(retriever pipeline.KnowledgeRetriever, asker func(context.Context, contracts.Principal, contracts.AskRequest) (pipeline.Outcome, error)) *Adapter {
	a := &Adapter{
		retriever: retriever,
		asker:     asker,
		tools:     make(map[string]ToolSpec),
	}
	a.registerBuiltins()
	return a
}

func (a *Adapter) RegisterTool(spec ToolSpec) error {
	if strings.TrimSpace(spec.Schema.Name) == "" || spec.Handler == nil {
		return fmt.Errorf("mcp: tool name and handler are required")
	}
	a.mu.Lock()
	a.tools[spec.Schema.Name] = spec
	a.mu.Unlock()
	return nil
}

func (a *Adapter) ListTools() []ToolSchema {
	a.mu.RLock()
	names := make([]string, 0, len(a.tools))
	for k := range a.tools {
		names = append(names, k)
	}
	slices.Sort(names)
	out := make([]ToolSchema, 0, len(names))
	for _, n := range names {
		out = append(out, a.tools[n].Schema)
	}
	a.mu.RUnlock()
	return out
}

func (a *Adapter) CallTool(ctx context.Context, pr contracts.Principal, name string, args map[string]any) (map[string]any, error) {
	if err := pr.Validate(); err != nil {
		return nil, err
	}
	a.mu.RLock()
	spec, ok := a.tools[name]
	a.mu.RUnlock()
	if !ok {
		return nil, contracts.Errorf(contracts.FaultInput, fmt.Sprintf("mcp: unknown tool %q", name))
	}
	tctx := contracts.WithTenant(ctx, pr.TenantID)
	if pr.WorkspaceID != "" {
		tctx = contracts.WithWorkspace(tctx, pr.WorkspaceID)
	}
	return spec.Handler(tctx, pr, args)
}

func (a *Adapter) registerBuiltins() {
	_ = a.RegisterTool(ToolSpec{
		Schema: ToolSchema{
			Name:        "eais_search_knowledge",
			Description: "Search tenant-isolated knowledge base under strict RBAC and version control.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"query"},
				"properties": map[string]any{
					"query": map[string]any{"type": "string"},
					"top_k": map[string]any{"type": "integer", "minimum": 1, "maximum": 20},
				},
			},
		},
		Handler: a.handleSearch,
	})
	_ = a.RegisterTool(ToolSpec{
		Schema: ToolSchema{
			Name:        "eais_ask_grounded",
			Description: "Run full S1-S9 grounded question answering with deterministic validation and output DLP.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"question"},
				"properties": map[string]any{
					"question":        map[string]any{"type": "string"},
					"conversation_id": map[string]any{"type": "string"},
				},
			},
		},
		Handler: a.handleAsk,
	})
	_ = a.RegisterTool(ToolSpec{
		Schema: ToolSchema{
			Name:        "eais_calculate_table",
			Description: "Deterministically compute exact-decimal SUM, AVG, COUNT, MIN, MAX, or MEDIAN over Markdown tables.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"column"},
				"properties": map[string]any{
					"query":           map[string]any{"type": "string"},
					"markdown":        map[string]any{"type": "string"},
					"column":          map[string]any{"type": "string"},
					"operation":       map[string]any{"type": "string", "enum": []string{"SUM", "AVG", "COUNT", "MIN", "MAX", "MEDIAN"}},
					"filter_column":   map[string]any{"type": "string"},
					"filter_contains": map[string]any{"type": "string"},
					"top_k":           map[string]any{"type": "integer", "minimum": 1, "maximum": 20},
				},
			},
		},
		Handler: a.handleCalculateTable,
	})
}

func (a *Adapter) handleSearch(ctx context.Context, pr contracts.Principal, args map[string]any) (map[string]any, error) {
	if a.retriever == nil {
		return nil, contracts.Errorf(contracts.FaultCode, "mcp: retriever not configured")
	}
	query := stringArg(args, "query")
	if query == "" {
		return nil, contracts.Errorf(contracts.FaultInput, "mcp: query is required")
	}
	k := clampIntArg(args, "top_k", 5, 1, 20)
	ev, err := a.retriever.Retrieve(ctx, pr, query, k)
	if err != nil {
		return nil, err
	}
	return map[string]any{"count": len(ev), "evidence": ev}, nil
}

func (a *Adapter) handleAsk(ctx context.Context, pr contracts.Principal, args map[string]any) (map[string]any, error) {
	if a.asker == nil {
		return nil, contracts.Errorf(contracts.FaultCode, "mcp: ask pipeline not configured")
	}
	q := stringArg(args, "question")
	if q == "" {
		return nil, contracts.Errorf(contracts.FaultInput, "mcp: question is required")
	}
	convID := stringArg(args, "conversation_id")
	if convID == "" {
		convID = "mcp-" + uuid.NewString()
	}
	msgID := stringArg(args, "message_id")
	if msgID == "" {
		msgID = "mcp-msg-" + uuid.NewString()
	}
	out, err := a.asker(ctx, pr, contracts.AskRequest{
		ConversationID: convID,
		MessageID:      msgID,
		Text:           q,
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"outcome":   out.Response.Outcome,
		"answer":    out.Response.Answer,
		"citations": out.Response.Citations,
		"trace_id":  out.Response.TraceID,
	}, nil
}

func (a *Adapter) handleCalculateTable(ctx context.Context, pr contracts.Principal, args map[string]any) (map[string]any, error) {
	col := stringArg(args, "column")
	if col == "" {
		return nil, contracts.Errorf(contracts.FaultInput, "mcp: column is required")
	}
	op := rag.TableOp(strings.ToUpper(stringArg(args, "operation")))
	if op == "" {
		op = rag.TableOpSum
	}
	md := stringArg(args, "markdown")
	if md == "" {
		if a.retriever == nil {
			return nil, contracts.Errorf(contracts.FaultCode, "mcp: markdown or retriever is required")
		}
		q := stringArg(args, "query")
		if q == "" {
			q = col
		}
		k := clampIntArg(args, "top_k", 5, 1, 20)
		kctx := contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{WholeTables: true, TableSlots: 4})
		ev, err := a.retriever.Retrieve(kctx, pr, q, k)
		if err != nil {
			return nil, err
		}
		var parts []string
		for _, e := range ev {
			parts = append(parts, e.Text)
		}
		md = strings.Join(parts, "\n\n")
	}
	res, err := rag.CalculateMarkdownTable(md, col, op, stringArg(args, "filter_column"), stringArg(args, "filter_contains"))
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"column":       res.Column,
		"operation":    string(op),
		"value":        res.Formatted,
		"matched_rows": res.MatchedRows,
	}, nil
}

func stringArg(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	s, _ := args[key].(string)
	return strings.TrimSpace(s)
}

func clampIntArg(args map[string]any, key string, def, minVal, maxVal int) int {
	if args == nil {
		return def
	}
	var v int
	switch raw := args[key].(type) {
	case int:
		v = raw
	case int64:
		v = int(raw)
	case float64:
		v = int(raw)
	default:
		return def
	}
	return max(minVal, min(maxVal, v))
}
