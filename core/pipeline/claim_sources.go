package pipeline

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"slices"
	"strings"
	"unicode"
)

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
