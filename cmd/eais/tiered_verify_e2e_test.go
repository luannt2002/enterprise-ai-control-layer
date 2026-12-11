package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	evalrag "github.com/luannt2002/enterprise-ai-control-layer/evals/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

func TestTieredParserSidecarWithBatchLayoutFeeds5StepGate(t *testing.T) {
	sidecar := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"markdown": "# Scan Manual\n\nSafety helmet and high-visibility vest are mandatory on site.",
		})
	}))
	t.Cleanup(sidecar.Close)

	t.Setenv("EAIS_LAYOUT_PARSER_URL", sidecar.URL)
	t.Setenv("EAIS_LAYOUT_MAX_BATCH_BYTES", "1024")
	cfg, err := LoadEnterpriseRAGConfig(func(k string) string {
		switch k {
		case "EAIS_LAYOUT_PARSER_URL":
			return sidecar.URL
		case "EAIS_LAYOUT_MAX_BATCH_BYTES":
			return "1024"
		default:
			return ""
		}
	})
	if err != nil {
		t.Fatalf("LoadEnterpriseRAGConfig: %v", err)
	}

	parser := BuildTieredParser(cfg, func(_ string) (string, error) {
		return "", nil
	})
	bp, ok := parser.Sidecar.(*rag.BatchLayoutParser)
	if !ok || bp.MaxBatchBytes != 1024 {
		t.Fatalf("expected BatchLayoutParser with MaxBatchBytes=1024, got %#v", parser.Sidecar)
	}

	md, err := bp.ParseLayout(context.Background(), "scan.pdf", []byte("%PDF-1.4 scanned bytes"))
	if err != nil || !strings.Contains(md, "Safety helmet") {
		t.Fatalf("ParseLayout via sidecar failed: md=%q err=%v", md, err)
	}

	doc := rag.Document{
		ID:     "scan-manual",
		Title:  "Scan Manual",
		Tenant: "acme",
		ACL:    []string{"worker"},
		Body:   md,
	}
	pr := contracts.Principal{ID: "u-1", Kind: contracts.PrincipalUser, TenantID: "acme", Roles: []string{"worker"}}
	probes := []evalrag.SemanticProbe{
		{Category: "factual", Query: "safety helmet mandatory", ExpectedSubstrings: []string{"Safety helmet"}},
		{Category: "hard_case", Query: "quantum teleportation", ExpectOutOfScope: true},
	}
	verdict := evalrag.RunSemanticReleaseGateWithDeps(context.Background(), pr, doc, probes, evalrag.ReleaseGatePolicy{
		MinPassRate:    0.95,
		MinAvgScore:    85,
		RequireZeroRed: true,
	}, evalrag.SemanticGateDeps{})
	if !verdict.ReadyForProd || len(verdict.Reports) != 2 {
		t.Fatalf("expected ReadyForProd=true with 2 reports, got %+v", verdict)
	}
	for i, rep := range verdict.Reports {
		if !validation.VerifyPipelineCertificate(rep) {
			t.Fatalf("report %d failed SHA-256 certificate verification", i)
		}
	}
}
