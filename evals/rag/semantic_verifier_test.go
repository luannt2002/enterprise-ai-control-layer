package ragcases

import (
	"context"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	irag "github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

type stubGateEmbedder struct{}

func (stubGateEmbedder) Name() string { return "stub-gate-embed" }
func (stubGateEmbedder) Embed(_ context.Context, texts []string, _ bool) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i := range texts {
		out[i] = []float32{1, 0}
	}
	return out, nil
}

type stubGateReranker struct{}

func (stubGateReranker) Rerank(_ context.Context, _ string, docs []string) ([]float64, error) {
	out := make([]float64, len(docs))
	for i := range docs {
		out[i] = 0.92
	}
	return out, nil
}

func TestRunSemanticReleaseGateWithLive5StepDeps(t *testing.T) {
	doc := irag.Document{
		ID:     "SOP-101",
		Tenant: "acme",
		Title:  "SOP-101 Incident Response",
		Body:   "# SOP-101 Incident Response\n\nEscalate P1 incidents to the on-call engineer immediately and log the ticket.",
		ACL:    []string{"engineer"},
	}
	pr := contracts.Principal{
		ID:       "u-1",
		Kind:     contracts.PrincipalUser,
		TenantID: "acme",
		Roles:    []string{"engineer"},
	}
	probes := []SemanticProbe{
		{
			Category:           "factual",
			Query:              "How should P1 incidents be handled?",
			ExpectedSubstrings: []string{"Escalate P1 incidents"},
		},
	}
	deps := SemanticGateDeps{
		Embedder:   stubGateEmbedder{},
		Reranker:   stubGateReranker{},
		Calibrator: irag.RelativePeakCalibrator{MinRawPeak: 0.05},
		AnswerRunner: func(_ context.Context, ix *irag.MemoryIndex, p contracts.Principal, q string) (AnswerVerificationResult, error) {
			ev, err := ix.Retrieve(context.Background(), p, q, 3)
			if err != nil || len(ev) == 0 {
				return AnswerVerificationResult{Outcome: "INSUFFICIENT_EVIDENCE"}, err
			}
			return AnswerVerificationResult{
				Outcome:     "ANSWERED",
				AnswerText:  "Escalate P1 incidents to the on-call engineer immediately.",
				CitationIDs: []string{ev[0].ID},
				LatencyMs:   42,
			}, nil
		},
	}
	verdict := RunSemanticReleaseGateWithDeps(context.Background(), pr, doc, probes, ReleaseGatePolicy{
		MinPassRate:    0.95,
		MinAvgScore:    85,
		RequireZeroRed: true,
	}, deps)
	if !verdict.ReadyForProd || verdict.FailedProbes != 0 || len(verdict.Reports) != 1 {
		t.Fatalf("expected ReadyForProd=true, got %+v", verdict)
	}
	if len(verdict.Reports[0].Steps) != 5 || verdict.Reports[0].Steps[2].Status != validation.VerifyPass {
		t.Fatalf("expected 5 active steps with STEP_3_EMBED PASS, got %+v", verdict.Reports[0].Steps)
	}
	if !validation.VerifyPipelineCertificate(verdict.Reports[0]) {
		t.Fatalf("expected valid SHA-256 certificate hash")
	}
	if len(verdict.QueryEntries) != 1 || verdict.QueryEntries[0].Path != "live_5step" {
		t.Fatalf("expected live_5step query entry, got %+v", verdict.QueryEntries)
	}
}
