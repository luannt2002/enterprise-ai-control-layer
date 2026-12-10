package normalization

import (
	"math/big"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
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
			for _, name := range placeholders(c.def.Format) {
				idx := c.re.SubexpIndex(name)
				var part string
				if loc[2*idx] >= 0 {
					part = s[start+loc[2*idx] : start+loc[2*idx+1]]
				}
				canon = strings.ReplaceAll(canon, "{"+name+"}", part)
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
		if t.text == "~" || slices.Contains(e.approx, t.text) {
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
		val, _ = parseDecimal(v)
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

	if mEnd, factor, frac, ok := e.matchMultiplier(s, end); ok {
		f, _ := parseDecimal(factor)
		val = new(big.Rat).Mul(new(big.Rat).Add(val, frac), f)
		end = mEnd
		rule += "+multiplier"
		needUnit = false
		for {
			mEnd, factor, frac, ok := e.matchMultiplier(s, end)
			g, _ := parseDecimal(factor)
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
			val = new(big.Rat).Add(val, extra)
		}
	}
	if (needUnit || unitOnly) && unit == nil {
		return contracts.Span{}, i, false
	}
	if !isBoundaryAfter(s, end) {
		return contracts.Span{}, i, false
	}

	value := contracts.Value{Kind: contracts.ValueNumber, Number: formatDecimal(val)}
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

func (e *Engine) matchMultiplier(s string, pos int) (end int, factor string, frac *big.Rat, ok bool) {
	starts := []int{pos}
	if p := skipGap(s, pos); p > pos {
		starts = append(starts, p)
	}
	all := append(append([]multAlias{}, e.mults...), builtinMultipliers...)
	sort.SliceStable(all, func(a, b int) bool { return len(all[a].alias) > len(all[b].alias) })
	for _, p := range starts {
		for _, m := range all {
			mEnd, ok := matchAliasPrefix(s, p, m.alias, false)
			if !ok {
				continue
			}
			if ws, we := wordAfter(s, mEnd); ratioWord(s[p:mEnd], s[ws:we]) {
				continue
			}
			if p == pos && mEnd < len(s) && isDigitAt(s, mEnd) {
				d := mEnd
				for d < len(s) && isDigitAt(s, d) {
					d++
				}
				if isBoundaryAfter(s, d) {
					digits := s[mEnd:d]
					num, _ := new(big.Int).SetString(digits, 10)
					den := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(len(digits))), nil)
					return d, m.factor, new(big.Rat).SetFrac(num, den), true
				}
				continue
			}
			if isBoundaryAfter(s, mEnd) {
				return mEnd, m.factor, new(big.Rat), true
			}
		}
	}
	return 0, "", nil, false
}

func (e *Engine) matchUnit(s string, pos int, layout, enclosed bool) (end int, def UnitDef, extra *big.Rat, ok bool) {
	starts := []int{pos}
	p := skipGap(s, pos)
	if p > pos {
		starts = append(starts, p)
	}
	bracketed := -1
	if layout && p < len(s) && strings.IndexByte("([{", s[p]) >= 0 {
		bracketed = skipGap(s, p+1)
		starts = append(starts, bracketed)
	}
	if enclosed && p < len(s) && strings.IndexByte(")]}", s[p]) >= 0 {
		starts = append(starts, skipGap(s, p+1))
	}
	for _, p := range starts {
		for _, u := range e.units {
			if uEnd, ok := matchAliasAt(s, p, u.alias, u.def.CaseSensitive); ok {
				if p == bracketed && !bracketTail(s, uEnd) {
					continue
				}
				return uEnd, u.def, nil, true
			}
			if u.def.Dimension == "duration" && p != bracketed {
				if uEnd, ok := matchAliasPrefix(s, p, u.alias, u.def.CaseSensitive); ok && uEnd+2 <= len(s) &&
					isDigitAt(s, uEnd) && isDigitAt(s, uEnd+1) && isBoundaryAfter(s, uEnd+2) {
					min := new(big.Rat).SetFrac64(int64((s[uEnd]-'0')*10+(s[uEnd+1]-'0')), 60)
					return uEnd + 2, u.def, min, true
				}
			}
		}
	}
	return 0, UnitDef{}, nil, false
}

func (e *Engine) matchUnitFirst(s string, toks []token, i int) (contracts.Span, int, bool) {
	start := toks[i].start
	if start > 0 && s[start-1] == '/' {
		return contracts.Span{}, i, false
	}
	for _, u := range e.units {
		uEnd, ok := matchAliasAt(s, start, u.alias, u.def.CaseSensitive)
		if !ok {
			continue
		}
		p := uEnd
		if p < len(s) && s[p] == '/' {
			q := p + 1
			for q < len(s) {
				r, w := utf8.DecodeRuneInString(s[q:])
				if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
					break
				}
				q += w
			}
			if q > p+1 {
				p = q
			}
		}
		sepStart := p
		for p < len(s) {
			r, w := utf8.DecodeRuneInString(s[p:])
			if !isFormat(r) && !strings.ContainsRune(" :=)]}", r) {
				break
			}
			p += w
		}
		j := tokenAt(toks, p)
		if j >= len(toks) || toks[j].start != p || toks[j].kind != tokNum {
			continue
		}
		if strings.TrimFunc(s[sepStart:p], func(r rune) bool { return r == ' ' || isFormat(r) }) == "" && !quantityLike(toks[j].text) {
			continue
		}
		num, next, ok := e.matchQuantity(s, toks, j, false)
		if !ok || num.Kind != contracts.ValueNumber {
			continue
		}
		num.Kind = contracts.ValueKind(u.def.Kind)
		num.Value.Kind, num.Value.Unit = num.Kind, u.def.Unit
		num.Start, num.Raw = start, s[start:num.End]
		num.Rule += "+unit_first"
		return num, next, true
	}
	return contracts.Span{}, i, false
}

func isFormat(r rune) bool { return unicode.Is(unicode.Cf, r) }

func skipGap(s string, pos int) int {
	for pos < len(s) {
		r, w := utf8.DecodeRuneInString(s[pos:])
		if r != ' ' && !isFormat(r) {
			break
		}
		pos += w
	}
	return pos
}

func bracketTail(s string, unitEnd int) bool {
	q := skipGap(s, unitEnd)
	if q >= len(s) {
		return false
	}
	if strings.IndexByte(")]}/", s[q]) >= 0 {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s[q:])
	if q == unitEnd || !unicode.IsLetter(r) {
		return false
	}
	_, heavy := matchAliasAt(s, q, "lượng", false)
	return !heavy
}

func openedBefore(s string, start int) bool {
	for start > 0 {
		r, w := utf8.DecodeLastRuneInString(s[:start])
		if r == ' ' || isFormat(r) {
			start -= w
			continue
		}
		return strings.ContainsRune("([{", r)
	}
	return false
}

func quantityLike(text string) bool {
	return strings.ContainsAny(text, ".,") || len(strings.TrimLeft(text, "-−")) >= 2
}

func (e *Engine) matchTerm(s string, toks []token, i int) (contracts.Span, int, bool) {
	start := toks[i].start
	for _, ta := range e.terms {
		end, ok := matchAliasAt(s, start, ta.alias, false)
		if !ok {
			continue
		}
		conf, rule := 1.0, "term:exact"
		if !strings.EqualFold(s[start:end], ta.alias) {
			conf, rule = 0.9, "term:folded"
		}
		return contracts.Span{
			Kind: contracts.ValueTerm, Raw: s[start:end], Start: start, End: end,
			Value:      contracts.Value{Kind: contracts.ValueTerm, Text: ta.def.Term},
			Confidence: conf, Rule: rule,
		}, tokenAt(toks, end), true
	}
	return contracts.Span{}, i, false
}
