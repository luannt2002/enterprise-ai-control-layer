package ragcases

import (
	"context"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	irag "github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

type SemanticProbe struct {
	Category           string   `json:"category"`
	Query              string   `json:"query"`
	ExpectedSubstrings []string `json:"expected_substrings,omitempty"`
	ExpectOutOfScope   bool     `json:"expect_out_of_scope,omitempty"`
	MinScore           float64  `json:"min_score,omitempty"`
}

type ReleaseGatePolicy struct {
	MinPassRate    float64 `json:"min_pass_rate"`
	MinAvgScore    int     `json:"min_avg_score"`
	RequireZeroRed bool    `json:"require_zero_red"`
}

type ReleaseGateVerdict struct {
	ReadyForProd bool                                    `json:"ready_for_prod"`
	PassRate     float64                                 `json:"pass_rate"`
	AvgScore     int                                     `json:"avg_score"`
	FailedProbes int                                     `json:"failed_probes"`
	TotalProbes  int                                     `json:"total_probes"`
	BlockReasons []string                                `json:"block_reasons,omitempty"`
	Reports      []validation.PipelineVerificationReport `json:"reports"`
	QueryEntries []QueryEvalEntry                        `json:"query_entries"`
}

type AnswerVerificationResult struct {
	Outcome           string
	AnswerText        string
	CitationIDs       []string
	S9Violations      []string
	DLPRedactionCount int
	LatencyMs         int64
}

type SemanticGateDeps struct {
	Embedder     irag.Embedder
	Reranker     irag.Reranker
	Calibrator   irag.ScoreCalibrator
	AnswerRunner func(ctx context.Context, ix *irag.MemoryIndex, pr contracts.Principal, query string) (AnswerVerificationResult, error)
}

func RunSemanticReleaseGate(ctx context.Context, pr contracts.Principal, doc irag.Document, probes []SemanticProbe, policy ReleaseGatePolicy) ReleaseGateVerdict {
	return RunSemanticReleaseGateWithDeps(ctx, pr, doc, probes, policy, SemanticGateDeps{})
}

func RunSemanticReleaseGateWithDeps(ctx context.Context, pr contracts.Principal, doc irag.Document, probes []SemanticProbe, policy ReleaseGatePolicy, deps SemanticGateDeps) ReleaseGateVerdict {
	if policy.MinPassRate <= 0 {
		policy.MinPassRate = 0.95
	}
	if policy.MinAvgScore <= 0 {
		policy.MinAvgScore = 90
	}
	ins := irag.InspectDocument(doc, 200)
	ix := irag.NewMemoryIndex(doc.Tenant, []irag.Document{doc})

	var embedInput *validation.EmbedVerifyInput
	pathLabel := "memory_lexical"
	if deps.Embedder != nil {
		texts := ix.EmbedTexts()
		t0 := time.Now()
		vecs, err := deps.Embedder.Embed(ctx, texts, false)
		embedMs := time.Since(t0).Milliseconds()
		dim := 0
		if len(vecs) > 0 {
			dim = len(vecs[0])
		}
		embedInput = &validation.EmbedVerifyInput{
			ExpectedCount: len(texts),
			ExpectedDim:   dim,
			Vectors:       vecs,
			DurationMs:    embedMs,
		}
		if err == nil && len(vecs) == len(texts) {
			vecMap := make(map[string][]float32, len(texts))
			for i, txt := range texts {
				vecMap[irag.EmbedKey(txt)] = vecs[i]
			}
			ix.Semantic = &irag.Semantic{
				Embedder:   deps.Embedder,
				Vectors:    vecMap,
				Reranker:   deps.Reranker,
				MinScore:   0.15,
				Calibrator: deps.Calibrator,
			}
			pathLabel = "hybrid_semantic"
		}
	}

	var brokenTbl, ghost, oversized, dup int
	for _, d := range ins.Audit.Defects {
		switch d.Code {
		case irag.DefectBrokenTableHeader:
			brokenTbl++
		case irag.DefectGhostHeading:
			ghost++
		case irag.DefectOversizedChunk:
			oversized++
		case irag.DefectDuplicateChunk:
			dup++
		}
	}

	out := ReleaseGateVerdict{
		ReadyForProd: true,
		TotalProbes:  len(probes),
		Reports:      make([]validation.PipelineVerificationReport, 0, len(probes)),
		QueryEntries: make([]QueryEvalEntry, 0, len(probes)),
	}
	if policy.RequireZeroRed && ins.DryRun.Status == irag.IngestRed {
		out.ReadyForProd = false
		out.BlockReasons = append(out.BlockReasons, "document failed ingest dry-run with RED status")
	}

	var passedCount, scoreSum int
	for _, probe := range probes {
		start := time.Now()
		ev, _ := ix.Retrieve(ctx, pr, probe.Query, 5)
		elapsed := time.Since(start).Milliseconds()

		ids := make([]string, 0, len(ev))
		scores := make([]float64, 0, len(ev))
		matchedIDs := make([]string, 0, len(ev))
		var hitRank int
		for idx, e := range ev {
			ids = append(ids, e.ID)
			scores = append(scores, e.Confidence)
			if matchesAllSubstrings(e.Text, probe.ExpectedSubstrings) {
				matchedIDs = append(matchedIDs, e.ID)
				if hitRank == 0 {
					hitRank = idx + 1
				}
			}
		}

		minScore := probe.MinScore
		if minScore <= 0 {
			minScore = 0.15
		}
		expectedIDs := matchedIDs
		if !probe.ExpectOutOfScope && len(probe.ExpectedSubstrings) > 0 && len(matchedIDs) == 0 {
			expectedIDs = []string{"expected_semantic_match_missing"}
		}

		outcome := "ANSWERED"
		expectedOutcome := "ANSWERED"
		if probe.ExpectOutOfScope {
			expectedOutcome = "OUT_OF_SCOPE"
			if len(ev) == 0 {
				outcome = "OUT_OF_SCOPE"
			}
		} else if len(ev) == 0 {
			outcome = "INSUFFICIENT_EVIDENCE"
		}

		var citeIDs []string
		if len(ids) > 0 && !probe.ExpectOutOfScope {
			citeIDs = []string{ids[0]}
		}
		var answerText string
		var s9Violations []string
		var dlpCount int
		maxLatencyMs := int64(3000)
		actualLatencyMs := elapsed
		if deps.AnswerRunner != nil {
			pathLabel = "live_5step"
			maxLatencyMs = 30000
			ans, ansErr := deps.AnswerRunner(ctx, ix, pr, probe.Query)
			if ansErr != nil {
				outcome = "SYSTEM_FAILURE"
				s9Violations = append(s9Violations, ansErr.Error())
			} else {
				outcome = ans.Outcome
				answerText = ans.AnswerText
				if len(ans.CitationIDs) > 0 {
					citeIDs = ans.CitationIDs
				}
				s9Violations = ans.S9Violations
				dlpCount = ans.DLPRedactionCount
				if ans.LatencyMs > 0 {
					actualLatencyMs = ans.LatencyMs
				}
			}
		}

		rep := validation.VerifyPipeline(validation.PipelineVerifyInput{
			DocumentID: doc.ID,
			Query:      probe.Query,
			Parse: &validation.ParseVerifyInput{
				RawBytes:          len(doc.Body),
				ParsedRunes:       len([]rune(doc.Body)),
				Coverage:          ins.Scorecard.Coverage,
				DefangedInjection: ins.DryRun.Sanitize.DefangedInjection,
				Blocked:           ins.DryRun.Status == irag.IngestRed,
			},
			Chunk: &validation.ChunkVerifyInput{
				TotalChunks:        ins.Scorecard.TotalChunks,
				TinyChunks:         ins.Scorecard.TinyChunks,
				LowQualityChunks:   ins.Scorecard.LowQualityChunks,
				BrokenTableHeaders: brokenTbl,
				GhostHeadings:      ghost,
				OversizedChunks:    oversized,
				DuplicateChunks:    dup,
			},
			Embed: embedInput,
			Retrieval: &validation.RetrievalVerifyInput{
				Query:            probe.Query,
				ExpectOutOfScope: probe.ExpectOutOfScope,
				RetrievedIDs:     ids,
				ExpectedIDs:      expectedIDs,
				Scores:           scores,
				MinScore:         minScore,
				DurationMs:       elapsed,
			},
			AnswerS9: &validation.AnswerS9VerifyInput{
				Outcome:           outcome,
				ExpectedOutcome:   expectedOutcome,
				AnswerText:        answerText,
				CitationIDs:       citeIDs,
				RetrievedIDs:      ids,
				S9Violations:      s9Violations,
				DLPRedactionCount: dlpCount,
				MaxLatencyMs:      maxLatencyMs,
				ActualLatencyMs:   actualLatencyMs,
			},
		})
		if !validation.VerifyPipelineCertificate(rep) {
			out.ReadyForProd = false
			out.BlockReasons = append(out.BlockReasons, "certificate hash verification failed")
		}

		out.Reports = append(out.Reports, rep)
		scoreSum += rep.OverallScore
		if rep.OverallStatus == validation.VerifyPass || rep.OverallStatus == validation.VerifyWarn {
			passedCount++
		} else {
			out.FailedProbes++
		}

		var hit4, recall5, mrr, ndcg, topScore float64
		if len(scores) > 0 {
			topScore = scores[0]
		}
		if probe.ExpectOutOfScope {
			if len(ev) == 0 {
				hit4, recall5, mrr, ndcg = 1, 1, 1, 1
			}
		} else if hitRank > 0 {
			recall5 = 1
			mrr = 1.0 / float64(hitRank)
			ndcg = mrr
			if hitRank <= 4 {
				hit4 = 1
			}
		}
		out.QueryEntries = append(out.QueryEntries, QueryEvalEntry{
			Category:  probe.Category,
			Query:     probe.Query,
			Path:      pathLabel,
			TopScore:  topScore,
			MinScore:  minScore,
			HitAt4:    hit4,
			RecallAt5: recall5,
			MRR:       mrr,
			NDCG:      ndcg,
			Outcome:   outcome,
			S9Passed:  rep.OverallStatus != validation.VerifyFail,
			TotalMs:   actualLatencyMs,
		})
	}

	if out.TotalProbes > 0 {
		out.PassRate = float64(passedCount) / float64(out.TotalProbes)
		out.AvgScore = scoreSum / out.TotalProbes
	}
	if out.PassRate < policy.MinPassRate {
		out.ReadyForProd = false
		out.BlockReasons = append(out.BlockReasons, "semantic pass rate below production release threshold")
	}
	if out.AvgScore < policy.MinAvgScore {
		out.ReadyForProd = false
		out.BlockReasons = append(out.BlockReasons, "average 5-step verification score below production threshold")
	}
	return out
}

func matchesAllSubstrings(text string, subs []string) bool {
	if len(subs) == 0 {
		return true
	}
	lower := strings.ToLower(text)
	for _, s := range subs {
		if !strings.Contains(lower, strings.ToLower(s)) {
			return false
		}
	}
	return true
}
