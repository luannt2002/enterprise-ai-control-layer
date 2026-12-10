package intent

import (
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"slices"
	"sort"
	"strings"
	"time"
)

func (s *Set) Classify(in contracts.NormalizedInput, res contracts.Resolution, now time.Time) Result {
	w := &Why{}
	r := s.classify(in, res, now, w)

	if (len(r.Ambiguous) > 0 || len(r.NeedTerm) > 0) && len(r.Candidates) == 0 {
		r.Candidates = aliasCandidates(res, w)
		if len(r.Candidates) > 0 {
			w.reason("câu hỏi lại vì hoà ý định hay thiếu thuật ngữ mà còn bí danh mơ hồ — mang cả ứng viên của bí danh (%s) để người hỏi trả lời một lượt (N1)", contracts.Brief(refKeys(r.Candidates), 6, "thực thể"))
		}
	}
	r.Why = *w
	return r
}

func aliasCandidates(res contracts.Resolution, w *Why) []contracts.EntityRef {
	var out []contracts.EntityRef
	for _, m := range res.Ambiguous {
		for _, c := range m.Candidates {
			if !slices.ContainsFunc(out, func(o contracts.EntityRef) bool { return o.ID == c.ID }) {
				out = append(out, c)
				w.addOrigin(Origin{ID: c.ID, From: OriginS3, Note: fmt.Sprintf("ứng viên của cụm mơ hồ %s", contracts.Quote(m.Mention))})
			}
		}
	}
	return out
}

func (s *Set) classify(in contracts.NormalizedInput, res contracts.Resolution, now time.Time, w *Why) Result {

	prem := s.premiseRanges(in, res)
	bg := s.backgroundRanges(in.Raw)
	rawBG := maskRanges(in.Raw, bg)
	text := maskRanges(rawBG, prem)
	textKeepBG := maskRanges(in.Raw, prem)
	for _, r := range bg {
		w.reason("đoạn mục đích %s nói vì sao người hỏi cần câu trả lời — chữ của nó không góp từ khoá chỉ số và không kích hoạt cụm báo nghĩa (S4BS-01)", contracts.Quote(in.Raw[r[0]:r[1]]))
	}
	for _, r := range prem {
		w.reason("mệnh đề ngữ cảnh %s nêu một con số và đứng trước mệnh đề hỏi — chữ của nó chỉ nguồn của con số, không quyết định ý định (bất biến (b))", contracts.Quote(in.Raw[r[0]:r[1]]))
	}
	ignore := s.ignored()
	counts, _, phrases := s.hitsBG(text, textKeepBG, ignore)
	if un := s.unsupportedIn(in, rawBG, res, prem, counts, w); len(un) > 0 {
		names := make([]string, len(un))
		for i, u := range un {
			names[i] = u.Name
		}
		w.reason("câu mang nghĩa hệ chưa hỗ trợ (%s) — hỏi lại và nói rõ nghĩa nào chưa hỗ trợ, kể các nghĩa số liệu có thể hỏi thay (D-OP-18 = c)", strings.Join(names, ", "))
		return Result{Unsupported: un, NeedMeaning: s.meaningOptions(), Mentioned: res.Entities, Candidates: aliasCandidates(res, w)}
	}
	if content := len(res.Entities)+len(res.Ambiguous) > 0 || len(in.Spans) > 0; content {
		for i, d := range s.defs {
			if d.Alone && counts[i] > 0 {
				counts[i] = 0
				w.reject("%s: từ khoá khớp nhưng câu còn nội dung khác (thực thể, con số hay thuật ngữ) nên không phải ý định thuần \"%s\"", d.Name, d.Label)
			}
		}
	}
	if fs, fe, ok := FocusClause(in.Raw, s.opt.FocusMarkers); ok {

		if focus, _, fp := keywordHits(s.hitDefs(), in.Raw[fs:fe], ignore); slices.ContainsFunc(focus, func(n int) bool { return n > 0 }) {
			counts, phrases = focus, fp
			w.reason("từ khoá lấy trong mệnh đề hỏi %s (mệnh đề chứa cụm xác nhận quyết định ý định, các mệnh đề trước là ngữ cảnh)", contracts.Quote(in.Raw[fs:fe]))
		}
	}
	if hits := hitsText(s.defs, counts, phrases); hits != "" {
		w.reason("từ khoá khớp (luật khớp dài nhất): %s", hits)
	} else {
		w.reason("không từ khoá ý định nào khớp (luật khớp dài nhất)")
	}
	implicit, other := s.implicitTerm(in, res)
	if implicit != "" {
		w.reason("thuật ngữ hiểu ngầm %s (câu nhắc thực thể mà không nói vật tư và không có đại lượng đo được nào khác — chính sách của pack)", implicit)
	}
	var matched, partial []Def
	for i, d := range s.defs {
		if counts[i] == 0 {
			continue
		}
		kw := quoteAll(phrases[i])
		switch {
		case hasTerm(d, in) || (implicit != "" && requires(d, implicit)):
			matched = append(matched, d)
			via := "không đòi thuật ngữ"
			switch {
			case len(d.Terms) > 0 && hasTerm(d, in):
				via = "câu có thuật ngữ " + strings.Join(d.Terms, "|")
			case len(d.Terms) > 0:
				via = "thuật ngữ hiểu ngầm " + implicit
			}
			w.reason("khớp đủ: %s (ưu tiên %d, từ khoá %s, %s)", d.Name, d.Priority, kw, via)
		case !d.Weak && !other:
			partial = append(partial, d)
			w.reject("%s: khớp một phần — từ khoá %s khớp nhưng câu thiếu thuật ngữ %s", d.Name, kw, strings.Join(d.Terms, "|"))
		case d.Weak:
			w.reject("%s: ý định yếu — chỉ có từ khoá chung chung (%s), thiếu thuật ngữ %s nên một mình không đủ", d.Name, kw, strings.Join(d.Terms, "|"))
		default:
			w.reject("%s: từ khoá %s khớp nhưng câu nói về đại lượng đo được khác nên không hỏi lại thuật ngữ %s", d.Name, kw, strings.Join(d.Terms, "|"))
		}
	}
	if len(matched) == 0 {
		if len(partial) > 0 || !s.scopeSignal(in, res, implicit) {
			if len(partial) > 0 {
				w.reason("không ý định nào khớp đủ — hỏi lại thuật ngữ cho %s (ưu tiên cao nhất trong các ý định khớp một phần)", strings.Join(topPriority(partial), ", "))
			} else {
				w.reason("không ý định nào khớp và câu không đủ tín hiệu thuộc phạm vi số liệu (cần cả thực thể lẫn thuật ngữ mà một ý định đòi, hoặc lượng cùng chiều đo kèm chữ của từ khoá chỉ số) — ngoài phạm vi")
			}
			return Result{NeedTerm: topPriority(partial)}
		}

		g, ok, why := s.generic(in, res, implicit)
		if !ok {
			cands := aliasCandidates(res, w)
			opts := s.meaningOptions()
			w.reason("có thực thể và thuật ngữ nhưng không từ khoá ý định nào khớp, và câu không trả lời được theo ý định chung (%s) — hỏi lại nghĩa số liệu: %s", why, strings.Join(opts, ", "))
			return Result{NeedMeaning: opts, Mentioned: res.Entities, Candidates: cands}
		}
		w.reason("không từ khoá nào khớp — trả lời theo ý định chung %s (D-OP-15 a2): %s", g.Name, why)
		matched = []Def{g}
	}

	var data, knowledge []Def
	for _, d := range matched {
		if contracts.RouteKind(d.Route) == contracts.RouteRAG {
			knowledge = append(knowledge, d)
		} else {
			data = append(data, d)
		}
	}
	if len(data) == 0 {
		return s.build(knowledge, text, in, res, now, implicit, w)
	}
	r := s.build(data, text, in, res, now, implicit, w)
	if len(knowledge) == 0 || len(r.Ambiguous) > 0 {
		return r
	}
	if def, _ := s.Def(r.Intent.Name); missingEntity(def, r.Intent) {

		if _, dated := firstPeriod(in); dated || len(in.InvalidDates) > 0 || (len(r.Unclear.Entities) > 0 && s.asksData(in.Raw)) {
			w.reject("%s (tri thức): khớp cùng nhưng bị bỏ — câu đã nêu mốc thời gian, ngày hỏng hay nhiều thực thể của một câu hỏi số liệu, hỏi lại phần số liệu thay vì chuyển sang câu hỏi quy trình", defNames(knowledge))
			return r
		}
		w.reject("%s: ý định số liệu bị bỏ — thiếu khe thực thể và câu không có dấu hiệu hỏi số liệu, coi là câu hỏi quy trình", r.Intent.Name)
		return s.build(knowledge, text, in, res, now, implicit, w)
	}
	k := s.build(knowledge, text, in, res, now, implicit, &Why{})
	if len(k.Ambiguous) == 0 {
		r.Knowledge = k.Intent.Name
		w.reason("ý định tri thức %s khớp cùng ý định số liệu — router ghép HYBRID nếu đủ khe", k.Intent.Name)
	} else {
		w.reject("%s (tri thức): khớp cùng nhưng hoà nhau nên không ghép HYBRID", defNames(knowledge))
	}
	return r
}

func (s *Set) asksData(text string) bool {
	markers := append(slices.Clone(s.opt.QuantityMarkers), s.opt.FocusMarkers...)
	if len(markers) == 0 {
		return true
	}
	if slices.ContainsFunc(markers, func(m string) bool { return normalization.ContainsPhrase(text, m) }) {
		return true
	}
	for _, clause := range clausesOf(text) {
		counts, _, _ := keywordHits(s.hitDefs(), clause, s.opt.IgnorePhrases)
		data, knowledge := 0, 0
		for i, d := range s.defs {
			switch contracts.RouteKind(d.Route) {
			case contracts.RouteRAG:
				knowledge += counts[i]
			case contracts.RouteClarification, contracts.RouteReject:
			default:
				data += counts[i]
			}
		}
		if data > 0 && knowledge == 0 {
			return true
		}
	}
	return false
}

func clausesOf(text string) []string {
	var out []string
	start := 0
	for i := 0; i < len(text); i++ {
		if strings.IndexByte(",;.?!", text[i]) >= 0 && (i+1 >= len(text) || text[i+1] == ' ' || text[i+1] == '\n') {
			out = append(out, text[start:i])
			start = i + 1
		}
	}
	return append(out, text[start:])
}

func missingEntity(d Def, it contracts.Intent) bool {
	for _, sd := range d.Slots {
		if sd.From != "entity" || !sd.Required {
			continue
		}
		for _, m := range it.Missing {
			if m == sd.Name {
				return true
			}
		}
	}
	return false
}

func (s *Set) build(matched []Def, text string, in contracts.NormalizedInput, res contracts.Resolution, now time.Time, implicit string, w *Why) Result {
	if r, ok := s.comparison(matched, text, in, res, now, implicit, w); ok {
		return r
	}

	matched = append([]Def(nil), matched...)
	sort.SliceStable(matched, func(i, j int) bool { return matched[i].Priority > matched[j].Priority })
	top := matched[0]
	var ambiguous []string
	for _, d := range matched[1:] {
		if d.Priority == top.Priority {
			ambiguous = append(ambiguous, d.Name)
		} else {
			w.reject("%s: khớp đủ nhưng bị loại — ưu tiên %d thấp hơn %s (%d)", d.Name, d.Priority, top.Name, top.Priority)
		}
	}
	if len(ambiguous) > 0 {
		w.reason("hoà: %s cùng ưu tiên %d — số cụm từ khoá khớp không phải tín hiệu nghĩa nên không phân xử thay người hỏi, hỏi lại", strings.Join(append([]string{top.Name}, ambiguous...), ", "), top.Priority)
		return Result{Ambiguous: append([]string{top.Name}, ambiguous...)}
	}
	if len(matched) == 1 {
		w.reason("chọn %s: ý định duy nhất khớp đủ", top.Name)
	} else {
		w.reason("chọn %s: ưu tiên cao nhất (%d)", top.Name, top.Priority)
	}
	return s.fill(top, in, res, now, implicit, w)
}

func (s *Set) comparison(matched []Def, text string, in contracts.NormalizedInput, res contracts.Resolution, now time.Time, implicit string, w *Why) (Result, bool) {
	cs, ce, ok := s.comparisonScope(text)
	if !ok {
		return Result{}, false
	}
	counts, firsts, _ := keywordHits(s.hitDefs(), text[cs:ce], s.ignored())
	var named, derived []Def
	metrics, first := map[string]string{}, map[string]int{}
	for i, d := range s.defs {
		if counts[i] == 0 || !slices.ContainsFunc(matched, func(m Def) bool { return m.Name == d.Name }) {
			continue
		}
		first[d.Name] = firsts[i]
		switch m, _ := metricOf(d, in, implicit); {
		case d.Derived != "":
			derived = append(derived, d)
		case !d.Weak && contracts.RouteKind(d.Route) == contracts.RouteSQLQuery && m != "":
			named, metrics[d.Name] = append(named, d), m
		}
	}
	if len(named) == 0 {
		return Result{}, false
	}
	distinct := map[string]bool{}
	for _, d := range named {
		distinct[metrics[d.Name]] = true
	}
	if len(derived) > 0 {
		if s.opt.DerivedOperands == nil {
			return Result{}, false
		}
		inside := true
		for m := range distinct {
			inside = inside && slices.ContainsFunc(derived, func(d Def) bool {
				l, r, ok := s.opt.DerivedOperands(d.Derived)
				return ok && (m == l || m == r)
			})
		}
		if inside {
			return Result{}, false
		}
	}
	if len(named) == 2 && len(distinct) == 2 {
		left, right := named[0], named[1]
		if first[right.Name] < first[left.Name] {
			left, right = right, left
		}
		r := s.fill(left, in, res, now, implicit, w)
		r.Intent.Slots["compare_metric"] = contracts.Slot{Name: "compare_metric", Text: metrics[right.Name]}
		r.Intent.Rule += "+compare:" + right.Name
		r.Compare = right.Name
		w.reason("câu so sánh: %s so với %s (hai chỉ số khác nhau trong cùng mệnh đề kèm dấu hiệu so sánh) — phép tính hiệu theo thứ tự nhắc, không phải câu mơ hồ", left.Name, right.Name)
		for _, d := range matched {
			if d.Name != left.Name && d.Name != right.Name {
				w.reject("%s: khớp đủ nhưng không phải vế của phép so sánh %s so với %s", d.Name, left.Name, right.Name)
			}
		}
		return r, true
	}
	if len(derived) == 0 && len(distinct) < 3 {
		return Result{}, false
	}
	var names []string
	for _, d := range slices.Concat(derived, named) {
		names = append(names, d.Name)
	}
	w.reason("câu có dấu hiệu so sánh nhưng các chỉ số nêu (%s) không thành đúng một cặp hai chỉ số khác nhau — không chọn cặp thay người hỏi, hỏi lại", strings.Join(names, ", "))
	return Result{Ambiguous: names}, true
}

func (s *Set) comparisonScope(text string) (start, end int, ok bool) {
	counts, _, _ := keywordHits(s.hitDefs(), text, s.ignored())
	for i, d := range s.defs {
		if d.Derived != "" && counts[i] > 0 {
			return 0, len(text), true
		}
	}
	for _, c := range clauseSpans(text) {
		if s.comparing(text[c[0]:c[1]]) {
			return c[0], c[1], true
		}
	}
	return 0, 0, false
}

func (s *Set) ignored() []string {
	return append(slices.Clone(s.opt.IgnorePhrases), s.cuePhrases()...)
}

func (s *Set) comparing(text string) bool {
	return slices.ContainsFunc(s.opt.ComparisonMarkers, func(m string) bool { return normalization.ContainsPhrase(text, m) })
}

func metricOf(d Def, in contracts.NormalizedInput, implicit string) (metric, rule string) {
	for _, sp := range in.SpansOf(contracts.ValueTerm) {
		if m, ok := d.MetricByTerm[sp.Value.Text]; ok {
			return m, ""
		}
	}
	if implicit != "" {
		if m, ok := d.MetricByTerm[implicit]; ok {
			return m, "+default_term:" + implicit
		}
	}
	return "", ""
}

func (s *Set) fill(top Def, in contracts.NormalizedInput, res contracts.Resolution, now time.Time, implicit string, w *Why) Result {
	it := contracts.Intent{Name: top.Name, Confidence: 1, Slots: map[string]contracts.Slot{}, Rule: "intent:rules"}
	var candidates []contracts.EntityRef
	var unclear Unclear
	clashSlot, clashMentioned := "", 0
	for _, sd := range top.Slots {
		switch sd.From {
		case "entity":

			for _, a := range res.Ambiguous {
				for _, c := range a.Candidates {
					if hasType(sd.Types, c.Type) {
						candidates = append(candidates, c)
					}
				}
			}
			if clash, mentioned := clashing(res, sd.Types); len(clash) > 0 {

				it.Missing = append(it.Missing, sd.Name)
				unclear.Entities = append(unclear.Entities, clash...)
				clashSlot, clashMentioned = sd.Name, len(mentioned)
				w.reason("khe %s thiếu: câu nêu %d thực thể khác nhau cùng loại (%s) cho khe chỉ nhận một — không lấy thực thể nhắc đầu", sd.Name, len(mentioned), contracts.Brief(refKeys(mentioned), 6, "thực thể"))
				if dropped := slices.DeleteFunc(slices.Clone(mentioned), func(e contracts.EntityRef) bool {
					return slices.ContainsFunc(clash, func(c contracts.EntityRef) bool { return c.ID == e.ID })
				}); len(dropped) > 0 {
					w.reason("hỏi lại chỉ liệt kê ứng viên của bí danh mơ hồ (%s): thực thể rõ %s chỉ góp vào việc đếm chủ thể, không phải thứ người hỏi cần chọn (D-OP-11 = b)", contracts.Brief(refKeys(clash), 6, "thực thể"), contracts.Brief(refKeys(dropped), 6, "thực thể"))
				}
				continue
			}
			if e, ok := firstOfTypes(res.Entities, sd.Types); ok {
				ref := e
				it.Slots[sd.Name] = contracts.Slot{Name: sd.Name, Entity: &ref}
				w.reason("khe %s ← %s (thực thể rõ đầu tiên đúng loại)", sd.Name, e.Key)
				continue
			}
			if sd.Required {
				it.Missing = append(it.Missing, sd.Name)
				w.reason("khe %s thiếu: không có thực thể rõ đúng loại (%s)%s", sd.Name, orAny(sd.Types), s.ambiguousHint(res))
			}
		case "period":
			ps := distinctPeriods(in)
			if len(ps) > 1 || len(in.InvalidDates) > 0 {

				it.Missing = append(it.Missing, sd.Name)
				if len(ps) > 1 {
					unclear.Periods = ps
				}
				unclear.Invalid = in.InvalidDates
				w.reason("khe %s thiếu: câu nêu %d mốc thời gian khác nhau và %d ngày hỏng — không lấy mốc nhắc đầu, không rơi về ngày mặc định", sd.Name, len(ps), len(in.InvalidDates))
				continue
			}
			if len(ps) == 1 {
				v := ps[0].Value
				it.Slots[sd.Name] = contracts.Slot{Name: sd.Name, Value: &v, Text: ps[0].Raw}

				w.reason("khe %s ← %s (mốc %s trong câu)", sd.Name, contracts.Quote(v.Text), contracts.Quote(ps[0].Raw))
				continue
			}
			if v, ok := defaultPeriod(sd.Default, now); ok {
				it.Slots[sd.Name] = contracts.Slot{Name: sd.Name, Value: &v, Text: sd.Default}
				w.reason("khe %s ← %s (câu không nêu mốc: mặc định %s của pack)", sd.Name, v.Text, sd.Default)
				continue
			}
			if sd.Required {
				it.Missing = append(it.Missing, sd.Name)
				w.reason("khe %s thiếu: câu không nêu mốc và pack không có mặc định", sd.Name)
			}
		}
	}

	if m, rule := metricOf(top, in, implicit); m != "" {
		it.Slots["metric"] = contracts.Slot{Name: "metric", Text: m}
		it.Rule += rule
		w.reason("chỉ số %s (theo thuật ngữ %s của ý định %s)", m, termFor(top, in, implicit), top.Name)
	}
	if top.Derived != "" {
		it.Slots["metric"] = contracts.Slot{Name: "metric", Text: top.Derived}
		w.reason("chỉ số dẫn xuất %s (ý định %s khai)", top.Derived, top.Name)
	}
	if len(top.MetricByTerm) > 0 || top.Derived != "" {
		if _, ok := it.Slots["metric"]; !ok {
			it.Missing = append(it.Missing, "metric")
			w.reason("chỉ số thiếu: ý định %s chọn chỉ số theo thuật ngữ mà câu không có thuật ngữ nào trong %s", top.Name, mapKeys(top.MetricByTerm))
		}
	}
	if len(unclear.Entities) > 0 {
		candidates = nil
	}
	w.Origins = originsOf(res, candidates, unclear.Entities, clashSlot, clashMentioned)
	w.reason("luật %s", it.Rule)
	return Result{Intent: it, Candidates: candidates, Unclear: unclear}
}
