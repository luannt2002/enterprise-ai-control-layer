package meta

import (
	"math"
	"strings"
	"testing"
)

func TestValidateCalibrationAndRAGConfigEdgeCases(t *testing.T) {
	validSigmoid := &RerankThresholds{
		Model:        "rerank-v1",
		MinScore:     0.5,
		ChunkFloor:   0.2,
		MinRatio:     0.5,
		Calibration:  CalibrationSigmoidLogit,
		SigmoidScale: 1.5,
		SigmoidBias:  -0.2,
	}
	if probs := validateCalibration(validSigmoid); len(probs) != 0 {
		t.Fatalf("expected valid sigmoid_logit, got %v", probs)
	}

	badCalibrations := map[string]*RerankThresholds{
		"raw with min_raw_peak":     {Calibration: CalibrationRaw, MinRawPeak: 0.5},
		"relative_peak peak > 1":    {Calibration: CalibrationRelativePeak, MinRawPeak: 1.5},
		"sigmoid with min_raw_peak": {Calibration: CalibrationSigmoidLogit, MinRawPeak: 0.2},
		"sigmoid negative scale":    {Calibration: CalibrationSigmoidLogit, SigmoidScale: -1},
		"sigmoid NaN bias":          {Calibration: CalibrationSigmoidLogit, SigmoidScale: 1, SigmoidBias: math.NaN()},
		"unknown calibration":       {Calibration: "bogus"},
	}
	for name, tc := range badCalibrations {
		if probs := validateCalibration(tc); len(probs) == 0 {
			t.Errorf("%s: expected calibration validation error", name)
		}
	}

	badRAG := Meta{
		LexicalScoring:           LexicalBM25,
		MaxContextTokens:         400,
		RetrievalCacheTTLSeconds: -5,
		DLPProfile:               "unknown_profile",
		BoostRules: []BoostRuleConfig{
			{Name: "missing-query", Bonus: 0.2},
			{Name: "bad-doc-regex", QueryRegex: "ok", DocRegex: "[unclosed", Bonus: 0.2, HeadBonus: 1.5, HeadRunes: -1},
		},
		CustomDLPPatterns: []DLPRuleConfig{
			{Name: "empty-rx", Regex: "  "},
			{Name: "bad-rx", Regex: "(unclosed"},
		},
	}
	probs := validateRAGConfig(badRAG)
	joined := strings.Join(probs, "\n")
	for _, want := range []string{"retrieval_cache_ttl_seconds", "dlp_profile", "thiếu query_regex", "doc_regex", "head_bonus", "head_runes", "thiếu regex", "regex không hợp lệ"} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected %q in problems, got:\n%s", want, joined)
		}
	}
}
