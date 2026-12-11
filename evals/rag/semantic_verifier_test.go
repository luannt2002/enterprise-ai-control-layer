package ragcases

import (
	"context"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	irag "github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

func TestRunSemanticReleaseGatePassAndFailBlocking(t *testing.T) {
	doc := irag.Document{
		ID:      "policy-handbook",
		Title:   "Operational Policy Handbook",
		Summary: "Service pricing and SLA refund policy",
		Tenant:  "t1",
		ACL:     []string{"*"},
		Body: strings.Join([]string{
			"# Pricing Catalog",
			"| Service | Price | Warranty |",
			"| --- | --- | --- |",
			"| Package Alpha | 1500000 VND | 12 months |",
			"| Package Beta | 2800000 VND | 24 months |",
			"",
			"# Refund SLA",
			"Customers receive a full refund within 7 business days if service activation fails due to system outage.",
		}, "\n"),
	}
	pr := contracts.Principal{
		ID:       "qa-bot",
		TenantID: "t1",
		Kind:     contracts.PrincipalUser,
		Roles:    []string{"*"},
	}

	passProbes := []SemanticProbe{
		{Category: "factual", Query: "Package Alpha price", ExpectedSubstrings: []string{"1500000"}},
		{Category: "detail", Query: "refund within business days", ExpectedSubstrings: []string{"7 business days"}},
		{Category: "hard_case", Query: "quantum rocket propulsion chemistry", ExpectOutOfScope: true},
	}
	verdict := RunSemanticReleaseGate(context.Background(), pr, doc, passProbes, ReleaseGatePolicy{
		MinPassRate:    0.95,
		MinAvgScore:    90,
		RequireZeroRed: true,
	})
	if !verdict.ReadyForProd || verdict.FailedProbes != 0 || verdict.PassRate != 1.0 {
		t.Fatalf("expected ReadyForProd=true, got %+v", verdict)
	}
	for _, rep := range verdict.Reports {
		if !validation.VerifyPipelineCertificate(rep) {
			t.Fatalf("invalid certificate hash in semantic release gate report")
		}
	}

	failProbes := []SemanticProbe{
		{Category: "factual", Query: "Package Alpha price", ExpectedSubstrings: []string{"999999999"}},
	}
	blocked := RunSemanticReleaseGate(context.Background(), pr, doc, failProbes, ReleaseGatePolicy{
		MinPassRate: 1.0,
		MinAvgScore: 95,
	})
	if blocked.ReadyForProd || len(blocked.BlockReasons) == 0 {
		t.Fatalf("expected release gate to block prod on semantic miss, got %+v", blocked)
	}
}
