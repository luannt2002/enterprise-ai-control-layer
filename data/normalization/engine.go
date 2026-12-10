package normalization

import (
	"math/big"
	"strings"
	"time"
	"unicode"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
)

type Options struct {
	Now    time.Time
	Scope  string
	Layout bool
	Cell   bool
}

var builtinMultipliers = func() []multAlias {
	raw := []struct{ alias, factor string }{
		{"nghìn", "1000"}, {"ngàn", "1000"}, {"triệu", "1000000"}, {"trăm", "100"},
		{"chục", "10"}, {"tỷ", "1000000000"}, {"tỉ", "1000000000"},
	}
	out := make([]multAlias, len(raw))
	for i, r := range raw {
		rat, _ := decimal.Parse(r.factor)
		bi, _ := new(big.Int).SetString(r.factor, 10)
		out[i] = multAlias{alias: r.alias, factor: r.factor, factorRat: rat, factorInt: bi}
	}
	return out
}()

func (e *Engine) MultiplierAliases(minFactor string) []string {
	lo, ok := new(big.Int).SetString(minFactor, 10)
	if !ok {
		return nil
	}
	var out []string
	for _, m := range e.mults {
		if m.factorInt != nil && m.factorInt.Cmp(lo) >= 0 {
			out = append(out, m.alias)
		}
	}
	return out
}

func (e *Engine) Normalize(text string, opt Options) contracts.NormalizedInput {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	raw := Raw(text)
	toks := tokenize(raw)

	var spans []contracts.Span
	var invalid []string
	invalidEnd := 0
	approxUntil := -1
	for i := 0; i < len(toks); {
		t := toks[i]
		if t.kind == tokSpace || !isBoundaryBefore(raw, t.start) {
			i++
			continue
		}
		if sp, next, ok := e.matchCode(raw, toks, i); ok {
			spans, i = append(spans, sp), next
			continue
		}
		if t.kind == tokNum && !afterRatioWord(raw, t.start) {
			if sp, next, bad, matched := e.matchNumericTemporal(raw, toks, i, opt.Now); matched {
				spans, i = append(spans, sp), next
				continue
			} else if bad.Raw != "" {
				invalid, invalidEnd = append(invalid, bad.Raw), bad.End
			}
		}
		if t.kind == tokWord && t.start >= invalidEnd {
			if sp, next, bad, matched := matchWordTemporal(raw, toks, i, opt.Now); matched {
				spans, i = append(spans, sp), next
				continue
			} else if bad.Raw != "" {
				invalid, invalidEnd = append(invalid, bad.Raw), bad.End
			}
		}
		if end, ok := e.matchApprox(raw, t); ok {
			i = tokenAt(toks, end)
			approxUntil = i + 3
			continue
		}
		if sp, next, ok := e.matchValueOrTerm(raw, toks, i, opt, approxUntil); ok {
			spans, i = append(spans, sp), next
			continue
		}
		i++
	}

	spans, ambs := e.resolveAbbreviations(raw, spans, opt)
	spans = e.unitsFromTerms(raw, spans)

	lower := strings.ToLower(CollapseSpaces(raw))
	return contracts.NormalizedInput{
		Raw:          raw,
		Text:         lower,
		Folded:       Fold(lower),
		Canonical:    e.canonicalText(raw, spans),
		Spans:        spans,
		Ambiguities:  ambs,
		InvalidDates: invalid,
	}
}

func (e *Engine) matchNumericTemporal(raw string, toks []token, i int, now time.Time) (contracts.Span, int, contracts.Span, bool) {
	sp, next, ok, bad := matchNumericDate(raw, toks, i, now)
	if ok && e.quantityFollows(raw, sp) {
		ok = false
	}
	if e.quantityFollows(raw, bad) {
		bad = contracts.Span{}
	}
	if ok {
		return sp, next, contracts.Span{}, true
	}
	if bad.Raw != "" {
		return contracts.Span{}, i, bad, false
	}
	if sp, next, ok := matchClock(raw, toks, i); ok {
		return sp, next, contracts.Span{}, true
	}
	return contracts.Span{}, i, contracts.Span{}, false
}

func matchWordTemporal(raw string, toks []token, i int, now time.Time) (contracts.Span, int, contracts.Span, bool) {
	sp, next, ok, bad := matchDayMonth(raw, toks, i, now)
	if ok {
		return sp, next, contracts.Span{}, true
	}
	if bad.Raw != "" {
		return contracts.Span{}, i, bad, false
	}
	if sp, next, ok := matchRelativeDate(raw, toks, i, now); ok {
		return sp, next, contracts.Span{}, true
	}
	return contracts.Span{}, i, contracts.Span{}, false
}

func (e *Engine) matchValueOrTerm(raw string, toks []token, i int, opt Options, approxUntil int) (contracts.Span, int, bool) {
	t := toks[i]
	if t.kind == tokNum || t.kind == tokWord {
		if sp, next, ok := e.matchQuantity(raw, toks, i, opt.Layout); ok {
			if i <= approxUntil {
				sp.Value.Approx = true
			}
			if !opt.Cell {
				markUncertainGroup(raw, &sp)
			}
			return sp, next, true
		}
	}
	if opt.Layout && t.kind == tokWord {
		if sp, next, ok := e.matchUnitFirst(raw, toks, i); ok {
			return sp, next, true
		}
	}
	if t.kind == tokWord {
		if ab, ok := e.abbrs[t.text]; ok && isBoundaryAfter(raw, t.end) {
			return pendingAbbrSpan(t.text, ab.Abbr, t.start, t.end), i + 1, true
		}
		if sp, next, ok := e.matchTerm(raw, toks, i); ok {
			return sp, next, true
		}
	}
	return contracts.Span{}, i, false
}

func Raw(s string) string { return NFC(foldLookalikes(s)) }

func foldLookalikes(s string) string {
	return joinDigits(strings.Map(func(r rune) rune {
		switch {
		case r >= 0xFF01 && r <= 0xFF5E:
			return r - 0xFEE0
		case r != '\n' && r != '\r' && unicode.IsSpace(r):
			return ' '
		case r == 0x2113:
			return 'l'
		}
		return r
	}, s))
}

func joinDigits(s string) string {
	if !strings.ContainsFunc(s, isFormat) {
		return s
	}
	numeric := func(r rune) bool { return unicode.IsDigit(r) || r == '.' || r == ',' }
	rs := []rune(s)
	out := rs[:0]
	for i := 0; i < len(rs); i++ {
		if isFormat(rs[i]) && len(out) > 0 {
			j := i
			for j < len(rs) && isFormat(rs[j]) {
				j++
			}
			if prev := out[len(out)-1]; j < len(rs) && (unicode.IsDigit(prev) && numeric(rs[j]) || numeric(prev) && unicode.IsDigit(rs[j])) {
				i = j - 1
				continue
			}
		}
		out = append(out, rs[i])
	}
	return string(out)
}

func isDigitAt(s string, i int) bool { return i < len(s) && s[i] >= '0' && s[i] <= '9' }

func (e *Engine) canonicalText(s string, spans []contracts.Span) string {
	var b strings.Builder
	prev := 0
	for _, sp := range spans {
		if sp.Start < prev {
			continue
		}
		b.WriteString(s[prev:sp.Start])
		b.WriteString(e.render(sp))
		prev = sp.End
	}
	b.WriteString(s[prev:])
	return CollapseSpaces(b.String())
}

func (e *Engine) render(sp contracts.Span) string {
	v := sp.Value
	switch sp.Kind {
	case contracts.ValueQuantity, contracts.ValueMoney:
		return v.Number + " " + v.Unit
	case contracts.ValueNumber:
		return v.Number
	case contracts.ValueTerm:
		if d, ok := e.termDefs[v.Text]; ok && d.Label != "" {
			return d.Label
		}
		return sp.Raw
	default:
		return v.Text
	}
}

func (e *Engine) Convert(v contracts.Value, to string) (contracts.Value, error) {
	from, ok1 := e.unitDefs[v.Unit]
	target, ok2 := e.unitDefs[to]
	if !ok1 || !ok2 {
		return v, contracts.Errorf(contracts.FaultCode, "đơn vị chưa khai báo: "+v.Unit+" → "+to)
	}
	if from.Dimension != target.Dimension {
		return v, contracts.Errorf(contracts.FaultData, "không đổi được "+from.Dimension+" sang "+target.Dimension)
	}
	n, ok := decimal.Parse(v.Number)
	if !ok {
		return v, contracts.Errorf(contracts.FaultData, "số không hợp lệ: "+v.Number)
	}
	out := new(big.Rat).Mul(n, e.unitToBase[v.Unit])
	out.Quo(out, e.unitToBase[to])
	v.Number, v.Unit = decimal.Format(out), target.Unit
	return v, nil
}
