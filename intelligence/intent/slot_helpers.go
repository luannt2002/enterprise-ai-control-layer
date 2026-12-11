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

func (s *Set) hitsBG(masked, keep string, ignore []string) (counts, first []int, phrases [][]string) {
	counts, first, phrases = keywordHits(s.hitDefs(), masked, ignore)
	if masked == keep {
		return counts, first, phrases
	}
	kc, kf, kp := keywordHits(s.hitDefs(), keep, ignore)
	for i, d := range s.defs {
		if r := contracts.RouteKind(d.Route); r != contracts.RouteSQLQuery && r != contracts.RouteCalculation {
			counts[i], first[i], phrases[i] = kc[i], kf[i], kp[i]
		}
	}
	return counts, first, phrases
}

func keywordHits(defs []Def, text string, ignore []string) (counts, first []int, phrases [][]string) {
	type hit struct{ def, start, end int }
	var all []hit
	for i, d := range defs {
		for _, k := range d.Keywords {
			for _, sp := range normalization.PhraseSpans(text, k) {
				all = append(all, hit{i, sp[0], sp[1]})
			}
		}
	}
	for _, p := range ignore {
		for _, sp := range normalization.PhraseSpans(text, p) {
			all = append(all, hit{-1, sp[0], sp[1]})
		}
	}
	counts, first, phrases = make([]int, len(defs)), make([]int, len(defs)), make([][]string, len(defs))
	for i := range first {
		first[i] = len(text)
	}
	for _, h := range all {
		if h.def < 0 {
			continue
		}
		covered := false
		for _, o := range all {
			if o.start <= h.start && h.end <= o.end && o.end-o.start > h.end-h.start {
				covered = true
				break
			}
		}
		if !covered {
			counts[h.def]++
			first[h.def] = min(first[h.def], h.start)
			phrases[h.def] = append(phrases[h.def], text[h.start:h.end])
		}
	}
	return counts, first, phrases
}

func hitsText(defs []Def, counts []int, phrases [][]string) string {
	var out []string
	for i, d := range defs {
		if counts[i] > 0 {
			out = append(out, fmt.Sprintf("%s [%s]", d.Name, quoteAll(phrases[i])))
		}
	}
	return strings.Join(out, " · ")
}

func quoteAll(phrases []string) string {
	quoted := make([]string, len(phrases))
	for i, p := range phrases {
		quoted[i] = contracts.Quote(p)
	}
	return strings.Join(quoted, ", ")
}

func defNames(defs []Def) string {
	names := make([]string, len(defs))
	for i, d := range defs {
		names[i] = d.Name
	}
	return strings.Join(names, ", ")
}

func refKeys(refs []contracts.EntityRef) []string {
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = r.Key
	}
	return out
}

func orAny(types []string) string {
	if len(types) == 0 {
		return "mọi loại"
	}
	return strings.Join(types, "|")
}

func (s *Set) ambiguousHint(res contracts.Resolution) string {
	if len(res.Ambiguous) == 0 {
		return ""
	}
	var ms []string
	for _, m := range res.Ambiguous {
		ms = append(ms, contracts.Quote(m.Mention))
	}
	by := "phạm vi dữ liệu của người hỏi"
	if s.opt.NarrowParentLabel != "" {
		by = s.opt.NarrowParentLabel + " đã nêu hay " + by
	}
	return " — có cụm mơ hồ " + strings.Join(ms, ", ") + " (router có thể gỡ ở S5 bằng " + by + ")"
}

func termFor(d Def, in contracts.NormalizedInput, implicit string) string {
	for _, sp := range in.SpansOf(contracts.ValueTerm) {
		if _, ok := d.MetricByTerm[sp.Value.Text]; ok {
			return sp.Value.Text
		}
	}
	return implicit + " (hiểu ngầm)"
}

func mapKeys(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, "|")
}

func originsOf(res contracts.Resolution, cands, clash []contracts.EntityRef, clashSlot string, mentioned int) []Origin {
	mentionOf := func(id string) string {
		for _, m := range res.Ambiguous {
			for _, c := range m.Candidates {
				if c.ID == id {
					return m.Mention
				}
			}
		}
		return ""
	}

	var w Why
	for _, c := range cands {
		if !slices.ContainsFunc(w.Origins, func(o Origin) bool { return o.ID == c.ID }) {
			w.addOrigin(Origin{ID: c.ID, From: OriginS3, Note: fmt.Sprintf("ứng viên của cụm mơ hồ %s", contracts.Quote(mentionOf(c.ID)))})
		}
	}
	for _, e := range clash {
		why := fmt.Sprintf("khe %s chỉ nhận một thực thể mà câu nêu %d", clashSlot, mentioned)
		if slices.ContainsFunc(res.Entities, func(r contracts.EntityRef) bool { return r.ID == e.ID }) {
			w.addOrigin(Origin{ID: e.ID, From: OriginS4, Note: fmt.Sprintf("thực thể rõ %s ở S3, S4 gộp vào danh sách vì %s", contracts.Quote(e.Mention), why)})
		} else if !slices.ContainsFunc(w.Origins, func(o Origin) bool { return o.ID == e.ID }) {
			w.addOrigin(Origin{ID: e.ID, From: OriginS3, Note: fmt.Sprintf("ứng viên của cụm mơ hồ %s, S4 giữ trong danh sách vì %s", contracts.Quote(mentionOf(e.ID)), why)})
		}
	}
	return w.Origins
}

func (s *Set) implicitTerm(in contracts.NormalizedInput, res contracts.Resolution) (implicit string, other bool) {
	explicit := false
	for _, sp := range in.SpansOf(contracts.ValueTerm) {
		t := sp.Value.Text
		isDefault := false
		for _, d := range s.opt.DefaultTerms {
			isDefault = isDefault || t == d
		}
		explicit = explicit || isDefault
		if !isDefault && s.opt.Measurable != nil && s.opt.Measurable(t) {
			other = true
		}
	}
	if len(s.opt.DefaultTerms) == 0 || explicit || other || len(res.Entities)+len(res.Ambiguous) == 0 {
		return "", other
	}
	return s.opt.DefaultTerms[0], false
}

func requires(d Def, term string) bool {
	for _, t := range d.Terms {
		if t == term {
			return true
		}
	}
	return false
}

func hasTerm(d Def, in contracts.NormalizedInput) bool {
	if len(d.Terms) == 0 {
		return true
	}
	for _, sp := range in.SpansOf(contracts.ValueTerm) {
		for _, t := range d.Terms {
			if sp.Value.Text == t {
				return true
			}
		}
	}
	return false
}

func firstOfTypes(es []contracts.EntityRef, types []string) (contracts.EntityRef, bool) {
	for _, e := range es {
		if hasType(types, e.Type) {
			return e, true
		}
	}
	return contracts.EntityRef{}, false
}

func clashing(res contracts.Resolution, types []string) (list, mentioned []contracts.EntityRef) {
	var uniq []contracts.EntityRef
	count, seen := map[string]int{}, map[string]bool{}
	viable := map[string]bool{}
	for _, e := range res.Entities {
		if hasType(types, e.Type) && !seen[e.ID] {
			seen[e.ID] = true
			uniq = append(uniq, e)
			count[e.Type]++
		}
	}
	for _, m := range res.Ambiguous {
		if m.Type == "" || !hasType(types, m.Type) || slices.ContainsFunc(m.Candidates, func(c contracts.EntityRef) bool { return seen[c.ID] }) {
			continue
		}
		count[m.Type]++
		for _, c := range m.Candidates {
			viable[c.ID] = true
			if !seen[c.ID] {
				seen[c.ID] = true
				uniq = append(uniq, c)
			}
		}
	}
	var out []contracts.EntityRef
	for _, e := range uniq {
		if count[e.Type] > 1 {
			out = append(out, e)
		}
	}
	mentioned = slices.Clone(out)
	if slices.ContainsFunc(out, func(e contracts.EntityRef) bool { return viable[e.ID] }) {
		out = slices.DeleteFunc(out, func(e contracts.EntityRef) bool { return !viable[e.ID] })
	}
	return out, mentioned
}

func distinctPeriods(in contracts.NormalizedInput) []contracts.Span {
	var out []contracts.Span
	for _, sp := range in.SpansOf(contracts.ValuePeriod, contracts.ValueDate) {
		if !slices.ContainsFunc(out, func(o contracts.Span) bool { return o.Value.Text == sp.Value.Text }) {
			out = append(out, sp)
		}
	}
	var kept []contracts.Span
	for _, a := range out {
		enclosing := slices.ContainsFunc(out, func(b contracts.Span) bool {
			return b.Value.Text != a.Value.Text && covers(a.Value.Text, b.Value.Text) && adjacent(in.Raw, a, b)
		})
		if !enclosing {
			kept = append(kept, a)
		}
	}
	return kept
}

var nestingWordSet = map[string]struct{}{
	"trong": {},
	"thuoc": {},
	"cua":   {},
	"vao":   {},
}

func covers(outer, inner string) bool {
	of, ot, _ := strings.Cut(outer, "/")
	if ot == "" {
		ot = of
	}
	inf, it, _ := strings.Cut(inner, "/")
	if it == "" {
		it = inf
	}
	return of <= inf && it <= ot
}

func adjacent(raw string, a, b contracts.Span) bool {
	if b.Start < a.Start {
		a, b = b, a
	}
	if a.End < 0 || a.End > b.Start || b.Start > len(raw) {
		return false
	}
	gap := strings.TrimSpace(raw[a.End:b.Start])
	if gap == "" {
		return true
	}
	_, ok := nestingWordSet[normalization.Fold(gap)]
	return ok
}

func hasType(types []string, t string) bool {
	if len(types) == 0 {
		return true
	}
	for _, x := range types {
		if x == t {
			return true
		}
	}
	return false
}

func firstPeriod(in contracts.NormalizedInput) (contracts.Span, bool) {
	sp := in.SpansOf(contracts.ValuePeriod, contracts.ValueDate)
	if len(sp) == 0 {
		return contracts.Span{}, false
	}
	return sp[0], true
}

func defaultPeriod(def string, now time.Time) (contracts.Value, bool) {
	d := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch def {
	case "today":
		return contracts.Value{Kind: contracts.ValueDate, Text: d.Format("2006-01-02")}, true
	case "this_month":
		from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		to := from.AddDate(0, 1, -1)
		return contracts.Value{Kind: contracts.ValuePeriod, Text: from.Format("2006-01-02") + "/" + to.Format("2006-01-02")}, true
	}
	return contracts.Value{}, false
}
