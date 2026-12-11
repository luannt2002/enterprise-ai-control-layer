package validation

import (
	"math"
	"testing"
)

func TestVerifyPipelineAllFiveStepsPassAndCertificate(t *testing.T) {
	rep := VerifyPipeline(PipelineVerifyInput{
		RunID:      "run-001",
		DocumentID: "doc-pricing",
		Query:      "package price",
		Parse: &ParseVerifyInput{
			RawBytes: 1024, ParsedRunes: 900, Coverage: 0.94, DurationMs: 5,
		},
		Chunk: &ChunkVerifyInput{
			TotalChunks: 12, DurationMs: 4,
		},
		Embed: &EmbedVerifyInput{
			ExpectedCount: 3,
			ExpectedDim:   3,
			Vectors: [][]float32{
				{1, 0, 0},
				{0, 1, 0},
				{0, 0, 1},
			},
			DurationMs: 18,
		},
		Retrieval: &RetrievalVerifyInput{
			Query:        "package price",
			RetrievedIDs: []string{"doc-pricing#1", "doc-pricing#2"},
			ExpectedIDs:  []string{"doc-pricing#1"},
			Scores:       []float64{0.91, 0.72},
			MinScore:     0.50,
			DurationMs:   12,
		},
		AnswerS9: &AnswerS9VerifyInput{
			Outcome:         "ANSWERED",
			ExpectedOutcome: "ANSWERED",
			AnswerText:      "Package A costs 1,500,000 VND.",
			CitationIDs:     []string{"doc-pricing#1"},
			RetrievedIDs:    []string{"doc-pricing#1", "doc-pricing#2"},
			MaxLatencyMs:    3000,
			ActualLatencyMs: 450,
		},
	})

	if rep.OverallStatus != VerifyPass || rep.OverallScore != 100 {
		t.Fatalf("expected PASS/100, got %s/%d: %+v", rep.OverallStatus, rep.OverallScore, rep.Steps)
	}
	if !VerifyPipelineCertificate(rep) {
		t.Fatalf("expected valid certificate hash")
	}
	tampered := rep
	tampered.OverallScore = 50
	if VerifyPipelineCertificate(tampered) {
		t.Fatalf("tampered report must fail certificate verification")
	}
	if VerifyPipelineCertificate(PipelineVerificationReport{}) {
		t.Fatalf("empty certificate hash must fail verification")
	}
}

func TestVerifyPipelineFailureModesAndEdgeCases(t *testing.T) {
	emptyRep := VerifyPipeline(PipelineVerifyInput{RunID: "empty"})
	if emptyRep.OverallStatus != VerifySkipped {
		t.Fatalf("expected SKIPPED when no steps provided, got %s", emptyRep.OverallStatus)
	}

	warnRep := VerifyPipeline(PipelineVerifyInput{
		Parse: &ParseVerifyInput{ParsedRunes: 100, Coverage: 0.75},
		Chunk: &ChunkVerifyInput{TotalChunks: 5, TinyChunks: 1, GhostHeadings: 1},
	})
	if warnRep.OverallStatus != VerifyWarn {
		t.Fatalf("expected WARN, got %s", warnRep.OverallStatus)
	}

	nan := float32(math.NaN())
	embedFail := VerifyEmbedStep(EmbedVerifyInput{
		ExpectedCount: 4,
		ExpectedDim:   2,
		Vectors: [][]float32{
			{1, 0},
			{1, 0, 0},
			{nan, 1},
			{0, 0},
		},
	})
	if embedFail.Status != VerifyFail {
		t.Fatalf("expected embed FAIL on dim/NaN/zero-norm, got %+v", embedFail)
	}

	collapse := VerifyEmbedStep(EmbedVerifyInput{
		Vectors: [][]float32{
			{1, 0},
			{1, 0},
			{1, 0},
		},
	})
	if collapse.Status != VerifyWarn {
		t.Fatalf("expected WARN on collapsed identical embeddings, got %+v", collapse)
	}

	oodPass := VerifyRetrievalStep(RetrievalVerifyInput{ExpectOutOfScope: true})
	if oodPass.Status != VerifyPass {
		t.Fatalf("expected PASS on OOD with 0 chunks, got %+v", oodPass)
	}
	oodFail := VerifyRetrievalStep(RetrievalVerifyInput{ExpectOutOfScope: true, RetrievedIDs: []string{"leak#1"}})
	if oodFail.Status != VerifyFail {
		t.Fatalf("expected FAIL on OOD leak, got %+v", oodFail)
	}

	retFail := VerifyRetrievalStep(RetrievalVerifyInput{
		RetrievedIDs: []string{"wrong#1", "wrong#2"},
		ExpectedIDs:  []string{"target#1"},
		Scores:       []float64{0.40, 0.39},
		MinScore:     0.50,
	})
	if retFail.Status != VerifyFail {
		t.Fatalf("expected FAIL on low score and target miss, got %+v", retFail)
	}

	s9Fail := VerifyAnswerS9Step(AnswerS9VerifyInput{
		Outcome:           "ANSWERED",
		ExpectedOutcome:   "OUT_OF_SCOPE",
		CitationIDs:       []string{"hallucinated#9"},
		RetrievedIDs:      []string{"real#1"},
		S9Violations:      []string{"ungrounded_number"},
		DLPRedactionCount: 1,
		MaxLatencyMs:      100,
		ActualLatencyMs:   500,
	})
	if s9Fail.Status != VerifyFail || s9Fail.Score != 0 {
		t.Fatalf("expected FAIL/0 on all S9 checks failing, got %+v", s9Fail)
	}

	if finalizeStep(StepParse, nil, 0).Status != VerifyPass {
		t.Fatalf("expected empty finalizeStep to return PASS")
	}
	if cosine32([]float32{0, 0}, []float32{1, 0}) != 0 {
		t.Fatalf("expected 0 cosine for zero vector")
	}
	if !citationsGrounded(nil, nil) {
		t.Fatalf("expected empty citations to be grounded")
	}
}
