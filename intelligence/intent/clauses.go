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

func (s *Set) hasFigure(in contracts.NormalizedInput, res contracts.Resolution, start, end int) bool {
	labels := s.opt.Labels
	if labels == nil {
		labels = new(normalization.Engine).LabelContext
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

func (s *Set) inRange(metric string, v contracts.Value) bool {
	return s.opt.ValueInRange == nil || s.opt.ValueInRange(metric, v)
}

func (s *Set) UnsupportedCue(text string) bool {
	return slices.ContainsFunc(s.cuePhrases(), func(c string) bool { return normalization.ContainsPhrase(text, c) })
}

func (s *Set) cuePhrases() []string {
	var out []string
	for _, u := range s.opt.Unsupported {
		out = append(out, u.Cues...)
		out = append(out, u.WeakCues...)
	}
	return out
}

func (s *Set) unsupportedIn(in contracts.NormalizedInput, rawBG string, res contracts.Resolution, prem [][2]int, counts []int, w *Why) []Unsupported {
	if len(s.opt.Unsupported) == 0 || len(res.Entities)+len(res.Ambiguous) == 0 {
		return nil
	}
	for i, d := range s.defs {
		if counts[i] > 0 && contracts.RouteKind(d.Route) == contracts.RouteRAG {
			return nil
		}
	}
	qStart := 0
	if len(prem) > 0 {
		qStart = prem[len(prem)-1][1]
	}

	measured := s.volumeFigureIn(in, qStart, len(in.Raw))
	clauses := clauseSpans(in.Raw)
	var out []Unsupported
	markers := slices.Concat(s.opt.FocusMarkers, s.opt.QuantityMarkers)

	metricAsk := slices.ContainsFunc(in.SpansOf(contracts.ValueTerm), func(sp contracts.Span) bool {
		return slices.ContainsFunc(s.defs, func(d Def) bool { return slices.Contains(d.Terms, sp.Value.Text) })
	})
	for i, d := range s.defs {
		if r := contracts.RouteKind(d.Route); counts[i] > 0 && (r == contracts.RouteSQLQuery || r == contracts.RouteCalculation) {
			metricAsk = true
		}
	}
	for _, u := range s.opt.Unsupported {
		why := ""
		for ci, c := range clauses {
			ct := rawBG[c[0]:c[1]]
			at := firstSpan(ct, u.Cues)
			if at < 0 && metricAsk && s.asking(ct) {
				at = firstSpan(ct, u.WeakCues)
			}
			if at < 0 {
				continue
			}

			others := slices.ContainsFunc(clauses, func(n [2]int) bool { return n != c && s.consequent(in, res, rawBG, n[0], n[1]) })
			if s.denied(in, res, rawBG, c, at) || s.conditional(ct, at, others) {
				w.reason("cụm báo nghĩa %s ở mệnh đề %s bị bỏ qua: mệnh đề nói không cần / để sau, phủ định hay nêu điều kiện (S4BS-05)", u.Name, contracts.Quote(ct))
				continue
			}
			if u.NeedsValue {

				askedAt := func(j int) bool {
					cj := rawBG[clauses[j][0]:clauses[j][1]]
					if j != ci {
						if s.asking(cj) {
							return true
						}
					} else if s.askedCue(in, res, ct, c[0], at) {
						return true
					}
					next := ""
					if j+1 < len(clauses) {
						next = rawBG[clauses[j+1][0]:clauses[j+1][1]]
					}
					return strings.TrimSpace(next) != "" && s.onlyMarkers(next, markers)
				}
				if askedAt(ci) {
					continue
				}

				figure := s.hasFigure(in, res, c[0], c[1])
				for _, nj := range []int{ci + 1, ci - 1} {
					figure = figure || nj >= 0 && nj < len(clauses) && s.hasFigure(in, res, clauses[nj][0], clauses[nj][1]) && !askedAt(nj)
				}
				if figure {
					if slices.Contains(prem, c) && len(strings.Fields(ct[:at])) > 1 {
						continue
					}
				} else if !s.attachedRequest(clauses, ci, rawBG) {
					continue
				}
			}
			why = fmt.Sprintf("cụm báo nghĩa ở mệnh đề %s", contracts.Quote(ct))
			break
		}

		if why == "" && slices.ContainsFunc(u.Signals, func(sig string) bool {
			kind, _, _ := strings.Cut(sig, ":")
			return sig != SignalStatedValue && (kind != "span" || !measured) && s.signalHit(sig, in, qStart, len(in.Raw))
		}) {
			why = "tín hiệu cấu trúc ở phần quyết định của câu"
		}
		if why != "" {
			w.reason("nghĩa chưa hỗ trợ %s: %s", u.Name, why)
			out = append(out, u)
		}
	}

	if len(out) == 0 && s.statedValue(in, res) {
		for _, u := range s.opt.Unsupported {
			if slices.Contains(u.Signals, SignalStatedValue) {
				w.reason("nghĩa chưa hỗ trợ %s: câu nêu một giá trị (thực thể + con số có đơn vị) mà không có dấu hiệu hỏi hay xác nhận (cụm hỏi, \"?\", đuôi \"… không\") — là lệnh ghi bất kể động từ (D-OP-18 = c)", u.Name)
				out = append(out, u)
				break
			}
		}
	}
	return out
}

func (s *Set) statedValue(in contracts.NormalizedInput, res contracts.Resolution) bool {
	return s.statedFigure(in, res, 0, len(in.Raw)) && !s.questioned(maskRanges(in.Raw, nameRanges(res)))
}

func (s *Set) statedFigure(in contracts.NormalizedInput, res contracts.Resolution, start, end int) bool {
	inName := func(sp contracts.Span) bool {
		return slices.ContainsFunc(res.Entities, func(e contracts.EntityRef) bool { return e.Start <= sp.Start && sp.End <= e.End }) ||
			slices.ContainsFunc(res.Ambiguous, func(m contracts.AmbiguousMention) bool { return m.Start <= sp.Start && sp.End <= m.End })
	}
	return slices.ContainsFunc(in.SpansOf(contracts.ValueQuantity), func(sp contracts.Span) bool {
		return sp.Start >= start && sp.End <= end && !inName(sp) && s.fitsAnyMetric(sp.Value)
	})
}

func (s *Set) fitsAnyMetric(v contracts.Value) bool {
	return s.opt.QuantityFits != nil && slices.ContainsFunc(s.defs, func(d Def) bool {
		for _, m := range d.MetricByTerm {
			if s.opt.QuantityFits(m, v) {
				return true
			}
		}
		return false
	})
}

func (s *Set) questioned(raw string) bool {
	if s.asking(raw) || strings.Contains(raw, "?") {
		return true
	}
	end := s.contentEnd(raw)
	return slices.ContainsFunc(s.opt.NegationMarkers, func(m string) bool {
		sp := normalization.PhraseSpans(raw, m)
		return len(sp) > 0 && sp[len(sp)-1][1] == end
	})
}

func (s *Set) askedCue(in contracts.NormalizedInput, res contracts.Resolution, ct string, start, at int) bool {
	cut := len(ct)
	if k := firstSpan(ct[at:], s.opt.ConditionCloseMarkers); k >= 0 {
		cut = at + k
	}
	source := s.hasSourceName(ct[:at])
	head := len(strings.Fields(ct[:at])) <= 1 && !source
	return s.confirming(ct) || s.asking(ct[cut:]) && !head ||
		s.asking(ct[:cut]) && (source || !s.statedFigure(in, res, start, start+len(ct)))
}

func (s *Set) attachedRequest(clauses [][2]int, ci int, rawBG string) bool {
	ct := rawBG[clauses[ci][0]:clauses[ci][1]]
	if s.hasSourceName(ct) {
		return false
	}
	for j := 0; j < ci; j++ {
		if s.asking(rawBG[clauses[j][0]:clauses[j][1]]) {
			return true
		}
	}
	return false
}

const SignalStatedValue = "stated_value"

func firstSpan(text string, phrases []string) int {
	at := -1
	for _, sp := range spansOf(text, phrases) {
		if at < 0 || sp[0] < at {
			at = sp[0]
		}
	}
	return at
}

func (s *Set) contentEnd(text string) int {
	notWord := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	end := len(strings.TrimRightFunc(text, notWord))
	for end > 0 {
		j := end
		for j > 0 {
			r, n := utf8.DecodeLastRuneInString(text[:j])
			if notWord(r) && !unicode.Is(unicode.Mn, r) {
				break
			}
			j -= n
		}
		if w := text[j:end]; w == "" || !s.isNeutral(w) {
			break
		}
		end = len(strings.TrimRightFunc(text[:j], notWord))
	}
	return end
}

func (s *Set) denied(in contracts.NormalizedInput, res contracts.Resolution, rawBG string, c [2]int, at int) bool {
	clause := rawBG[c[0]:c[1]]
	masked := maskRanges(clause, spansOf(clause, slices.Concat(s.opt.FocusMarkers, s.opt.QuantityMarkers)))
	end := s.contentEnd(masked)
	marks := spansOf(in.Raw[c[0]:c[1]], s.opt.DismissMarkers)
	for _, sp := range spansOf(masked, s.opt.NegationMarkers) {
		if sp[1] < end {
			marks = append(marks, sp)
		}
	}
	return slices.ContainsFunc(marks, func(m [2]int) bool {
		if m[1] <= at {
			return strings.TrimSpace(clause[m[1]:at]) == ""
		}
		return !s.dataIn(in, res, rawBG, c[0]+at, c[1])
	})
}
