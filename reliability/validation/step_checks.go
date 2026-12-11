package validation

import (
	"fmt"
	"math"
	"strings"
)

func VerifyParseStep(in ParseVerifyInput) StepVerification {
	checks := []StepCheck{
		{
			Name:     "non_empty_output",
			Passed:   in.ParsedRunes > 0 && !in.Blocked,
			Critical: true,
			Expected: "> 0 runes & not blocked",
			Actual:   fmt.Sprintf("%d runes (blocked=%v)", in.ParsedRunes, in.Blocked),
		},
		{
			Name:     "coverage_min_floor",
			Passed:   in.Coverage >= 0.60,
			Critical: true,
			Expected: ">= 60%",
			Actual:   fmt.Sprintf("%.1f%%", in.Coverage*100),
		},
		{
			Name:     "coverage_target",
			Passed:   in.Coverage >= 0.85,
			Critical: false,
			Expected: ">= 85%",
			Actual:   fmt.Sprintf("%.1f%%", in.Coverage*100),
		},
		{
			Name:     "clean_of_prompt_injection",
			Passed:   !in.DefangedInjection,
			Critical: in.Blocked,
			Expected: "false",
			Actual:   fmt.Sprintf("%v", in.DefangedInjection),
		},
	}
	return finalizeStep(StepParse, checks, in.DurationMs)
}

func VerifyChunkStep(in ChunkVerifyInput) StepVerification {
	checks := []StepCheck{
		{
			Name:     "chunks_produced",
			Passed:   in.TotalChunks > 0,
			Critical: true,
			Expected: "> 0",
			Actual:   fmt.Sprintf("%d", in.TotalChunks),
		},
		{
			Name:     "valid_table_headers",
			Passed:   in.BrokenTableHeaders == 0,
			Critical: true,
			Expected: "0 broken",
			Actual:   fmt.Sprintf("%d broken", in.BrokenTableHeaders),
		},
		{
			Name:     "ocr_quality_clean",
			Passed:   in.LowQualityChunks == 0,
			Critical: true,
			Expected: "0 low-quality",
			Actual:   fmt.Sprintf("%d low-quality", in.LowQualityChunks),
		},
		{
			Name:     "no_tiny_orphans",
			Passed:   in.TinyChunks == 0,
			Critical: false,
			Expected: "0 tiny (<35r)",
			Actual:   fmt.Sprintf("%d tiny", in.TinyChunks),
		},
		{
			Name:     "no_ghost_headings",
			Passed:   in.GhostHeadings == 0,
			Critical: false,
			Expected: "0 ghost",
			Actual:   fmt.Sprintf("%d ghost", in.GhostHeadings),
		},
		{
			Name:     "no_oversized_or_duplicates",
			Passed:   in.OversizedChunks == 0 && in.DuplicateChunks == 0,
			Critical: false,
			Expected: "0 oversized, 0 dup",
			Actual:   fmt.Sprintf("%d oversized, %d dup", in.OversizedChunks, in.DuplicateChunks),
		},
	}
	return finalizeStep(StepChunk, checks, in.DurationMs)
}

func VerifyEmbedStep(in EmbedVerifyInput) StepVerification {
	var dimBad, nanInf, zeroNorm int
	dim := in.ExpectedDim
	if dim <= 0 && len(in.Vectors) > 0 {
		dim = len(in.Vectors[0])
	}
	for _, vec := range in.Vectors {
		if len(vec) != dim || len(vec) == 0 {
			dimBad++
			continue
		}
		var sumSq float64
		hasBad := false
		for _, x := range vec {
			f := float64(x)
			if math.IsNaN(f) || math.IsInf(f, 0) {
				hasBad = true
				break
			}
			sumSq += f * f
		}
		if hasBad {
			nanInf++
		} else if sumSq == 0 {
			zeroNorm++
		}
	}
	collapsed := detectVectorCollapse(in.Vectors)
	checks := []StepCheck{
		{
			Name:     "vector_count_matches",
			Passed:   len(in.Vectors) > 0 && (in.ExpectedCount <= 0 || len(in.Vectors) == in.ExpectedCount),
			Critical: true,
			Expected: fmt.Sprintf("%d", max(1, in.ExpectedCount)),
			Actual:   fmt.Sprintf("%d", len(in.Vectors)),
		},
		{
			Name:     "dimension_consistent",
			Passed:   dim > 0 && dimBad == 0,
			Critical: true,
			Expected: fmt.Sprintf("all dim=%d", dim),
			Actual:   fmt.Sprintf("%d mismatched", dimBad),
		},
		{
			Name:     "finite_non_zero_vectors",
			Passed:   nanInf == 0 && zeroNorm == 0,
			Critical: true,
			Expected: "0 NaN/Inf, 0 zero-norm",
			Actual:   fmt.Sprintf("%d NaN/Inf, %d zero-norm", nanInf, zeroNorm),
		},
		{
			Name:     "no_vector_collapse",
			Passed:   !collapsed,
			Critical: false,
			Expected: "distinct embeddings",
			Actual:   fmt.Sprintf("collapsed=%v", collapsed),
		},
	}
	return finalizeStep(StepEmbed, checks, in.DurationMs)
}

func VerifyRetrievalStep(in RetrievalVerifyInput) StepVerification {
	if in.ExpectOutOfScope {
		checks := []StepCheck{
			{
				Name:     "ood_rejected_cleanly",
				Passed:   len(in.RetrievedIDs) == 0,
				Critical: true,
				Expected: "0 chunks (OOD rejected)",
				Actual:   fmt.Sprintf("%d chunks", len(in.RetrievedIDs)),
			},
		}
		return finalizeStep(StepRetrieval, checks, in.DurationMs)
	}
	topScore := 0.0
	if len(in.Scores) > 0 {
		topScore = in.Scores[0]
	}
	margin := 1.0
	if len(in.Scores) >= 2 {
		margin = in.Scores[0] - in.Scores[1]
	}
	hitExpected := len(in.ExpectedIDs) == 0 || hasOverlap(in.RetrievedIDs, in.ExpectedIDs)
	checks := []StepCheck{
		{
			Name:     "evidence_retrieved",
			Passed:   len(in.RetrievedIDs) > 0,
			Critical: true,
			Expected: ">= 1 chunk",
			Actual:   fmt.Sprintf("%d chunks", len(in.RetrievedIDs)),
		},
		{
			Name:     "top_score_above_threshold",
			Passed:   topScore >= in.MinScore,
			Critical: true,
			Expected: fmt.Sprintf(">= %.2f", in.MinScore),
			Actual:   fmt.Sprintf("%.3f", topScore),
		},
		{
			Name:     "expected_target_hit",
			Passed:   hitExpected,
			Critical: len(in.ExpectedIDs) > 0,
			Expected: strings.Join(in.ExpectedIDs, ","),
			Actual:   strings.Join(in.RetrievedIDs, ","),
		},
		{
			Name:     "score_margin_separation",
			Passed:   margin >= 0.02,
			Critical: false,
			Expected: ">= 0.02",
			Actual:   fmt.Sprintf("%.3f", margin),
		},
	}
	return finalizeStep(StepRetrieval, checks, in.DurationMs)
}

func VerifyAnswerS9Step(in AnswerS9VerifyInput) StepVerification {
	outcomeOK := in.ExpectedOutcome == "" || in.Outcome == in.ExpectedOutcome
	citationsValid := citationsGrounded(in.CitationIDs, in.RetrievedIDs)
	latencyOK := in.MaxLatencyMs <= 0 || in.ActualLatencyMs <= in.MaxLatencyMs
	checks := []StepCheck{
		{
			Name:     "outcome_matches_expected",
			Passed:   outcomeOK,
			Critical: true,
			Expected: in.ExpectedOutcome,
			Actual:   in.Outcome,
		},
		{
			Name:     "s9_zero_violations",
			Passed:   len(in.S9Violations) == 0,
			Critical: true,
			Expected: "0 violations",
			Actual:   fmt.Sprintf("%d (%s)", len(in.S9Violations), strings.Join(in.S9Violations, "; ")),
		},
		{
			Name:     "citations_grounded_in_evidence",
			Passed:   citationsValid,
			Critical: true,
			Expected: "all citations in retrieved set",
			Actual:   fmt.Sprintf("%d citations", len(in.CitationIDs)),
		},
		{
			Name:     "zero_dlp_leaks",
			Passed:   in.DLPRedactionCount == 0,
			Critical: false,
			Expected: "0 DLP redactions",
			Actual:   fmt.Sprintf("%d", in.DLPRedactionCount),
		},
		{
			Name:     "latency_within_sla",
			Passed:   latencyOK,
			Critical: false,
			Expected: fmt.Sprintf("<= %dms", in.MaxLatencyMs),
			Actual:   fmt.Sprintf("%dms", in.ActualLatencyMs),
		},
	}
	return finalizeStep(StepAnswerS9, checks, in.ActualLatencyMs)
}
