package mcp

import (
	"context"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

func TestMCPAdapterListsBuiltinsAndEnforcesPrincipalValidation(t *testing.T) {
	ad := NewAdapter(nil, nil)
	tools := ad.ListTools()
	if len(tools) != 3 {
		t.Fatalf("expected 3 builtin tools, got %d", len(tools))
	}
	if _, err := ad.CallTool(context.Background(), contracts.Principal{}, "eais_search_knowledge", map[string]any{"query": "hi"}); err == nil {
		t.Fatal("expected fail-closed error for invalid principal")
	}
}

func TestMCPAdapterSearchAndExactTableCalculationRespectACL(t *testing.T) {
	docs := []rag.Document{
		{
			ID:      "PRICE-1",
			Tenant:  "t1",
			Version: 1,
			Status:  rag.StatusApproved,
			ACL:     []string{"sales"},
			Title:   "Price Sheet",
			Body:    "| Item | Region | Price |\n| --- | --- | --- |\n| A | North | 1.500.000 |\n| B | North | 2.500.000 |\n| C | South | 9.000.000 |",
		},
		{
			ID:      "SECRET-1",
			Tenant:  "t1",
			Version: 1,
			Status:  rag.StatusApproved,
			ACL:     []string{"exec"},
			Title:   "Exec Bonus",
			Body:    "| Name | Bonus |\n| --- | --- |\n| CEO | 500.000.000 |",
		},
	}
	ix := rag.NewMemoryIndex("t1", docs)
	ix.Now = func() time.Time { return time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC) }
	ix.MinScore = 0.1

	ad := NewAdapter(ix, nil)
	sales := contracts.Principal{ID: "u1", TenantID: "t1", Kind: contracts.PrincipalUser, Roles: []string{"sales"}}

	res, err := ad.CallTool(context.Background(), sales, "eais_calculate_table", map[string]any{
		"query":           "Price Sheet North",
		"column":          "Price",
		"operation":       "SUM",
		"filter_column":   "Region",
		"filter_contains": "north",
	})
	if err != nil {
		t.Fatalf("calculate_table error: %v", err)
	}
	if res["value"] != "4000000" || res["matched_rows"] != 2 {
		t.Fatalf("unexpected table calc result: %+v", res)
	}

	if _, err := ad.CallTool(context.Background(), sales, "eais_calculate_table", map[string]any{
		"query":  "Exec Bonus",
		"column": "Bonus",
	}); err == nil {
		t.Fatal("sales principal must not calculate over exec-only document")
	}
}
