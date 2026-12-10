package pipeline

import (
	"context"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func (a *Ask) claimedValue(in contracts.NormalizedInput, names []mention, metric string) (contracts.Value, bool) {
	def, ok := a.RT.Metrics.Metric(metric)
	if !a.confirming(in.Raw) || !ok {
		return contracts.Value{}, false
	}
	cs := a.claimNumbers(in, names, def)
	if vals := cs.values; len(vals) != 1 || len(cs.doubts) > 0 || len(cs.groups) > 0 {
		return contracts.Value{}, false
	}
	return cs.values[0], true
}

func (a *Ask) confirming(text string) bool {
	for _, m := range a.RT.ConfirmMarkers {
		if normalization.ContainsPhrase(text, m) {
			return true
		}
	}
	return false
}

func (a *Ask) inMetricUnit(v contracts.Value, def sourceoftruth.MetricDef) (contracts.Value, bool) {
	if v.Kind == contracts.ValueNumber || v.Unit == "" {
		v.Kind, v.Unit = contracts.ValueQuantity, def.Unit
	}
	if v.Unit != def.Unit {
		cv, err := a.RT.Normalizer.Convert(v, def.Unit)
		if err != nil {
			return contracts.Value{}, false
		}
		v = cv
	}
	return v, true
}

func (a *Ask) confirmClaims(plan contracts.RoutePlan, in contracts.NormalizedInput, names []mention) claimSet {
	switch plan.Route {
	case contracts.RouteSQLQuery, contracts.RouteCalculation, contracts.RouteHybrid:
	default:
		return claimSet{}
	}
	it := plan.Intent
	def, ok := a.RT.Metrics.Metric(it.Slots["metric"].Text)
	if !ok || it.Slots["compare_metric"].Text != "" || !a.confirming(in.Raw) {
		return claimSet{}
	}
	return a.claimNumbers(in, names, def)
}

type mention struct {
	start, end int
	ids        []string
}

func mentionsOf(res contracts.Resolution) []mention {
	var out []mention
	for _, e := range res.Entities {
		out = append(out, mention{start: e.Start, end: e.End, ids: []string{e.ID}})
	}
	for _, m := range res.Ambiguous {
		ids := make([]string, 0, len(m.Candidates))
		for _, c := range m.Candidates {
			ids = append(ids, c.ID)
		}
		out = append(out, mention{start: m.Start, end: m.End, ids: ids})
	}
	return out
}

type claimCand struct {
	start, end int
	orig       contracts.Value
	v          contracts.Value

	explicit bool

	formatted bool
}

type claimSet struct {
	values []contracts.Value

	doubts []string

	groups []string
}

func (a *Ask) claimNumbers(in contracts.NormalizedInput, names []mention, def sourceoftruth.MetricDef) claimSet {
	var cs claimSet
	periods := readPeriods(in)
	var cands []claimCand
	skip := 0
	labelEnd := -1

	var unsure [][2]int
	for i, sp := range in.Spans {
		if skip > 0 {
			skip--
			continue
		}
		if sp.Kind != contracts.ValueQuantity && sp.Kind != contracts.ValueNumber {
			continue
		}
		if slices.ContainsFunc(names, func(m mention) bool { return normalization.GroupSplitsName(sp, m.start, m.end) }) {

			if _, ok := a.inMetricUnit(sp.Value, def); ok {
				unsure = append(unsure, [2]int{sp.Start, sp.End})
			}
			continue
		}
		if slices.ContainsFunc(names, func(m mention) bool { return sp.Start < m.end && sp.End > m.start }) {
			continue
		}
		if text, n := a.RT.Normalizer.DashDateAt(in.Raw, in.Spans, i); n > 1 {

			if !slices.Contains(cs.doubts, text) {
				cs.doubts = append(cs.doubts, text)
			}
			skip = n - 1
			continue
		}
		v, ok := a.inMetricUnit(sp.Value, def)
		if !ok {
			continue
		}
		if normalization.UncertainGroup(sp) {
			unsure = append(unsure, [2]int{sp.Start, sp.End})
		}
		explicit := sp.Kind == contracts.ValueQuantity && !strings.Contains(sp.Rule, "unit_from_term")
		if explicit && rateAfter(in.Raw, sp.End) {
			explicit = false
		}
		formatted := !explicit && strings.ContainsFunc(sp.Raw, func(r rune) bool { return unicode.IsLetter(r) || r == '.' || r == ',' })
		if !explicit && !formatted {

			if q, ok := normalization.PeriodQualifier(in.Raw, sp.Start, sp.End); ok && !(q.Kind == normalization.QualifierSpan && inReadPeriod(in, q.Word)) {
				if !qualifierHolds(q, periods) && !slices.Contains(cs.doubts, q.Raw) {
					cs.doubts = append(cs.doubts, q.Raw)
				}
				continue
			}
			if a.RT.Normalizer.LabelContext(in.Raw, sp.Start, sp.End) || dashTail(in.Raw, labelEnd, sp.Start) {
				labelEnd = sp.End
				continue
			}
		}
		cands = append(cands, claimCand{start: sp.Start, end: sp.End, orig: sp.Value, v: v, explicit: explicit, formatted: formatted})
	}
	a.joinClaims(in, def, cands)
	lo, hi := 0, len(in.Raw)
	if fs, fe, focus := intent.FocusClause(in.Raw, a.RT.ConfirmMarkers); focus {
		lo, hi = fs, fe
		for lo > 0 && contrastLeading(in.Raw[lo:hi]) {
			lo = prevClauseStart(in.Raw, lo)
		}
		if !slices.ContainsFunc(cands, func(c claimCand) bool { return c.start >= lo && c.start < hi }) {
			lo = sentenceStart(in.Raw, fs)
		}
	}
	for _, u := range unsure {
		if raw := in.Raw[u[0]:u[1]]; u[0] >= lo && !slices.Contains(cs.groups, raw) {
			cs.groups = append(cs.groups, raw)
		}
	}
	var primary, trailing []claimCand
	for _, c := range cands {
		switch {
		case c.start < lo:
		case c.start < hi:
			primary = append(primary, c)
		default:
			trailing = append(trailing, c)
		}
	}

	var out []contracts.Value
	add := func(c claimCand) {
		if !slices.ContainsFunc(out, func(o contracts.Value) bool { n, err := decimal.Cmp(o.Number, c.v.Number); return err == nil && n == 0 }) {
			out = append(out, c.v)
		}
	}
	for _, c := range primary {
		add(c)
	}
	for _, c := range trailing {
		add(c)
	}
	cs.values = out
	return cs
}

func dashTail(raw string, labelEnd, start int) bool {
	if labelEnd < 0 || start <= labelEnd || start > len(raw) {
		return false
	}
	gap := raw[labelEnd:start]
	return gap == "-" || gap == "–"
}

var claimConnectors = []string{"-", "–", "—", "/", "đến", "tới", "hay", "hoặc", "hay là", "hoặc là", "và", "chứ không phải", "không phải", "chứ không", "so với", "thay vì"}

func claimConnector(gap string) bool {
	g := normalization.Fold(normalization.CollapseSpaces(strings.NewReplacer("(", " ", ")", " ", "[", " ", "]", " ").Replace(gap)))
	return g != "" && slices.ContainsFunc(claimConnectors, func(c string) bool { return g == normalization.Fold(c) })
}

var contrastLeads = []string{"hay", "hoặc", "chứ không", "không phải"}

func contrastLeading(clause string) bool {
	clause = strings.TrimLeft(clause, " \t\n")
	return slices.ContainsFunc(contrastLeads, func(c string) bool {
		return slices.ContainsFunc(normalization.PhraseSpans(clause, c), func(sp [2]int) bool { return sp[0] == 0 })
	})
}

func prevClauseStart(text string, lo int) int {
	for i := lo - 2; i >= 0; i-- {
		if strings.IndexByte(",;.?!", text[i]) >= 0 && (text[i+1] == ' ' || text[i+1] == '\n') && !ellipsisAt(text, i) {
			return i + 1
		}
	}
	return 0
}

func (a *Ask) joinClaims(in contracts.NormalizedInput, def sourceoftruth.MetricDef, cands []claimCand) {
	plain := func(c claimCand) bool { return !c.explicit && !c.formatted }
	gap := func(from, to claimCand) string {
		if from.end > to.start {
			return ""
		}
		return in.Raw[from.end:to.start]
	}
	join := func(k, n int) {
		c := &cands[k]
		c.formatted = true
		if u := cands[n].orig.Unit; u != "" && c.orig.Unit == "" {
			if v, ok := a.inMetricUnit(contracts.Value{Kind: contracts.ValueQuantity, Number: c.orig.Number, Unit: u}, def); ok {
				c.v = v
			}
		}
	}
	for k := len(cands) - 2; k >= 0; k-- {
		if !cands[k].explicit && !plain(cands[k+1]) && claimConnector(gap(cands[k], cands[k+1])) {
			join(k, k+1)
		}
	}
	for k := 1; k < len(cands); k++ {
		if !cands[k].explicit && !plain(cands[k-1]) && claimConnector(gap(cands[k-1], cands[k])) && !a.wordFollows(in.Raw, cands[k].end) {
			join(k, k-1)
		}
	}
}

func (a *Ask) wordFollows(text string, pos int) bool {
	rest := strings.TrimLeft(text[pos:], " \t\n")
	r, _ := utf8.DecodeRuneInString(rest)
	if rest == "" || !unicode.IsLetter(r) {
		return false
	}
	for _, m := range a.RT.ConfirmMarkers {
		for _, sp := range normalization.PhraseSpans(rest, m) {
			if sp[0] == 0 {
				return false
			}
		}
	}
	return true
}

func rateAfter(text string, end int) bool {
	if end < 0 || end+1 >= len(text) || text[end] != '/' {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[end+1:])
	return unicode.IsLetter(r)
}

func inReadPeriod(in contracts.NormalizedInput, word [2]int) bool {
	return slices.ContainsFunc(in.SpansOf(contracts.ValuePeriod, contracts.ValueDate), func(sp contracts.Span) bool { return sp.Start <= word[0] && word[1] <= sp.End })
}

func readPeriods(in contracts.NormalizedInput) [][2]time.Time {
	var out [][2]time.Time
	for _, sp := range in.SpansOf(contracts.ValuePeriod, contracts.ValueDate) {
		if from, to, err := parseBounds(sp.Value.Text, time.UTC); err == nil {
			out = append(out, [2]time.Time{from, to})
		}
	}
	return out
}

func qualifierHolds(q normalization.Qualifier, periods [][2]time.Time) bool {
	if len(periods) == 0 {
		return false
	}
	quarter := func(t time.Time) int { return (int(t.Month())-1)/3 + 1 }
	for _, p := range periods {
		from, to := p[0], p[1]
		var ok bool
		switch q.Kind {
		case normalization.QualifierDay:
			ok = from.Equal(to) && from.Day() == q.Value
		case normalization.QualifierWeek:
			y1, w1 := from.ISOWeek()
			y2, w2 := to.ISOWeek()
			ok = y1 == y2 && w1 == w2 && w1 == q.Value
		case normalization.QualifierMonth:
			ok = from.Year() == to.Year() && from.Month() == to.Month() && int(from.Month()) == q.Value
		case normalization.QualifierQuarter:
			ok = from.Year() == to.Year() && quarter(from) == quarter(to) && quarter(from) == q.Value
		case normalization.QualifierYear:
			ok = from.Year() == q.Value && to.Year() == q.Value
		default:
		}
		if !ok {
			return false
		}
	}
	return true
}

func sentenceStart(text string, at int) int {
	start := 0
	for i := 0; i < at && i < len(text); i++ {
		if strings.IndexByte(".?!", text[i]) >= 0 && i+1 < len(text) && (text[i+1] == ' ' || text[i+1] == '\n') && !ellipsisAt(text, i) {
			start = i + 1
		}
	}
	return start
}

func ellipsisAt(text string, i int) bool {
	return text[i] == '.' && ((i > 0 && text[i-1] == '.') || (i+1 < len(text) && text[i+1] == '.'))
}

func (a *Ask) otherMetrics(ctx context.Context, metric string, ids []string, from, to time.Time, subject string) (string, []contracts.Evidence, []contracts.Claim) {
	var parts []string
	var ev []contracts.Evidence
	var claims []contracts.Claim
	for _, id := range a.RT.Metrics.MetricIDs() {
		if id == metric {
			continue
		}
		r, err := a.RT.Metrics.Query(ctx, a.Deps.Facts, sourceoftruth.MetricQuery{Metric: id, EntityIDs: ids, From: from, To: to})
		if err != nil || r.Total == nil || r.NeedsReview {
			continue
		}
		p := lowerFirst(a.metricLabel(id)) + " " + displayNumber(r.Total.Number) + " " + a.unitLabel(r.Total.Unit)
		if r.Approx {
			p += a.RT.Templates["approx_mark"]
		}
		parts = append(parts, p)
		stampSubject(r.Evidence, subject)
		ev = append(ev, r.Evidence...)
		claims = append(claims, contracts.Claim{Subject: subject, Metric: id, Period: sourceoftruth.PeriodKey(from, to),
			Value: r.Total, Source: "calculation", EvidenceIDs: []string{"calc:" + id}})
	}
	return strings.Join(parts, "; "), ev, claims
}

func stampSubject(ev []contracts.Evidence, subject string) {
	for i := range ev {
		if ev[i].Kind == contracts.EvidenceCalculation && ev[i].Subject == "" {
			ev[i].Subject = subject
		}
	}
}

func lowerFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return strings.ToLower(string(r)) + s[n:]
}
