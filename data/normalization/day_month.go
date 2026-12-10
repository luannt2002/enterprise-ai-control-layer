package normalization

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func afterRatioWord(s string, start int) bool {
	ls, le := wordBefore(s, start)
	ts, te := wordBefore(s, ls)
	return ratioWord(s[ts:te], s[ls:le])
}

func gluedBefore(s string, start int) bool {
	prev, w := utf8.DecodeLastRuneInString(s[:start])
	if w == 0 || !strings.ContainsRune("-–/._", prev) {
		return false
	}
	before, bw := utf8.DecodeLastRuneInString(s[:start-w])
	if bw == 0 {
		return false
	}
	return unicode.IsLetter(before) || unicode.Is(unicode.Mn, before) || (prev == '/' && unicode.IsDigit(before))
}

func gatherDate(toks []token, i int, spaced bool) (parts, seps []string, j int) {
	j = i
	for j < len(toks) && toks[j].kind == tokNum {
		parts = append(parts, toks[j].text)
		k := j + 1
		if spaced && k < len(toks) && toks[k].kind == tokSpace {
			k++
		}
		if k < len(toks) && toks[k].kind == tokSym && (toks[k].text == "/" || (toks[k].text == "-" && k == j+1)) {
			n := k + 1
			if spaced && toks[k].text == "/" && n < len(toks) && toks[n].kind == tokSpace {
				n++
			}
			if n < len(toks) && toks[n].kind == tokNum {
				seps = append(seps, toks[k].text)
				j = n
				continue
			}
		}
		j++
		break
	}
	return parts, seps, j
}

func splitDotted(text string) []string {
	if !strings.Contains(text, ".") || strings.Contains(text, ",") {
		return nil
	}
	sub := strings.Split(text, ".")
	if len(sub) < 2 || len(sub) > 3 {
		return nil
	}
	for k, p := range sub {
		maxLen := 2
		if len(sub) == 3 && k == 2 {
			maxLen = 4
		}
		if p == "" || len(p) > maxLen || strings.Trim(p, "0123456789") != "" {
			return nil
		}
	}
	return sub
}

func matchDayMonth(s string, toks []token, i int, now time.Time) (sp contracts.Span, next int, ok bool, bad contracts.Span) {
	none := func() (contracts.Span, int, bool, contracts.Span) {
		return contracts.Span{}, i, false, contracts.Span{}
	}
	start := toks[i].start
	end, found := matchAliasAt(s, start, "ngày", false)
	if !found {
		return none()
	}
	j := skipSpaceToken(toks, tokenAt(toks, end))
	if j >= len(toks) || toks[j].kind != tokNum || !smallInt(toks[j].text) {
		return none()
	}
	d, _ := strconv.Atoi(toks[j].text)
	invalid := func(from, to int) (contracts.Span, int, bool, contracts.Span) {
		a, b := toks[from].start, toks[to-1].end
		if !isBoundaryAfter(s, b) {
			return none()
		}
		return contracts.Span{}, i, false, contracts.Span{Kind: contracts.ValueDate, Raw: s[a:b], Start: a, End: b, Rule: "date:invalid"}
	}
	if m, y, explicit, after, found := monthYearAt(s, toks, skipSpaceToken(toks, j+1)); found {
		t, valid := dayMonthDate(d, m, y, explicit, now)
		if !valid {
			return invalid(j, after)
		}
		if endByte := toks[after-1].end; isBoundaryAfter(s, endByte) {
			return contracts.Span{
				Kind: contracts.ValueDate, Raw: s[start:endByte], Start: start, End: endByte,
				Value: dateValue(t), Confidence: 1, Rule: "date:day_month",
			}, after, true, contracts.Span{}
		}
		return none()
	}
	return matchBorrowedDayMonth(s, toks, i, start, j, d, now, invalid)
}

func matchBorrowedDayMonth(s string, toks []token, i, start, j, d int, now time.Time, invalid func(int, int) (contracts.Span, int, bool, contracts.Span)) (contracts.Span, int, bool, contracts.Span) {
	c := skipSpaceToken(toks, j+1)
	if c >= len(toks) || toks[c].kind != tokWord || !(isWordAt(s, toks[c], "đến") || isWordAt(s, toks[c], "tới")) {
		return contracts.Span{}, i, false, contracts.Span{}
	}
	n := skipSpaceToken(toks, c+1)
	if n >= len(toks) || toks[n].kind != tokWord || !isWordAt(s, toks[n], "ngày") {
		return contracts.Span{}, i, false, contracts.Span{}
	}
	n = skipSpaceToken(toks, n+1)
	if n >= len(toks) || toks[n].kind != tokNum || !smallInt(toks[n].text) {
		return contracts.Span{}, i, false, contracts.Span{}
	}
	m, y, explicit, _, found := monthYearAt(s, toks, skipSpaceToken(toks, n+1))
	if !found {
		return contracts.Span{}, i, false, contracts.Span{}
	}
	t, valid := dayMonthDate(d, m, y, explicit, now)
	if !valid {
		return invalid(j, j+1)
	}
	endByte := toks[j].end
	return contracts.Span{
		Kind: contracts.ValueDate, Raw: s[start:endByte], Start: start, End: endByte,
		Value: dateValue(t), Confidence: 1, Rule: "date:day_borrowed",
	}, j + 1, true, contracts.Span{}
}

func monthYearAt(s string, toks []token, k int) (month, year int, explicitYear bool, after int, ok bool) {
	if k >= len(toks) || toks[k].kind != tokWord || !isWordAt(s, toks[k], "tháng") {
		return 0, 0, false, k, false
	}
	j := skipSpaceToken(toks, k+1)
	if j >= len(toks) || toks[j].kind != tokNum || !smallInt(toks[j].text) {
		return 0, 0, false, k, false
	}
	month, _ = strconv.Atoi(toks[j].text)
	after = j + 1
	isYear := func(t token) bool {
		return t.kind == tokNum && len(t.text) == 4 && strings.Trim(t.text, "0123456789") == ""
	}
	if after+1 < len(toks) && toks[after].kind == tokSym && toks[after].text == "/" && isYear(toks[after+1]) {
		return month, atoiOrZero(toks[after+1].text), true, after + 2, true
	}
	if w := skipSpaceToken(toks, after); w < len(toks) && toks[w].kind == tokWord && isWordAt(s, toks[w], "năm") {
		if n := skipSpaceToken(toks, w+1); n < len(toks) && isYear(toks[n]) {
			return month, atoiOrZero(toks[n].text), true, n + 1, true
		}
	}
	return month, year, explicitYear, after, true
}

func dayMonthDate(d, m, y int, explicitYear bool, now time.Time) (time.Time, bool) {
	if m < 1 || m > 12 || d < 1 || d > 31 {
		return time.Time{}, false
	}
	if !explicitYear {
		y = now.Year()
		if time.Date(y, time.Month(m), d, 0, 0, 0, 0, now.Location()).After(day(now)) {
			y--
		}
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, now.Location())
	return t, t.Day() == d
}

func badDate(s string, toks []token, i, j int) contracts.Span {
	start, end := toks[i].start, toks[j-1].end
	if !isBoundaryAfter(s, end) {
		return contracts.Span{}
	}
	return contracts.Span{Kind: contracts.ValueDate, Raw: s[start:end], Start: start, End: end, Rule: "date:invalid"}
}
