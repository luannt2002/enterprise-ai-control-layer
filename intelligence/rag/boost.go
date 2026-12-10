package rag

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

const defaultBoostHeadRunes = 200

type BoostRule struct {
	Name       string
	QueryRegex string
	DocRegex   string
	Bonus      float64
	HeadBonus  float64
	HeadRunes  int
}

type compiledBoostRule struct {
	name      string
	queryRe   *regexp.Regexp
	docRe     *regexp.Regexp
	bonus     float64
	headBonus float64
	headRunes int
}

type BoostEngine struct {
	rules []compiledBoostRule
}

func NewBoostEngine(rules []BoostRule) (*BoostEngine, error) {
	compiled := make([]compiledBoostRule, 0, len(rules))
	for i, r := range rules {
		if strings.TrimSpace(r.QueryRegex) == "" {
			return nil, fmt.Errorf("boost rule %d (%q): query_regex is required", i, r.Name)
		}
		if !validUnitScore(r.Bonus) {
			return nil, fmt.Errorf("boost rule %d (%q): bonus must be in [0, 1]", i, r.Name)
		}
		if !validUnitScore(r.HeadBonus) {
			return nil, fmt.Errorf("boost rule %d (%q): head_bonus must be in [0, 1]", i, r.Name)
		}
		if r.HeadRunes < 0 {
			return nil, fmt.Errorf("boost rule %d (%q): head_runes must be >= 0", i, r.Name)
		}
		qRe, err := regexp.Compile("(?i)" + r.QueryRegex)
		if err != nil {
			return nil, fmt.Errorf("boost rule %d (%q): invalid query_regex: %w", i, r.Name, err)
		}
		var dRe *regexp.Regexp
		if strings.TrimSpace(r.DocRegex) != "" {
			dRe, err = regexp.Compile("(?i)" + r.DocRegex)
			if err != nil {
				return nil, fmt.Errorf("boost rule %d (%q): invalid doc_regex: %w", i, r.Name, err)
			}
		}
		headRunes := r.HeadRunes
		if headRunes == 0 {
			headRunes = defaultBoostHeadRunes
		}
		headBonus := r.HeadBonus
		if headBonus == 0 {
			headBonus = r.Bonus
		}
		compiled = append(compiled, compiledBoostRule{
			name:      r.Name,
			queryRe:   qRe,
			docRe:     dRe,
			bonus:     r.Bonus,
			headBonus: headBonus,
			headRunes: headRunes,
		})
	}
	return &BoostEngine{rules: compiled}, nil
}

func (e *BoostEngine) Compute(query, docText string) float64 {
	if e == nil || len(e.rules) == 0 || query == "" || docText == "" {
		return 0
	}
	best := 0.0
	docLower := ""
	for _, r := range e.rules {
		matches := r.queryRe.FindAllString(query, -1)
		if len(matches) == 0 {
			continue
		}
		head := prefixRunes(docText, r.headRunes)
		if r.docRe != nil {
			if r.docRe.MatchString(head) {
				best = max(best, r.headBonus)
			} else if r.docRe.MatchString(docText) {
				best = max(best, r.bonus)
			}
			continue
		}
		if docLower == "" {
			docLower = strings.ToLower(docText)
		}
		headLower := strings.ToLower(head)
		for _, m := range matches {
			needle := strings.ToLower(strings.TrimSpace(m))
			if needle == "" {
				continue
			}
			if strings.Contains(headLower, needle) {
				best = max(best, r.headBonus)
			} else if strings.Contains(docLower, needle) {
				best = max(best, r.bonus)
			}
		}
	}
	return clampUnit(best)
}

func validUnitScore(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= 1
}

func prefixRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == maxRunes {
			return s[:i]
		}
		count++
	}
	return s
}
