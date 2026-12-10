package normalization

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

var timePrepositions = []string{"từ", "lúc", "đến", "tới", "khoảng lúc", "bắt đầu"}

var durationVerbs = []string{"chạy", "làm", "hoạt động", "mất", "trong", "tổng"}

var dayParts = map[string]int{"sáng": 0, "trưa": 0, "chiều": 12, "tối": 12, "đêm": 12}

var relativeDates = []struct {
	phrase  string
	resolve func(now time.Time) (from, to time.Time)
}{
	{"hôm nay", func(n time.Time) (time.Time, time.Time) { return day(n), day(n) }},
	{"bữa nay", func(n time.Time) (time.Time, time.Time) { return day(n), day(n) }},
	{"hôm qua", func(n time.Time) (time.Time, time.Time) { d := day(n).AddDate(0, 0, -1); return d, d }},
	{"hqua", func(n time.Time) (time.Time, time.Time) { d := day(n).AddDate(0, 0, -1); return d, d }},
	{"hôm kia", func(n time.Time) (time.Time, time.Time) { d := day(n).AddDate(0, 0, -2); return d, d }},
	{"ngày mai", func(n time.Time) (time.Time, time.Time) { d := day(n).AddDate(0, 0, 1); return d, d }},
	{"tuần này", func(n time.Time) (time.Time, time.Time) { s := weekStart(n); return s, s.AddDate(0, 0, 6) }},
	{"tuần trước", func(n time.Time) (time.Time, time.Time) {
		s := weekStart(n).AddDate(0, 0, -7)
		return s, s.AddDate(0, 0, 6)
	}},
	{"tháng này", func(n time.Time) (time.Time, time.Time) { return monthRange(n.Year(), int(n.Month()), n.Location()) }},
	{"tháng trước", func(n time.Time) (time.Time, time.Time) {
		p := time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, n.Location()).AddDate(0, -1, 0)
		return monthRange(p.Year(), int(p.Month()), n.Location())
	}},
	{"năm nay", func(n time.Time) (time.Time, time.Time) {
		return time.Date(n.Year(), 1, 1, 0, 0, 0, 0, n.Location()), time.Date(n.Year(), 12, 31, 0, 0, 0, 0, n.Location())
	}},
}

func day(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func weekStart(t time.Time) time.Time {
	d := day(t)
	offset := (int(d.Weekday()) + 6) % 7
	return d.AddDate(0, 0, -offset)
}

func monthRange(year, month int, loc *time.Location) (time.Time, time.Time) {
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
	return from, from.AddDate(0, 1, -1)
}

func dateValue(t time.Time) contracts.Value {
	return contracts.Value{Kind: contracts.ValueDate, Text: t.Format("2006-01-02")}
}

func periodValue(from, to time.Time) contracts.Value {
	if from.Equal(to) {
		return dateValue(from)
	}
	return contracts.Value{Kind: contracts.ValuePeriod, Text: from.Format("2006-01-02") + "/" + to.Format("2006-01-02")}
}

func matchRelativeDate(s string, toks []token, i int, now time.Time) (contracts.Span, int, bool) {
	start := toks[i].start
	for _, rd := range relativeDates {
		end, ok := matchAliasAt(s, start, rd.phrase, false)
		if !ok {
			continue
		}
		from, to := rd.resolve(now)
		return contracts.Span{
			Kind: valueKindOf(from, to), Raw: s[start:end], Start: start, End: end,
			Value: periodValue(from, to), Confidence: 1, Rule: "date:relative",
		}, tokenAt(toks, end), true
	}

	month, year, explicitYear, after, ok := monthYearAt(s, toks, i)
	if !ok || month < 1 || month > 12 {
		return contracts.Span{}, i, false
	}

	if !explicitYear {
		year = now.Year()
		if month > int(now.Month()) {
			year--
		}
	}
	from, to := monthRange(year, month, now.Location())
	endByte := toks[after-1].end
	return contracts.Span{
		Kind: contracts.ValuePeriod, Raw: s[start:endByte], Start: start, End: endByte,
		Value: periodValue(from, to), Confidence: 1, Rule: "date:month",
	}, after, true
}

func valueKindOf(from, to time.Time) contracts.ValueKind {
	if from.Equal(to) {
		return contracts.ValueDate
	}
	return contracts.ValuePeriod
}

func matchNumericDate(s string, toks []token, i int, now time.Time) (sp contracts.Span, next int, ok bool, bad contracts.Span) {
	none := func() (contracts.Span, int, bool, contracts.Span) {
		return contracts.Span{}, i, false, contracts.Span{}
	}
	if gluedBefore(s, toks[i].start) {
		return none()
	}
	ctx := afterDayWord(s, toks, i)
	parts, seps, j := gatherDate(toks, i, ctx)
	if len(parts) == 1 {
		if sub := splitDotted(parts[0]); sub != nil {
			parts, seps = sub, make([]string, len(sub)-1)
			for k := range seps {
				seps[k] = "."
			}
		}
	}
	if len(parts) < 2 || len(parts) > 3 {
		return none()
	}
	for _, p := range parts {
		if strings.ContainsAny(p, ".,") {
			return none()
		}
	}
	atoi := func(x string) int { v, _ := strconv.Atoi(x); return v }
	var y, m, d, yearDigits int
	switch {
	case len(parts) == 3 && len(parts[0]) == 4:
		y, m, d, yearDigits = atoi(parts[0]), atoi(parts[1]), atoi(parts[2]), 4
	case len(parts) == 3 && len(parts[2]) == 4:
		d, m, y, yearDigits = atoi(parts[0]), atoi(parts[1]), atoi(parts[2]), 4
	case len(parts) == 3 && smallInt(parts[0]) && smallInt(parts[1]) && smallInt(parts[2]) && len(parts[2]) == 2 &&
		seps[0] == seps[1] && (seps[0] != "-" || ctx):
		d, m, y, yearDigits = atoi(parts[0]), atoi(parts[1]), 2000+atoi(parts[2]), 2
	case len(parts) == 2 && (seps[0] == "/" || ctx):
		d, m, y = atoi(parts[0]), atoi(parts[1]), now.Year()
		if time.Date(y, time.Month(m), d, 0, 0, 0, 0, now.Location()).After(day(now)) {
			y--
		}
	default:
		return none()
	}

	loose := ctx && yearDigits != 4 && (seps[0] != "/" || strings.Contains(s[toks[i].start:toks[j-1].end], " "))
	rule := "date:numeric"
	if loose {
		rule += ":ctx"
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, now.Location())
	if m < 1 || m > 12 || d < 1 || d > 31 || t.Day() != d {
		if !dateLike(d, m, yearDigits, ctx) {
			return none()
		}
		b := badDate(s, toks, i, j)
		if loose && b.Rule != "" {
			b.Rule += ":ctx"
		}
		return contracts.Span{}, i, false, b
	}
	start, end := toks[i].start, toks[j-1].end
	if !isBoundaryAfter(s, end) {
		return none()
	}
	return contracts.Span{
		Kind: contracts.ValueDate, Raw: s[start:end], Start: start, End: end,
		Value: dateValue(t), Confidence: 1, Rule: rule,
	}, j, true, contracts.Span{}
}

func dateLike(d, m, yearDigits int, ctx bool) bool {
	switch {
	case d >= 1 && d <= 31 && m >= 1 && m <= 12:
		return true
	case d >= 1 && d <= 12 && m >= 13 && m <= 31:
		return true
	case d >= 32 && d <= 39 && m >= 1 && m <= 12:
		return true
	}
	return (ctx || yearDigits == 4) && d >= 0 && d <= 99 && m >= 0 && m <= 99
}

var rateWords = []string{"mỗi", "hàng", "mọi", "từng", "một", "cứ"}

func afterDayWord(s string, toks []token, i int) bool {
	k := i - 1
	if k >= 0 && toks[k].kind == tokSpace {
		k--
	}
	if k < 0 || toks[k].kind != tokWord {
		return false
	}
	if _, ok := matchAliasAt(s, toks[k].start, "ngày", false); !ok {
		return false
	}
	p := k - 1
	if p >= 0 && toks[p].kind == tokSpace {
		p--
	}
	if p >= 0 && toks[p].kind == tokWord && slices.ContainsFunc(rateWords, func(w string) bool { return isWordAt(s, toks[p], w) }) {
		return false
	}
	return true
}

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
		max := 2
		if len(sub) == 3 && k == 2 {
			max = 4
		}
		if p == "" || len(p) > max || strings.Trim(p, "0123456789") != "" {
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

	c := skipSpaceToken(toks, j+1)
	if c >= len(toks) || toks[c].kind != tokWord || !(isWordAt(s, toks[c], "đến") || isWordAt(s, toks[c], "tới")) {
		return none()
	}
	n := skipSpaceToken(toks, c+1)
	if n >= len(toks) || toks[n].kind != tokWord || !isWordAt(s, toks[n], "ngày") {
		return none()
	}
	n = skipSpaceToken(toks, n+1)
	if n >= len(toks) || toks[n].kind != tokNum || !smallInt(toks[n].text) {
		return none()
	}
	m, y, explicit, _, found := monthYearAt(s, toks, skipSpaceToken(toks, n+1))
	if !found {
		return none()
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
	switch {
	case after+1 < len(toks) && toks[after].kind == tokSym && toks[after].text == "/" && isYear(toks[after+1]):
		year, explicitYear, after = atoiOrZero(toks[after+1].text), true, after+2
	default:
		if w := skipSpaceToken(toks, after); w < len(toks) && toks[w].kind == tokWord && isWordAt(s, toks[w], "năm") {
			if n := skipSpaceToken(toks, w+1); n < len(toks) && isYear(toks[n]) {
				year, explicitYear, after = atoiOrZero(toks[n].text), true, n+1
			}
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

func skipSpaceToken(toks []token, k int) int {
	if k < len(toks) && toks[k].kind == tokSpace {
		return k + 1
	}
	return k
}

func isWordAt(s string, t token, word string) bool {
	end, ok := matchAliasAt(s, t.start, word, false)
	return ok && end == t.end
}

func atoiOrZero(x string) int { v, _ := strconv.Atoi(x); return v }

func smallInt(p string) bool { return p != "" && len(p) <= 2 && strings.Trim(p, "0123456789") == "" }

func badDate(s string, toks []token, i, j int) contracts.Span {
	start, end := toks[i].start, toks[j-1].end
	if !isBoundaryAfter(s, end) {
		return contracts.Span{}
	}
	return contracts.Span{Kind: contracts.ValueDate, Raw: s[start:end], Start: start, End: end, Rule: "date:invalid"}
}

func matchClock(s string, toks []token, i int) (contracts.Span, int, bool) {
	if toks[i].kind != tokNum || strings.ContainsAny(toks[i].text, ".,") {
		return contracts.Span{}, i, false
	}
	hour, err := strconv.Atoi(toks[i].text)
	if err != nil || hour > 24 {
		return contracts.Span{}, i, false
	}
	j := i + 1
	minute := 0
	hasMinute := false
	switch {
	case j < len(toks) && toks[j].kind == tokWord && (strings.EqualFold(toks[j].text, "h") || strings.EqualFold(toks[j].text, "g")) && toks[j].start == toks[i].end:
		j++
		if j < len(toks) && toks[j].kind == tokNum && toks[j].start == toks[j-1].end && len(toks[j].text) == 2 {
			minute, _ = strconv.Atoi(toks[j].text)
			hasMinute = true
			j++
		}
	case j+1 < len(toks) && toks[j].kind == tokSym && toks[j].text == ":" && toks[j+1].kind == tokNum && len(toks[j+1].text) == 2:
		minute, _ = strconv.Atoi(toks[j+1].text)
		hasMinute = true
		j += 2

		return clockSpan(s, toks, i, j, hour, minute, "time:colon")
	default:
		return contracts.Span{}, i, false
	}
	if minute > 59 {
		return contracts.Span{}, i, false
	}
	end := toks[j-1].end
	if !isBoundaryAfter(s, end) {
		return contracts.Span{}, i, false
	}

	k := j
	if k < len(toks) && toks[k].kind == tokSpace {
		k++
	}
	if k < len(toks) && toks[k].kind == tokWord {
		for part, shift := range dayParts {
			if e, ok := matchAliasAt(s, toks[k].start, part, false); ok {
				h := hour
				if shift > 0 && h < 12 {
					h += shift
				}
				sp, _, _ := clockSpan(s, toks, i, j, h, minute, "time:daypart")
				sp.End, sp.Raw = e, s[toks[i].start:e]
				return sp, tokenAt(toks, e), true
			}
		}
	}
	prev := previousWords(s, toks, i, 2)
	for _, v := range durationVerbs {
		if strings.HasSuffix(prev, v) {
			return contracts.Span{}, i, false
		}
	}
	for _, p := range timePrepositions {
		if strings.HasSuffix(prev, p) {
			return clockSpan(s, toks, i, j, hour, minute, "time:preposition")
		}
	}
	if hasMinute {
		return clockSpan(s, toks, i, j, hour, minute, "time:minutes")
	}
	return contracts.Span{}, i, false
}

func clockSpan(s string, toks []token, i, j, hour, minute int, rule string) (contracts.Span, int, bool) {
	if hour == 24 {
		hour = 0
	}
	start, end := toks[i].start, toks[j-1].end
	return contracts.Span{
		Kind: contracts.ValueTime, Raw: s[start:end], Start: start, End: end,
		Value:      contracts.Value{Kind: contracts.ValueTime, Text: fmt.Sprintf("%02d:%02d", hour, minute)},
		Confidence: 1, Rule: rule,
	}, j, true
}

func previousWords(s string, toks []token, i, n int) string {
	var words []string
	for k := i - 1; k >= 0 && len(words) < n; k-- {
		if toks[k].kind == tokWord {
			words = append([]string{strings.ToLower(toks[k].text)}, words...)
			continue
		}
		if toks[k].kind == tokSpace {
			continue
		}
		break
	}
	return strings.Join(words, " ")
}

func tokenAt(toks []token, b int) int {
	for k, t := range toks {
		if t.start >= b {
			return k
		}
	}
	return len(toks)
}
