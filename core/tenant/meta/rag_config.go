package meta

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

const (
	LexicalIDF  = "idf"
	LexicalBM25 = "bm25"

	CalibrationRaw          = "raw"
	CalibrationRelativePeak = "relative_peak"
	CalibrationSigmoidLogit = "sigmoid_logit"

	MinContextTokenBudget = 200

	DLPProfileNone       = "none"
	DLPProfileVNStandard = "vn_standard"
)

type DLPRuleConfig struct {
	Name        string `yaml:"name"`
	Regex       string `yaml:"regex"`
	Replacement string `yaml:"replacement"`
}

type BoostRuleConfig struct {
	Name       string  `yaml:"name"`
	QueryRegex string  `yaml:"query_regex"`
	DocRegex   string  `yaml:"doc_regex"`
	Bonus      float64 `yaml:"bonus"`
	HeadBonus  float64 `yaml:"head_bonus"`
	HeadRunes  int     `yaml:"head_runes"`
}

func validateRAGConfig(m Meta) []string {
	var problems []string
	switch m.LexicalScoring {
	case "", LexicalIDF, LexicalBM25:
	default:
		problems = append(problems, fmt.Sprintf("pack.yaml: lexical_scoring %q không thuộc %s | %s", m.LexicalScoring, LexicalIDF, LexicalBM25))
	}
	if m.MaxContextTokens < 0 || (m.MaxContextTokens > 0 && m.MaxContextTokens < MinContextTokenBudget) {
		problems = append(problems, fmt.Sprintf("pack.yaml: max_context_tokens %d phải bằng 0 (không giới hạn) hoặc >= %d", m.MaxContextTokens, MinContextTokenBudget))
	}
	for i, r := range m.BoostRules {
		if strings.TrimSpace(r.QueryRegex) == "" {
			problems = append(problems, fmt.Sprintf("pack.yaml: boost_rules[%d] (%q) thiếu query_regex", i, r.Name))
		} else if _, err := regexp.Compile("(?i)" + r.QueryRegex); err != nil {
			problems = append(problems, fmt.Sprintf("pack.yaml: boost_rules[%d] (%q) query_regex không hợp lệ: %v", i, r.Name, err))
		}
		if strings.TrimSpace(r.DocRegex) != "" {
			if _, err := regexp.Compile("(?i)" + r.DocRegex); err != nil {
				problems = append(problems, fmt.Sprintf("pack.yaml: boost_rules[%d] (%q) doc_regex không hợp lệ: %v", i, r.Name, err))
			}
		}
		if math.IsNaN(r.Bonus) || math.IsInf(r.Bonus, 0) || r.Bonus < 0 || r.Bonus > 1 {
			problems = append(problems, fmt.Sprintf("pack.yaml: boost_rules[%d] (%q) bonus %v phải trong [0, 1]", i, r.Name, r.Bonus))
		}
		if math.IsNaN(r.HeadBonus) || math.IsInf(r.HeadBonus, 0) || r.HeadBonus < 0 || r.HeadBonus > 1 {
			problems = append(problems, fmt.Sprintf("pack.yaml: boost_rules[%d] (%q) head_bonus %v phải trong [0, 1]", i, r.Name, r.HeadBonus))
		}
		if r.HeadRunes < 0 {
			problems = append(problems, fmt.Sprintf("pack.yaml: boost_rules[%d] (%q) head_runes %d phải >= 0", i, r.Name, r.HeadRunes))
		}
	}
	if m.RetrievalCacheTTLSeconds < 0 {
		problems = append(problems, fmt.Sprintf("pack.yaml: retrieval_cache_ttl_seconds %d phải >= 0", m.RetrievalCacheTTLSeconds))
	}
	switch m.DLPProfile {
	case "", DLPProfileNone, DLPProfileVNStandard:
	default:
		problems = append(problems, fmt.Sprintf("pack.yaml: dlp_profile %q không thuộc %s | %s", m.DLPProfile, DLPProfileNone, DLPProfileVNStandard))
	}
	for i, r := range m.CustomDLPPatterns {
		if strings.TrimSpace(r.Regex) == "" {
			problems = append(problems, fmt.Sprintf("pack.yaml: custom_dlp_patterns[%d] (%q) thiếu regex", i, r.Name))
		} else if _, err := regexp.Compile(r.Regex); err != nil {
			problems = append(problems, fmt.Sprintf("pack.yaml: custom_dlp_patterns[%d] (%q) regex không hợp lệ: %v", i, r.Name, err))
		}
	}
	return problems
}

func validateCalibration(t *RerankThresholds) []string {
	switch t.Calibration {
	case "", CalibrationRaw:
		if t.MinRawPeak != 0 || t.SigmoidScale != 0 || t.SigmoidBias != 0 {
			return []string{"pack.yaml: rerank_thresholds.min_raw_peak / sigmoid_* chỉ dùng khi khai calibration tương ứng"}
		}
		return nil
	case CalibrationRelativePeak:
		if t.SigmoidScale != 0 || t.SigmoidBias != 0 {
			return []string{"pack.yaml: rerank_thresholds.calibration=relative_peak không dùng sigmoid_scale / sigmoid_bias"}
		}
		if math.IsNaN(t.MinRawPeak) || math.IsInf(t.MinRawPeak, 0) || t.MinRawPeak < 0 || t.MinRawPeak > 1 {
			return []string{fmt.Sprintf("pack.yaml: rerank_thresholds.min_raw_peak %v phải trong [0, 1]", t.MinRawPeak)}
		}
		return nil
	case CalibrationSigmoidLogit:
		if t.MinRawPeak != 0 {
			return []string{"pack.yaml: rerank_thresholds.calibration=sigmoid_logit không dùng min_raw_peak"}
		}
		if math.IsNaN(t.SigmoidScale) || math.IsInf(t.SigmoidScale, 0) || t.SigmoidScale < 0 {
			return []string{fmt.Sprintf("pack.yaml: rerank_thresholds.sigmoid_scale %v phải >= 0", t.SigmoidScale)}
		}
		if math.IsNaN(t.SigmoidBias) || math.IsInf(t.SigmoidBias, 0) {
			return []string{fmt.Sprintf("pack.yaml: rerank_thresholds.sigmoid_bias %v không hợp lệ", t.SigmoidBias)}
		}
		return nil
	default:
		return []string{fmt.Sprintf("pack.yaml: rerank_thresholds.calibration %q không thuộc %s | %s | %s",
			t.Calibration, CalibrationRaw, CalibrationRelativePeak, CalibrationSigmoidLogit)}
	}
}
