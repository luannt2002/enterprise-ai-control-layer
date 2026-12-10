package intent

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"slices"
	"strings"
	"time"
)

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
