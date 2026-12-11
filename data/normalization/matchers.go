package normalization

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"math/big"
	"strings"
	"unicode"
)

func (e *Engine) quantityFollows(s string, sp contracts.Span) bool {
	if !strings.HasSuffix(sp.Rule, ":ctx") {
		return false
	}
	_, _, _, ok := e.matchUnit(s, sp.End, false, false)
	return ok
}

func (e *Engine) matchCode(s string, toks []token, i int) (contracts.Span, int, bool) {
	start := toks[i].start
	for _, c := range e.codes {
		loc := c.re.FindStringSubmatchIndex(s[start:])
		if loc == nil || loc[1] == 0 {
			continue
		}
		end := start + loc[1]
		if !isBoundaryAfter(s, end) {
			continue
		}
		canon := s[start:end]
		if c.def.Format != "" {
			canon = c.def.Format
			for _, ph := range c.placeholders {
				var part string
				if loc[2*ph.idx] >= 0 {
					part = s[start+loc[2*ph.idx] : start+loc[2*ph.idx+1]]
				}
				canon = strings.ReplaceAll(canon, ph.token, part)
			}
		}
		if c.def.Upper {
			canon = strings.ToUpper(canon)
		}
		return contracts.Span{
			Kind: contracts.ValueCode, Raw: s[start:end], Start: start, End: end,
			Value:      contracts.Value{Kind: contracts.ValueCode, Text: canon},
			Confidence: 1, Rule: "code:" + c.def.Type,
		}, tokenAt(toks, end), true
	}
	return contracts.Span{}, i, false
}

func (e *Engine) matchApprox(s string, t token) (int, bool) {
	if t.kind == tokSym {
		if e.approxSym[t.text] {
			return t.end, true
		}
		return 0, false
	}
	if t.kind != tokWord {
		return 0, false
	}
	for _, m := range e.approx {
		if end, ok := matchAliasAt(s, t.start, m, false); ok {
			return end, true
		}
	}
	return 0, false
}

func (e *Engine) matchQuantity(s string, toks []token, i int, layout bool) (contracts.Span, int, bool) {
	t := toks[i]
	var val *big.Rat
	end := t.end
	rule := "number:digits"
	needUnit := false
	unitOnly := false
	conf := 1.0

	switch t.kind {
	case tokNum:
		text := t.text
		if n := e.spaceGroups(s, toks, i, layout); n > i {
			var b strings.Builder
			for k := i; k <= n; k += 2 {
				b.WriteString(toks[k].text)
			}
			text, end, rule = b.String(), toks[n].end, ruleSpaceThousands
		}
		v, ambiguousSep, ok := parseLocaleNumber(text)
		if !ok {
			return contracts.Span{}, i, false
		}
		val, _ = decimal.Parse(v)
		if ambiguousSep {
			rule = "number:digits:vi_thousands"
		}
	case tokWord:
		v, n, hasScale, ok, _, u := readNumberPhrase(toks, i)
		if !ok || percentWord(toks, i) {
			return contracts.Span{}, i, false
		}
		val, end, rule = v, toks[n-1].end, "number:words"
		needUnit, unitOnly = !hasScale, u
	}

	if mEnd, f, frac, ok := e.matchMultiplier(s, end); ok {
		if val.Sign() < 0 {
			val = new(big.Rat).Mul(new(big.Rat).Sub(val, frac), f)
		} else {
			val = new(big.Rat).Mul(new(big.Rat).Add(val, frac), f)
		}
		end = mEnd
		rule += "+multiplier"
		needUnit = false
		for {
			mEnd, g, frac, ok := e.matchMultiplier(s, end)
			if !ok || frac.Sign() != 0 || g.Cmp(f) <= 0 {
				break
			}
			val, f, end = new(big.Rat).Mul(val, g), g, mEnd
		}
	}

	var unit *UnitDef
	enclosed := layout && openedBefore(s, t.start) && quantityLike(t.text)
	if uEnd, u, extra, ok := e.matchUnit(s, end, layout, enclosed); ok {
		unit = &u
		end = uEnd
		if extra != nil {
			if val.Sign() < 0 {
				val = new(big.Rat).Sub(val, extra)
			} else {
				val = new(big.Rat).Add(val, extra)
			}
		}
	}
	if (needUnit || unitOnly) && unit == nil {
		return contracts.Span{}, i, false
	}
	if !isBoundaryAfter(s, end) {
		return contracts.Span{}, i, false
	}

	value := contracts.Value{Kind: contracts.ValueNumber, Number: decimal.Format(val)}
	kind := contracts.ValueNumber
	if unit != nil {
		kind = contracts.ValueKind(unit.Kind)
		value.Kind, value.Unit = kind, unit.Unit
		rule += "+unit"
	}
	return contracts.Span{
		Kind: kind, Raw: s[t.start:end], Start: t.start, End: end,
		Value: value, Confidence: conf, Rule: rule,
	}, tokenAt(toks, end), true
}

const (
	ruleSpaceThousands          = "number:digits:space_thousands"
	ruleSpaceThousandsUncertain = ruleSpaceThousands + ":uncertain"
	uncertainGroupConfidence    = 0.5
)

func SpaceGroup(sp contracts.Span) bool { return strings.HasPrefix(sp.Rule, ruleSpaceThousands) }

func UncertainGroup(sp contracts.Span) bool {
	return strings.HasPrefix(sp.Rule, ruleSpaceThousandsUncertain)
}

func GroupSplitsName(sp contracts.Span, nameStart, nameEnd int) bool {
	return SpaceGroup(sp) && sp.Start < nameEnd && sp.End > nameStart && (sp.Start < nameStart || sp.End > nameEnd)
}

func markUncertainGroup(s string, sp *contracts.Span) {
	if !SpaceGroup(*sp) || atTextStart(s, sp.Start) {
		return
	}
	sp.Rule = ruleSpaceThousandsUncertain + strings.TrimPrefix(sp.Rule, ruleSpaceThousands)
	sp.Confidence = uncertainGroupConfidence
}

func atTextStart(s string, pos int) bool {
	return strings.TrimFunc(s[:pos], func(r rune) bool { return unicode.IsSpace(r) || isFormat(r) }) == ""
}

func (e *Engine) spaceGroups(s string, toks []token, i int, layout bool) int {
	digits := func(t token) bool {
		for _, r := range t.text {
			if r < '0' || r > '9' {
				return false
			}
		}
		return t.kind == tokNum && t.text != ""
	}
	if !digits(toks[i]) || len(toks[i].text) > 3 || toks[i].text[0] == '0' {
		return i
	}
	last := i
	for k := i + 2; k < len(toks); k += 2 {
		if toks[k-1].kind != tokSpace || toks[k-1].text != " " || !digits(toks[k]) || len(toks[k].text) != 3 {
			break
		}
		last = k
	}
	if last == i {
		return i
	}
	if _, _, _, ok := e.matchUnit(s, toks[last].end, layout, false); !ok {
		return i
	}
	return last
}
