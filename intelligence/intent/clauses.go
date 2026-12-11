package intent

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"slices"
	"strings"
	"unicode"
)

func (s *Set) backgroundRanges(raw string) (out [][2]int) {
	if len(s.opt.PurposeMarkers) == 0 {
		return nil
	}
	for _, c := range clauseSpans(raw) {
		ct := raw[c[0]:c[1]]
		at := -1
		for _, m := range s.opt.PurposeMarkers {
			if sp := normalization.PhraseSpans(ct, m); len(sp) > 0 && (at < 0 || sp[0][0] < at) {
				at = sp[0][0]
			}
		}
		if at >= 0 && !s.asking(ct[at:]) {
			out = append(out, [2]int{c[0] + at, c[1]})
		}
	}
	return out
}

func clauseSpans(text string) (spans [][2]int) {
	start := 0
	for i := 0; i < len(text); i++ {
		if strings.IndexByte(",;.?!", text[i]) >= 0 && (i+1 >= len(text) || text[i+1] == ' ' || text[i+1] == '\n') {
			spans = append(spans, [2]int{start, i})
			start = i + 1
		}
	}
	return append(spans, [2]int{start, len(text)})
}

func (s *Set) premiseRanges(in contracts.NormalizedInput, res contracts.Resolution) [][2]int {
	raw := in.Raw
	cl := clauseSpans(raw)
	if len(cl) < 2 {
		return nil
	}
	markers := append(slices.Clone(s.opt.FocusMarkers), s.opt.QuantityMarkers...)
	q := slices.IndexFunc(cl, func(c [2]int) bool {
		return s.asking(raw[c[0]:c[1]])
	})
	if q < 0 {
		return nil
	}
	if q > 0 && s.onlyMarkers(raw[cl[q][0]:cl[q][1]], markers) {
		q--
	}
	var out [][2]int
	for i := range cl {

		if i != q && s.hasFigure(in, res, cl[i][0], cl[i][1]) {
			out = append(out, cl[i])
		}
	}

	if len(out) == 0 || !s.ownMetric(maskRanges(raw, s.backgroundRanges(raw))[cl[q][0]:cl[q][1]], s.hasFigure(in, res, cl[q][0], cl[q][1])) {
		return nil
	}
	return out
}

func (s *Set) ownMetric(clause string, hasOwnFigure bool) bool {
	for _, d := range s.defs {
		if d.Weak || len(d.Terms) == 0 || contracts.RouteKind(d.Route) == contracts.RouteRAG {
			continue
		}
		for _, k := range d.Keywords {
			missing := 0
			for _, w := range strings.Fields(k) {
				if len(normalization.PhraseSpans(clause, w)) == 0 {
					missing++
				}
			}
			if missing == 0 {
				return true
			}
			if hasOwnFigure && missing < len(strings.Fields(k)) && !s.neutralOnly(k, clause) {
				return true
			}
		}
	}
	return false
}

func (s *Set) neutralOnly(keyword, clause string) bool {
	for _, w := range strings.Fields(keyword) {
		if len(normalization.PhraseSpans(clause, w)) == 0 {
			continue
		}
		if !s.isNeutral(w) {
			return false
		}
	}
	return true
}

func (s *Set) onlyMarkers(clause string, markers []string) bool {
	b := []byte(clause)
	for _, p := range append(slices.Clone(markers), s.opt.NeutralWords...) {
		for _, sp := range normalization.PhraseSpans(clause, p) {
			for j := sp[0]; j < sp[1]; j++ {
				b[j] = ' '
			}
		}
	}
	return !strings.ContainsFunc(string(b), func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
}

var defaultLabelContext = new(normalization.Engine).LabelContext

func (s *Set) hasFigure(in contracts.NormalizedInput, res contracts.Resolution, start, end int) bool {
	labels := s.opt.Labels
	if labels == nil {
		labels = defaultLabelContext
	}
	inName := func(sp contracts.Span) bool {
		return slices.ContainsFunc(res.Entities, func(e contracts.EntityRef) bool { return e.Start <= sp.Start && sp.End <= e.End }) ||
			slices.ContainsFunc(res.Ambiguous, func(m contracts.AmbiguousMention) bool { return m.Start <= sp.Start && sp.End <= m.End })
	}
	return slices.ContainsFunc(in.Spans, func(sp contracts.Span) bool {
		if sp.Start < start || sp.End > end {
			return false
		}
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney:
			return true
		case contracts.ValueNumber:
			_, period := normalization.PeriodQualifier(in.Raw, sp.Start, sp.End)
			return !inName(sp) && !period && !labels(in.Raw, sp.Start, sp.End)
		}
		return false
	})
}

func nameRanges(res contracts.Resolution) [][2]int {
	var out [][2]int
	for _, e := range res.Entities {
		out = append(out, [2]int{e.Start, e.End})
	}
	for _, m := range res.Ambiguous {
		out = append(out, [2]int{m.Start, m.End})
	}
	return out
}

func maskRanges(text string, ranges [][2]int) string {
	if len(ranges) == 0 {
		return text
	}
	b := []byte(text)
	for _, r := range ranges {
		for i := r[0]; i < r[1]; i++ {
			b[i] = ' '
		}
	}
	return string(b)
}

func FocusClause(text string, markers []string) (start, end int, ok bool) {
	at := -1
	for _, m := range markers {
		if sp := normalization.PhraseSpans(text, m); len(sp) > 0 && (at < 0 || sp[0][0] < at) {
			at = sp[0][0]
		}
	}
	if at < 0 {
		return 0, 0, false
	}
	start, end = 0, len(text)
	for i := 0; i < len(text); i++ {
		if !strings.ContainsRune(",;.?!", rune(text[i])) || (i+1 < len(text) && text[i+1] != ' ' && text[i+1] != '\n') {
			continue
		}
		if i < at {
			start = i + 1
		} else if end == len(text) {
			end = i
		}
	}

	return start, end, start > 0 || strings.TrimSpace(strings.TrimLeft(text[end:], ",;.?!")) != ""
}

func (s *Set) scopeSignal(in contracts.NormalizedInput, res contracts.Resolution, implicit string) bool {
	if len(res.Entities)+len(res.Ambiguous) == 0 {
		return false
	}
	if slices.ContainsFunc(in.SpansOf(contracts.ValueTerm), func(sp contracts.Span) bool {
		return slices.ContainsFunc(s.defs, func(d Def) bool { return slices.Contains(d.Terms, sp.Value.Text) })
	}) {
		return true
	}
	return implicit != "" && s.volumeFigure(in) && (s.confirming(in.Raw) || s.metricWord(in.Raw))
}

func (s *Set) confirming(text string) bool {
	return slices.ContainsFunc(s.opt.FocusMarkers, func(m string) bool { return normalization.ContainsPhrase(text, m) })
}

func (s *Set) volumeFigure(in contracts.NormalizedInput) bool {
	return s.volumeFigureIn(in, 0, len(in.Raw))
}

func (s *Set) volumeFigureIn(in contracts.NormalizedInput, start, end int) bool {
	if s.opt.QuantityFits == nil {
		return false
	}
	return slices.ContainsFunc(in.SpansOf(contracts.ValueQuantity), func(sp contracts.Span) bool {
		if sp.Start < start || sp.End > end {
			return false
		}
		return slices.ContainsFunc(s.defs, func(d Def) bool {
			for _, m := range d.MetricByTerm {
				if s.opt.QuantityFits(m, sp.Value) {
					return true
				}
			}
			return false
		})
	})
}

func (s *Set) metricWord(text string) bool {
	for _, d := range s.defs {
		if d.Weak || len(d.Terms) == 0 || contracts.RouteKind(d.Route) == contracts.RouteRAG {
			continue
		}
		for _, k := range d.Keywords {
			for _, w := range strings.Fields(k) {
				if !s.isNeutral(w) && len(normalization.PhraseSpans(text, w)) > 0 {
					return true
				}
			}
		}
	}
	return false
}

func (s *Set) isNeutral(w string) bool {
	return slices.ContainsFunc(s.opt.NeutralWords, func(n string) bool {
		sp := normalization.PhraseSpans(w, n)
		return len(sp) > 0 && sp[0][0] == 0 && sp[0][1] == len(w)
	})
}
