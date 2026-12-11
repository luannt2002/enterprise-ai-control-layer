package intent

import (
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (s *Set) dataIn(in contracts.NormalizedInput, res contracts.Resolution, rawBG string, start, end int) bool {
	text := s.withoutCues(rawBG[start:end])
	return slices.ContainsFunc(nameRanges(res), func(r [2]int) bool { return r[0] < end && start < r[1] }) ||
		s.hasFigure(in, res, start, end) || s.asking(text) || s.metricWord(text)
}

func (s *Set) conditional(clause string, at int, others bool) bool {
	trimmed := len(clause) - len(strings.TrimLeft(clause, " "))
	return slices.ContainsFunc(spansOf(clause, s.opt.ConditionMarkers), func(sp [2]int) bool {
		if sp[0] != trimmed {
			return false
		}
		if end := firstSpan(clause[sp[1]:], s.opt.ConditionCloseMarkers); end >= 0 {
			return at < sp[1]+end
		}
		return others
	})
}

func (s *Set) consequent(in contracts.NormalizedInput, res contracts.Resolution, rawBG string, start, end int) bool {
	text := rawBG[start:end]
	return s.asking(text) || s.UnsupportedCue(text) || s.hasFigure(in, res, start, end) ||
		slices.ContainsFunc(nameRanges(res), func(r [2]int) bool { return start < r[1] && r[0] < end })
}

func ValidSignal(sig string, dimensionKnown func(string) bool) error {
	kind, arg, _ := strings.Cut(sig, ":")
	switch {
	case sig == SignalStatedValue:
		return nil
	case kind == "span" && (arg == string(contracts.ValueMoney) || arg == string(contracts.ValueQuantity) || arg == string(contracts.ValueNumber)):
		return nil
	case kind == "asked_unit" && arg != "" && dimensionKnown(arg):
		return nil
	}
	return fmt.Errorf("tín hiệu %q không hợp lệ (nhận span:<money|quantity|number>, asked_unit:<chiều đo của lexicon>)", sig)
}

func (s *Set) signalHit(sig string, in contracts.NormalizedInput, start, end int) bool {
	kind, arg, _ := strings.Cut(sig, ":")
	inRange := func(sp contracts.Span) bool { return sp.Start >= start && sp.End <= end }
	switch kind {
	case "span":
		return slices.ContainsFunc(in.Spans, func(sp contracts.Span) bool { return inRange(sp) && string(sp.Kind) == arg })
	case "asked_unit":
		return s.askedUnit(in.Raw[start:end], arg)
	}
	return false
}

func (s *Set) askedUnit(text, dimension string) bool {
	if s.opt.UnitAliases == nil {
		return false
	}
	units := slices.Clone(s.opt.UnitAliases(dimension))
	slices.SortStableFunc(units, func(a, b string) int { return len(b) - len(a) })
	for _, q := range s.opt.QuantityMarkers {
		for _, sp := range normalization.PhraseSpans(text, q) {
			rest, eaten := text[sp[1]:], false
			for {
				trimmed := strings.TrimLeft(rest, " ")
				if n := leadingAlias(trimmed, units); n > 0 {
					rest, eaten = trimmed[n:], true
					break
				}
				w := leadingWord(trimmed)
				if w == "" || !normalization.HasNumberWord(w) {
					break
				}
				rest, eaten = trimmed[len(w):], true
			}
			if eaten && s.moneyPhraseEnds(rest) {
				return true
			}
		}
	}
	return false
}

func leadingAlias(text string, aliases []string) int {
	for _, a := range aliases {
		if sp := normalization.PhraseSpans(text, a); len(sp) > 0 && sp[0][0] == 0 {
			return sp[0][1]
		}
	}
	return 0
}

func leadingWord(text string) string {
	end := 0
	for end < len(text) {
		r, n := utf8.DecodeRuneInString(text[end:])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r) {
			break
		}
		end += n
	}
	return text[:end]
}

func (s *Set) moneyPhraseEnds(rest string) bool {
	tail := rest
	for _, c := range clauseSpans(rest) {
		tail = rest[c[0]:c[1]]
		break
	}
	trimmed := strings.TrimLeft(tail, " ")
	w := leadingWord(trimmed)
	return w == "" || s.isNeutral(w) || normalization.HasNumberWord(w) || s.onlyMarkers(trimmed, slices.Concat(s.opt.QuantityMarkers, s.opt.FocusMarkers))
}

func (s *Set) asking(text string) bool {
	text = s.withoutCues(text)
	return slices.ContainsFunc(slices.Concat(s.opt.FocusMarkers, s.opt.QuantityMarkers), func(m string) bool { return normalization.ContainsPhrase(text, m) })
}

func (s *Set) withoutCues(text string) string {
	cues := s.cuePhrases()
	if len(cues) == 0 {
		return text
	}
	return maskRanges(text, spansOf(text, cues))
}

func spansOf(text string, phrases []string) (out [][2]int) {
	for _, p := range phrases {
		out = append(out, normalization.PhraseSpans(text, p)...)
	}
	return out
}

func (s *Set) hasSourceName(text string) bool {
	return s.opt.SourceNames != nil && len(spansOf(text, s.opt.SourceNames(""))) > 0
}

func (s *Set) meaningOptions() []string {
	var out []string
	for _, d := range s.defs {
		if len(d.Terms) > 0 && !d.Weak && contracts.RouteKind(d.Route) != contracts.RouteRAG {
			out = append(out, d.Name)
		}
	}
	return out
}

func (s *Set) generic(in contracts.NormalizedInput, res contracts.Resolution, implicit string) (Def, bool, string) {
	raw := in.Raw
	if !slices.ContainsFunc(s.opt.FocusMarkers, func(m string) bool { return len(normalization.PhraseSpans(raw, m)) > 0 }) {
		return Def{}, false, "câu không có cụm xác nhận"
	}
	var gen []Def
	term := ""
	for _, sp := range in.SpansOf(contracts.ValueTerm) {
		for _, d := range s.defs {
			if d.Weak && slices.Contains(d.Terms, sp.Value.Text) && !slices.ContainsFunc(gen, func(g Def) bool { return g.Name == d.Name }) {
				gen, term = append(gen, d), sp.Value.Text
			}
		}
	}
	if len(gen) == 0 && implicit != "" {
		for _, d := range s.defs {
			if d.Weak && slices.Contains(d.Terms, implicit) {
				gen, term = append(gen, d), implicit
			}
		}
	}
	if len(gen) != 1 || gen[0].MetricByTerm[term] == "" {
		return Def{}, false, fmt.Sprintf("không có đúng một ý định yếu đòi thuật ngữ của câu (có %d)", len(gen))
	}
	metric := gen[0].MetricByTerm[term]
	var own, other []string
	for _, d := range s.defs {
		if d.Weak || len(d.Terms) == 0 || contracts.RouteKind(d.Route) == contracts.RouteRAG {
			continue
		}
		for _, k := range d.Keywords {
			if d.MetricByTerm[term] == metric {
				own = append(own, strings.Fields(k)...)
			} else {
				other = append(other, strings.Fields(k)...)
			}
		}
	}
	whole := func(w string, list []string) bool {
		return slices.ContainsFunc(list, func(c string) bool {
			sp := normalization.PhraseSpans(w, c)
			return len(sp) > 0 && sp[0][0] == 0 && sp[0][1] == len(w)
		})
	}
	covered := make([]bool, len(raw))
	cover := func(st, en int) {
		for i := max(st, 0); i < en && i < len(raw); i++ {
			covered[i] = true
		}
	}
	var types []string
	for _, e := range res.Entities {
		cover(e.Start, e.End)
		types = append(types, e.Type)
	}
	for _, m := range res.Ambiguous {
		cover(m.Start, m.End)
	}
	for _, sp := range in.Spans {
		switch sp.Kind {
		case contracts.ValueDate, contracts.ValuePeriod:
			cover(sp.Start, sp.End)
			if ws, we, ok := normalization.PeriodWordBefore(raw, sp.Start); ok {
				cover(ws, we)
			}
		case contracts.ValueTerm:
			if slices.Contains(gen[0].Terms, sp.Value.Text) || slices.Contains(types, sp.Value.Text) {
				cover(sp.Start, sp.End)
			}
		case contracts.ValueQuantity:
			if s.opt.QuantityFits != nil && s.opt.QuantityFits(metric, sp.Value) && (!strings.Contains(sp.Rule, "unit_from_term") || s.inRange(metric, sp.Value)) {
				cover(sp.Start, sp.End)
			}
		case contracts.ValueNumber:

			if s.inRange(metric, sp.Value) {
				cover(sp.Start, sp.End)
			}
		case contracts.ValueCode:
			cover(sp.Start, sp.End)
		}
	}
	for _, p := range s.opt.FocusMarkers {
		for _, sp := range normalization.PhraseSpans(raw, p) {
			cover(sp[0], sp[1])
		}
	}
	for _, c := range s.cuePhrases() {
		for _, sp := range normalization.PhraseSpans(raw, c) {
			cover(sp[0], sp[1])
		}
	}
	for _, r := range s.premiseRanges(in, res) {
		cover(r[0], r[1])
	}
	neutral := slices.Clone(s.opt.NeutralWords)
	for _, m := range s.opt.FocusMarkers {
		neutral = append(neutral, strings.Fields(m)...)
	}
	for _, p := range neutral {
		if whole(p, other) && !whole(p, own) {
			continue
		}
		for _, sp := range normalization.PhraseSpans(raw, p) {
			cover(sp[0], sp[1])
		}
	}
	meaning := false
	for i := 0; i < len(raw); {
		r, n := utf8.DecodeRuneInString(raw[i:])
		if covered[i] || !(unicode.IsLetter(r) || unicode.IsDigit(r)) {
			i += n
			continue
		}
		j := i
		for j < len(raw) && !covered[j] {
			rr, m := utf8.DecodeRuneInString(raw[j:])
			if !unicode.IsLetter(rr) && !unicode.IsDigit(rr) {
				break
			}
			j += m
		}

		if !slices.ContainsFunc(own, func(c string) bool {
			return slices.ContainsFunc(normalization.PhraseSpans(raw, c), func(sp [2]int) bool { return sp[0] == i && sp[1] == j })
		}) {
			return Def{}, false, fmt.Sprintf("chữ %s chưa được giải thích (không phải tên, mốc, lượng, thuật ngữ, cụm xác nhận, từ trung tính hay mảnh từ khoá của ý định riêng)", contracts.Quote(raw[i:j]))
		}
		meaning = true
		i = j
	}
	if !meaning {
		return gen[0], false, "câu không nêu nghĩa số liệu nào (không có mảnh từ khoá của ý định riêng)"
	}
	return gen[0], true, "mọi chữ còn lại được giải thích (tên, mốc, lượng, thuật ngữ, cụm xác nhận, mảnh từ khoá của ý định riêng)"
}
