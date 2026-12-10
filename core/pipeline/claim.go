package pipeline

import (
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

func (a *Ask) verdictGap(in contracts.NormalizedInput, names []mention, it contracts.Intent, def sourceoftruth.MetricDef,
	claimed contracts.Value, subj subjectFacts, used []string) string {
	idef, ok := a.RT.Intents.Def(it.Name)
	if !ok || idef.Weak {
		return "metric"
	}
	if len(readPeriods(in)) != 1 {
		return "period"
	}
	raw := in.Raw
	if !normalization.HasDiacritic(raw) {
		return "accent"
	}
	if markerCount(raw, a.RT.ConfirmMarkers) != 1 {
		return "marker"
	}
	inName := func(s, e int) bool {
		return slices.ContainsFunc(names, func(m mention) bool { return s < m.end && e > m.start })
	}
	lo, qs := 0, 0
	if fs, fe, focus := intent.FocusClause(raw, a.RT.ConfirmMarkers); focus {
		lo, qs = fs, fs
		if !slices.ContainsFunc(in.Spans, func(sp contracts.Span) bool {
			return (sp.Kind == contracts.ValueQuantity || sp.Kind == contracts.ValueNumber) && sp.Start >= fs && sp.Start < fe && !inName(sp.Start, sp.End)
		}) {
			lo = sentenceStart(raw, fs)
		}
	}

	for _, from := range []int{lo, qs} {
		if gap := subj.gap(names, from); gap != "" {
			return gap
		}
	}
	covered := make([]bool, len(raw))
	cover := func(s, e int) {
		for i := max(s, 0); i < e && i < len(raw); i++ {
			covered[i] = true
		}
	}
	for _, m := range names {
		cover(m.start, m.end)
	}
	value, lastEnd, firstStart, firstEnd := false, -1, -1, -1
	for _, sp := range in.Spans {
		switch sp.Kind {
		case contracts.ValueDate, contracts.ValuePeriod:
			cover(sp.Start, sp.End)
			if ws, we, ok := normalization.PeriodWordBefore(raw, sp.Start); ok {
				cover(ws, we)
			}
		case contracts.ValueTerm:
			if sp.Start < lo || slices.Contains(idef.Terms, sp.Value.Text) {
				cover(sp.Start, sp.End)
			}
		case contracts.ValueQuantity, contracts.ValueNumber:
			if inName(sp.Start, sp.End) {
				continue
			}
			if q, ok := normalization.PeriodQualifier(raw, sp.Start, sp.End); ok && sp.Kind == contracts.ValueNumber && qualifierHolds(q, readPeriods(in)) {
				cover(sp.Start, sp.End)
				cover(q.Word[0], q.Word[1])
				continue
			}
			if sp.Start < lo {
				if unitShown(sp) {
					cover(sp.Start, sp.End)
				}
				continue
			}

			v, ok := a.inMetricUnit(sp.Value, def)
			if !ok || !unitShown(sp) || def.InRange(v.Number) != nil {
				return "value"
			}
			if normalization.AmbiguousNumberWords(sp.Raw) {
				return "value"
			}
			if c, err := decimal.Cmp(v.Number, claimed.Number); err != nil || c != 0 {
				return "value"
			}
			if value && (sp.Start < lastEnd || strings.Trim(raw[lastEnd:sp.Start], " ()") != "") {
				return "value"
			}
			cover(sp.Start, sp.End)
			if !value {
				firstStart, firstEnd = sp.Start, sp.End
			}
			value, lastEnd = true, sp.End
		}
	}
	if !value {
		return "value"
	}

	if slices.ContainsFunc(names, func(m mention) bool { return m.start >= firstEnd && !slices.Contains(m.ids, subj.id) }) {
		return "subject"
	}

	sources, metrics := a.qualifierPhrases(idef, used)

	ctxNumbers := slices.DeleteFunc(slices.Clone(in.Spans), func(sp contracts.Span) bool {
		if _, period := normalization.PeriodQualifier(raw, sp.Start, sp.End); period {
			return true
		}
		if strings.Contains(sp.Rule, "unit_from_term") && !unitShown(contracts.Span{Kind: contracts.ValueNumber, Raw: sp.Raw, Rule: sp.Rule}) {
			return true

		}
		_, same := a.inMetricUnit(sp.Value, def)
		return !same
	})

	quals := slices.Concat(sources, metrics, a.usedSourceNames(used))
	if len(contextOwners(raw, ctxNumbers, inName, sources, quals, lo)) > 0 {
		return "source"
	}
	if len(contextOwners(raw, ctxNumbers, inName, metrics, quals, lo)) > 0 {
		return "metric"
	}
	if os := owners(names, in.Spans, idef.Terms); !subj.numberOwned(raw, os, firstStart, firstEnd, lo) {
		return "subject"
	}
	srcSpans, gap := sourceMentions(raw, def, used, lo)
	if gap != "" {
		return gap
	}
	for _, sp := range srcSpans {
		cover(sp[0], sp[1])
	}
	coverPhrases := func(phrases []string, from, to int) {
		for _, p := range phrases {
			for _, sp := range normalization.PhraseSpans(raw, p) {
				if sp[0] >= from && sp[1] <= to {
					cover(sp[0], sp[1])
				}
			}
		}
	}

	coverPhrases(slices.Concat(idef.Keywords, a.RT.ConfirmMarkers, a.RT.ClaimNeutral), 0, len(raw))
	if lo > 0 {

		var labels []string
		for _, id := range a.RT.Metrics.MetricIDs() {
			m, _ := a.RT.Metrics.Metric(id)
			for _, s := range m.Sources {
				labels = append(labels, s.Label)
			}
		}
		coverPhrases(slices.Concat(a.RT.Intents.MetricKeywords(), labels, a.RT.QuantityMarkers), 0, lo)
	}
	for i := 0; i < len(raw); {
		r, n := utf8.DecodeRuneInString(raw[i:])
		if !covered[i] && !unicode.IsSpace(r) && !strings.ContainsRune(claimSeparators, r) {
			return "residual"
		}
		i += n
	}
	return ""
}

const claimSeparators = ",.;:?!()[]\"'“”‘’…-"

type subjectFacts struct {
	id        string
	ancestors map[string]bool
}

func (a *Ask) subjectOf(ctx context.Context, id string) (subjectFacts, error) {
	all, err := a.Deps.Directory.Entities(ctx)
	if err != nil {
		return subjectFacts{}, contracts.Label(contracts.Infra("directory"), err)
	}
	parent := make(map[string]string, len(all))
	for _, e := range all {
		parent[e.ID] = e.Parent
	}
	s := subjectFacts{id: id, ancestors: map[string]bool{}}
	for p := parent[id]; p != "" && !s.ancestors[p]; p = parent[p] {
		s.ancestors[p] = true
	}
	return s, nil
}

func (s subjectFacts) gap(names []mention, lo int) string {
	inFocus, subjectInFocus := false, false
	for _, m := range names {
		if !slices.ContainsFunc(m.ids, func(id string) bool { return id == s.id || s.ancestors[id] }) {
			return "subject"
		}
		if m.start >= lo {
			inFocus = true
			subjectInFocus = subjectInFocus || slices.Contains(m.ids, s.id)
		}
	}
	if inFocus && !subjectInFocus {
		return "subject"
	}
	return ""
}

func markerCount(raw string, markers []string) int {
	var spans [][2]int
	for _, m := range markers {
		spans = append(spans, normalization.PhraseSpans(raw, m)...)
	}
	slices.SortFunc(spans, func(x, y [2]int) int { return x[0] - y[0] })
	n, end := 0, -1
	for _, sp := range spans {
		if sp[0] >= end {
			n++
		}
		end = max(end, sp[1])
	}
	return n
}

func sourceMentions(raw string, def sourceoftruth.MetricDef, used []string, lo int) ([][2]int, string) {
	var out [][2]int
	for _, s := range def.Sources {
		for _, p := range append([]string{s.Label}, s.Aliases...) {
			if p == "" {
				continue
			}
			for _, sp := range normalization.PhraseSpans(raw, p) {
				if sp[0] < lo {
					continue
				}
				if len(used) != 1 || used[0] != s.Type {
					return nil, "source"
				}
				out = append(out, sp)
			}
		}
	}
	return out, ""
}

func unitShown(sp contracts.Span) bool {
	if sp.Kind == contracts.ValueQuantity {

		return !(strings.Contains(sp.Rule, "unit_from_term") && strings.ContainsAny(sp.Raw, ".,") && strings.TrimRightFunc(sp.Raw, unicode.IsLetter) == sp.Raw)
	}

	return normalization.HasThousandsWord(sp.Raw) || (strings.Contains(sp.Rule, "+multiplier") && !normalization.HasNumberWord(sp.Raw))
}

type ownerRef struct {
	start, end int
	ids        []string
}

func owners(names []mention, spans []contracts.Span, ownTerms []string) []ownerRef {
	var out []ownerRef
	inName := func(s, e int) bool {
		return slices.ContainsFunc(names, func(m mention) bool { return s < m.end && e > m.start })
	}
	for _, m := range names {
		out = append(out, ownerRef{m.start, m.end, m.ids})
	}
	for _, sp := range spans {
		if sp.Kind != contracts.ValueTerm || slices.Contains(ownTerms, sp.Value.Text) || inName(sp.Start, sp.End) {
			continue
		}
		out = append(out, ownerRef{sp.Start, sp.End, nil})
	}
	slices.SortFunc(out, func(a, b ownerRef) int { return a.start - b.start })
	return out
}

func (a *Ask) qualifierPhrases(idef intent.Def, used []string) (sources, metrics []string) {
	weak := a.RT.Intents.WeakKeywords()
	keepSrc := func(p string) bool { return p != "" && !slices.Contains(weak, p) }
	keep := func(p string) bool { return keepSrc(p) && !slices.Contains(idef.Keywords, p) }
	for _, id := range a.RT.Metrics.MetricIDs() {
		m, _ := a.RT.Metrics.Metric(id)
		for _, src := range m.Sources {
			if len(used) == 1 && used[0] == src.Type {
				continue
			}
			for _, p := range append([]string{src.Label}, src.Aliases...) {
				if keepSrc(p) {
					sources = append(sources, p)
				}
			}
		}
	}
	for _, p := range slices.Concat(a.RT.Intents.MetricKeywords(), a.RT.QuantityMarkers) {
		if keep(p) {
			metrics = append(metrics, p)
		}
	}
	return sources, metrics
}

func (a *Ask) usedSourceNames(used []string) []string {
	var out []string
	for _, id := range a.RT.Metrics.MetricIDs() {
		m, _ := a.RT.Metrics.Metric(id)
		for _, src := range m.Sources {
			if slices.Contains(used, src.Type) {
				out = append(append(out, src.Label), src.Aliases...)
			}
		}
	}
	return out
}

func contextOwners(raw string, spans []contracts.Span, inName func(s, e int) bool, phrases, all []string, lo int) [][2]int {
	numberIn := func(s, e int) bool {
		return slices.ContainsFunc(spans, func(sp contracts.Span) bool {
			return (sp.Kind == contracts.ValueQuantity || sp.Kind == contracts.ValueNumber) && sp.Start >= s && sp.Start < e && !inName(sp.Start, sp.End)
		})
	}
	var starts []int
	for _, p := range all {
		for _, sp := range normalization.PhraseSpans(raw, p) {
			if sp[1] <= lo {
				starts = append(starts, sp[0])
			}
		}
	}
	var out [][2]int
	for _, p := range phrases {
		for _, sp := range normalization.PhraseSpans(raw, p) {
			if sp[1] > lo {
				continue
			}
			end := lo
			for _, st := range starts {
				if st >= sp[1] && st < end {
					end = st
				}
			}
			if !numberIn(sp[1], end) {
				out = append(out, sp)
			}
		}
	}
	return out
}

func plainBetween(s string) bool {
	rs := []rune(s)
	for i, r := range rs {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ':
		case strings.ContainsRune(".,/-:", r) && i > 0 && i+1 < len(rs) && unicode.IsDigit(rs[i-1]) && unicode.IsDigit(rs[i+1]):
		default:
			return false
		}
	}
	return true
}

func bareWrapped(raw, between string, afterEnd int) bool {
	rest := strings.TrimLeft(raw[afterEnd:], " ")
	switch strings.TrimSpace(between) {
	case "(":
		return strings.HasPrefix(rest, ")")
	case "[":
		return strings.HasPrefix(rest, "]")
	}
	return false
}

func wrapped(raw string, start, end int) bool {
	before, after := strings.TrimRight(raw[:start], " "), strings.TrimLeft(raw[end:], " ")
	return (strings.HasSuffix(before, "(") && strings.HasPrefix(after, ")")) || (strings.HasSuffix(before, "[") && strings.HasPrefix(after, "]"))
}

func hasBreak(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\n':
			return true
		case ',', ';', '.', '?', '!':
			if !(i > 0 && i+1 < len(s) && s[i-1] >= '0' && s[i-1] <= '9' && s[i+1] >= '0' && s[i+1] <= '9') {
				return true
			}
		}
	}
	return false
}

func (s subjectFacts) aliasTied(raw string, os []ownerRef, k, numEnd int) bool {
	best, bestDist := -1, 1<<30
	for i, c := range os {
		if len(c.ids) != 1 || c.ids[0] != s.id {
			continue
		}
		d := c.start - os[k].end
		if c.end <= os[k].start {
			d = os[k].start - c.end
		}
		if d < bestDist {
			best, bestDist = i, d
		}
	}
	if best < 0 {
		return true
	}
	c, a := os[best], os[k]
	if c.end <= a.start {
		between := raw[c.end:a.start]
		return (wrapped(raw, a.start, a.end) && !hasBreak(between)) || (a.start >= numEnd && plainBetween(between))
	}
	if a.end <= c.start {
		return bareWrapped(raw, raw[a.end:c.start], c.end)
	}
	return false
}

func (s subjectFacts) ownedBy(raw string, os []ownerRef, k, numEnd int) bool {
	c := os[k]
	if slices.Contains(c.ids, s.id) {
		return len(c.ids) == 1 || s.aliasTied(raw, os, k, numEnd)
	}
	if k == 0 || os[k-1].end > c.start {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(raw[os[k-1].end:c.start]), "của") && !bareWrapped(raw, raw[os[k-1].end:c.start], c.end) {
		return false
	}
	return s.ownedBy(raw, os, k-1, numEnd)
}

func (s subjectFacts) numberOwned(raw string, os []ownerRef, numStart, numEnd, lo int) bool {
	k := -1
	for i, c := range os {
		if c.end <= numStart {
			k = i
		}
	}
	if k >= 0 && !s.ownedBy(raw, os, k, numEnd) {
		return false
	}
	for i, c := range os {
		if c.start >= lo && len(c.ids) > 1 && slices.Contains(c.ids, s.id) && !s.aliasTied(raw, os, i, numEnd) {
			return false
		}
	}
	return true
}
