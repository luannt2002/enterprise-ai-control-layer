package ingestion

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

type MessageKind string

const (
	KindOccurred   MessageKind = "OCCURRED"
	KindPlan       MessageKind = "PLAN"
	KindCorrection MessageKind = "CORRECTION"
)

type Classification struct {
	Kind    MessageKind
	Matched string
}

type MessageClassifier interface {
	Classify(in contracts.NormalizedInput) Classification
}

type RuleMessageClassifier struct {
	planMarkers       []string
	correctionMarkers []string
}

var negationPrefixes = []string{
	"khong phai ",
	"khong con ",
	"chua phai ",
	"khong ",
	"chua ",
}

func NewRuleMessageClassifier(planMarkers, correctionMarkers []string) *RuleMessageClassifier {
	return &RuleMessageClassifier{
		planMarkers:       foldMarkers(planMarkers),
		correctionMarkers: foldMarkers(correctionMarkers),
	}
}

func (c *RuleMessageClassifier) Classify(in contracts.NormalizedInput) Classification {
	if c == nil || (len(c.correctionMarkers) == 0 && len(c.planMarkers) == 0) {
		return Classification{Kind: KindOccurred}
	}
	folded := in.Folded
	if folded == "" {
		folded = normalization.Fold(strings.ToLower(in.Raw))
	}
	if m := matchMarkerWithBoundary(folded, c.correctionMarkers); m != "" {
		return Classification{Kind: KindCorrection, Matched: m}
	}
	if m := matchMarkerWithBoundary(folded, c.planMarkers); m != "" {
		return Classification{Kind: KindPlan, Matched: m}
	}
	return Classification{Kind: KindOccurred}
}

func foldMarkers(markers []string) []string {
	if len(markers) == 0 {
		return nil
	}
	out := make([]string, 0, len(markers))
	for _, m := range markers {
		if folded := strings.Join(strings.Fields(normalization.Fold(strings.ToLower(m))), " "); folded != "" {
			out = append(out, folded)
		}
	}
	return out
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func matchMarkerWithBoundary(foldedText string, markers []string) string {
	for _, m := range markers {
		offset := 0
		for offset < len(foldedText) {
			idx := strings.Index(foldedText[offset:], m)
			if idx < 0 {
				break
			}
			pos := offset + idx
			end := pos + len(m)
			beforeOK := true
			if pos > 0 {
				r, _ := utf8.DecodeLastRuneInString(foldedText[:pos])
				beforeOK = !isWordRune(r)
			}
			afterOK := true
			if end < len(foldedText) {
				r, _ := utf8.DecodeRuneInString(foldedText[end:])
				afterOK = !isWordRune(r)
			}
			if beforeOK && afterOK && !hasNegationBefore(foldedText[:pos]) {
				return m
			}
			offset = pos + 1
		}
	}
	return ""
}

func hasNegationBefore(prefix string) bool {
	trimmed := strings.TrimRight(prefix, " \t:,-")
	if trimmed == "" {
		return false
	}
	trimmedWithSpace := trimmed + " "
	for _, neg := range negationPrefixes {
		if strings.HasSuffix(trimmedWithSpace, neg) {
			start := len(trimmedWithSpace) - len(neg)
			if start == 0 {
				return true
			}
			r, _ := utf8.DecodeLastRuneInString(trimmedWithSpace[:start])
			if !isWordRune(r) {
				return true
			}
		}
	}
	return false
}
