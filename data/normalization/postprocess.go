package normalization

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const pendingAbbrRulePrefix = "abbr:pending:"

func pendingAbbrSpan(raw, abbr string, start, end int) contracts.Span {
	return contracts.Span{
		Kind:  contracts.ValueTerm,
		Raw:   raw,
		Start: start,
		End:   end,
		Value: contracts.Value{Kind: contracts.ValueTerm},
		Rule:  pendingAbbrRulePrefix + abbr,
	}
}

func pendingAbbrOf(sp contracts.Span) (string, bool) {
	return strings.CutPrefix(sp.Rule, pendingAbbrRulePrefix)
}

func (e *Engine) resolveAbbreviations(s string, spans []contracts.Span, opt Options) ([]contracts.Span, []contracts.Ambiguity) {
	out := make([]contracts.Span, 0, len(spans))
	var ambs []contracts.Ambiguity
	for k, sp := range spans {
		abbr, pending := pendingAbbrOf(sp)
		if !pending {
			out = append(out, sp)
			continue
		}
		def := e.abbrs[abbr]
		var next *contracts.Span
		if k+1 < len(spans) && tightGap(s[sp.End:spans[k+1].Start]) {
			next = &spans[k+1]
		}
		chosen, rule, conf := e.resolveAbbreviationMeaning(def, next, opt)
		if chosen == "" {
			amb := contracts.Ambiguity{
				Raw:        sp.Raw,
				Reason:     "viết tắt nhiều nghĩa, ngữ cảnh không đủ để chọn",
				Candidates: make([]contracts.Value, 0, len(def.Meanings)),
			}
			for _, m := range def.Meanings {
				amb.Candidates = append(amb.Candidates, contracts.Value{Kind: contracts.ValueTerm, Text: m.Term})
			}
			ambs = append(ambs, amb)
			continue
		}
		sp.Value.Text, sp.Rule, sp.Confidence = chosen, rule, conf
		out = append(out, sp)
	}
	return out, ambs
}

func (e *Engine) resolveAbbreviationMeaning(def AbbrDef, next *contracts.Span, opt Options) (term, rule string, conf float64) {
	if len(def.Meanings) == 1 {
		return def.Meanings[0].Term, "abbr:single", 0.9
	}
	if next != nil && (next.Kind == contracts.ValueQuantity || next.Kind == contracts.ValueMoney) {
		dim := e.unitDefs[next.Value.Unit].Dimension
		for _, m := range def.Meanings {
			if m.WhenNextDimension != "" && m.WhenNextDimension == dim {
				return m.Term, "abbr:next_dimension", 1
			}
		}
	}
	if opt.Scope != "" {
		for _, m := range def.Meanings {
			if slices.Contains(m.Scopes, opt.Scope) {
				term, rule, conf = m.Term, "abbr:scope", 0.9
			}
		}
		if term != "" {
			return term, rule, conf
		}
	}
	beforeBareNumber := next != nil && next.Kind == contracts.ValueNumber
	if !beforeBareNumber {
		for _, m := range def.Meanings {
			if m.Default {
				term, rule, conf = m.Term, "abbr:default", 0.7
			}
		}
	}
	return term, rule, conf
}

func (e *Engine) unitsFromTerms(s string, spans []contracts.Span) []contracts.Span {
	for k := range spans {
		if spans[k].Kind != contracts.ValueNumber {
			continue
		}
		term := e.findAdjacentTerm(s, spans, k)
		def, ok := e.termDefs[term]
		if !ok || def.DefaultUnit == "" {
			continue
		}
		u := e.unitDefs[def.DefaultUnit]
		spans[k].Kind = contracts.ValueKind(u.Kind)
		spans[k].Value.Kind = contracts.ValueKind(u.Kind)
		spans[k].Value.Unit = u.Unit
		spans[k].Confidence = 0.8
		spans[k].Rule += "+unit_from_term:" + term
	}
	return spans
}

func (e *Engine) findAdjacentTerm(s string, spans []contracts.Span, idx int) string {
	for p := idx - 1; p >= 0; p-- {
		if spans[p].Kind != contracts.ValueTerm {
			continue
		}
		gap := s[spans[p].End:spans[idx].Start]
		if sameClause(gap) && wordCount(gap) <= 2 {
			return spans[p].Value.Text
		}
		break
	}
	if idx+1 < len(spans) && spans[idx+1].Kind == contracts.ValueTerm && tightGap(s[spans[idx].End:spans[idx+1].Start]) {
		return spans[idx+1].Value.Text
	}
	return ""
}

func tightGap(gap string) bool {
	return utf8.RuneCountInString(gap) <= 3 && strings.Trim(gap, " :-=\t") == ""
}

func sameClause(gap string) bool { return !strings.ContainsAny(gap, "\n,;.!?") }

func wordCount(s string) int { return len(strings.Fields(strings.Trim(s, " :-="))) }
