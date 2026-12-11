package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

type stubWiringRewriter struct{}

func (stubWiringRewriter) Rewrite(_ context.Context, q string, _ int) ([]string, error) {
	return []string{q}, nil
}

func TestLoadEnterpriseRAGConfigValidationAndWiring(t *testing.T) {
	env := map[string]string{
		"EAIS_LAYOUT_PARSER_URL":      "https://parser.internal/v1/convert",
		"EAIS_LAYOUT_PARSER_KEY":      "token-123",
		"EAIS_RETRIEVAL_STRATEGY":     "AUTO",
		"EAIS_FULL_CONTEXT_MAX_RUNES": "16000",
		"EAIS_CRAG_ENABLED":           "true",
		"EAIS_CRAG_CONFIDENT_HIGH":    "0.7",
		"EAIS_EGRESS_SSRF_GUARD":      "true",
	}
	cfg, err := LoadEnterpriseRAGConfig(func(k string) string { return env[k] })
	if err != nil {
		t.Fatalf("valid config failed: %v", err)
	}
	if cfg.RetrievalStrategy != rag.StrategyAuto || cfg.FullContextMaxRune != 16000 || !cfg.CRAGEnabled {
		t.Fatalf("unexpected parsed config: %+v", cfg)
	}

	parser := BuildTieredParser(cfg, nil)
	if parser.Sidecar == nil {
		t.Fatalf("expected sidecar LayoutParser wired when URL is configured")
	}

	ix := rag.NewMemoryIndex("t1", []rag.Document{{ID: "D1", Tenant: "t1", Title: "T", ACL: []string{"user"}, Body: "Hello 100"}})
	gl := rag.NewWorkspaceGlossary("t1", "ws1", "v1", map[string]string{"hi": "hello"})
	wired := WireKnowledgeRetriever(ix, cfg, gl, stubWiringRewriter{})
	if _, ok := wired.(*rag.CorrectiveRetriever); !ok {
		t.Fatalf("expected CorrectiveRetriever wrapping AdaptiveRetriever, got %T", wired)
	}
	if ix.Glossary != gl {
		t.Fatalf("expected WorkspaceGlossary attached to MemoryIndex")
	}
	pr := contracts.Principal{ID: "u1", TenantID: "t1", WorkspaceID: "ws1", Kind: contracts.PrincipalUser, Roles: []string{"user"}}
	if ev, err := wired.Retrieve(context.Background(), pr, "hi", 3); err != nil || len(ev) != 1 {
		t.Fatalf("wired Adaptive+CRAG retrieve failed: ev=%v err=%v", ev, err)
	}

	badCases := []map[string]string{
		{"EAIS_RETRIEVAL_STRATEGY": "MAGIC"},
		{"EAIS_FULL_CONTEXT_MAX_RUNES": "-10"},
		{"EAIS_CRAG_CONFIDENT_HIGH": "1.5"},
	}
	for _, bc := range badCases {
		if _, err := LoadEnterpriseRAGConfig(func(k string) string { return bc[k] }); err == nil {
			t.Fatalf("expected validation error for bad env %v", bc)
		}
	}
}

func TestOpenFailureRecorderFromEnvCreatesJSONLFile(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "flywheel", "failures.jsonl")
	rec, closer, err := OpenFailureRecorderFromEnv(outPath, nil)
	if err != nil || rec == nil || closer == nil {
		t.Fatalf("OpenFailureRecorderFromEnv failed: rec=%v err=%v", rec, err)
	}
	defer closer.Close()

	pr := contracts.Principal{ID: "u1", TenantID: "t1", Kind: contracts.PrincipalUser}
	resp := contracts.AskResponse{Route: contracts.RouteRAG, Outcome: contracts.OutcomeInsufficientEvidence}
	if !rec.RecordFromResponse("tr-1", pr, "v1", "missing topic", resp) {
		t.Fatalf("expected failure record written")
	}
	raw, err := os.ReadFile(outPath)
	if err != nil || !strings.Contains(string(raw), `"trace_id":"tr-1"`) {
		t.Fatalf("expected JSONL file written, got %q err=%v", string(raw), err)
	}
}
