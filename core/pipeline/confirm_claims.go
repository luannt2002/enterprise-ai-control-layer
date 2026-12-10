package pipeline

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"slices"
	"strings"
	"unicode"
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
