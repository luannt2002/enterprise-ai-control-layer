package normalization

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (e *Engine) matchMultiplier(s string, pos int) (end int, factor *big.Rat, frac *big.Rat, ok bool) {
	starts := []int{pos}
	if p := skipGap(s, pos); p > pos {
		starts = append(starts, p)
	}
	for _, p := range starts {
		for _, m := range e.allMults {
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
					return d, m.factorRat, new(big.Rat).SetFrac(num, den), true
				}
				continue
			}
			if isBoundaryAfter(s, mEnd) {
				return mEnd, m.factorRat, new(big.Rat), true
			}
		}
	}
	return 0, nil, nil, false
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
					mins := int64((s[uEnd]-'0')*10 + (s[uEnd+1] - '0'))
					if mins < 60 {
						min := new(big.Rat).SetFrac64(mins, 60)
						return uEnd + 2, u.def, min, true
					}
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
		p := skipSlashDenominator(s, uEnd)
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

func skipSlashDenominator(s string, p int) int {
	if p >= len(s) || s[p] != '/' {
		return p
	}
	q := p + 1
	for q < len(s) {
		r, w := utf8.DecodeRuneInString(s[q:])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			break
		}
		q += w
	}
	if q > p+1 {
		return q
	}
	return p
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
