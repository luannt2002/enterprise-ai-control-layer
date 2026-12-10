package normalization

import (
	"slices"
	"strings"
	"unicode"
)

var timeUnits = []struct{ word, unit string }{
	{"ngày", "ngày"}, {"hôm", "ngày"}, {"tuần", "tuần"}, {"tháng", "tháng"}, {"quý", "quý"}, {"năm", "năm"},
	{"giờ", "giờ"}, {"tiếng", "giờ"}, {"phút", "phút"},
}

var periodUnits = []string{"ngày", "tuần", "tháng", "quý", "năm"}

var periodRateWords = []string{"mỗi", "hằng", "hàng", "mọi", "từng"}

var perCountWords = []string{"lần", "buổi", "đợt", "lượt"}

type Asks struct {
	Periods []string

	Duration bool

	HowLong bool
}

func (a Asks) Empty() bool { return len(a.Periods) == 0 && !a.Duration && !a.HowLong }

func Timed(text string) bool {
	s := NFC(text)
	return countsTime(s, wordToks(s))
}

func AsksOf(question string) Asks {
	s := NFC(question)
	toks := wordToks(s)
	var a Asks
	for i, t := range toks {
		if p, ok := ratePeriodAt(s, toks, i); ok && !slices.Contains(a.Periods, p) {
			a.Periods = append(a.Periods, p)
		}
		if _, ok := timeUnitAt(s, t); ok && i > 0 && (isWordAt(s, toks[i-1], "mấy") || (i > 1 && isWordAt(s, toks[i-2], "bao") && isWordAt(s, toks[i-1], "nhiêu"))) {
			a.Duration = true
		}
		if i > 0 && isWordAt(s, toks[i-1], "bao") && isWordAt(s, t, "lâu") {
			a.HowLong = true
		}
	}
	return a
}

func (a Asks) Missing(text string) []string {
	s := NFC(text)
	toks := wordToks(s)
	var out []string
	for _, p := range a.Periods {
		if !carriesPeriod(s, toks, p) && !labelledPeriod(s, toks, p) {
			out = append(out, "kỳ "+p)
		}
	}
	if a.Duration && !countsTime(s, toks) && !hasRate(s, toks) {
		out = append(out, "số kèm đơn vị thời gian")
	}
	return out
}

func wordToks(s string) []token {
	var out []token
	for _, t := range tokenize(s) {
		if t.kind != tokSpace {
			out = append(out, t)
		} else if strings.Contains(t.text, "\n") {
			out = append(out, token{tokSym, "\n", t.start, t.end})
		}
	}
	return out
}

func timeUnitAt(s string, t token) (string, bool) {
	if t.kind != tokWord {
		return "", false
	}
	for _, u := range timeUnits {
		if isWordAt(s, t, u.word) {
			return u.unit, true
		}
	}
	return "", false
}

func ratePeriodAt(s string, toks []token, i int) (string, bool) {
	p, ok := timeUnitAt(s, toks[i])
	if !ok || !slices.Contains(periodUnits, p) || i == 0 {
		return "", false
	}
	prev := toks[i-1]
	switch {
	case slices.ContainsFunc(periodRateWords, func(w string) bool { return isWordAt(s, prev, w) }):
	case prev.kind == tokSym && prev.text == "/":
	case isWordAt(s, prev, "một") && i > 1 && (slices.ContainsFunc(perCountWords, func(w string) bool { return isWordAt(s, toks[i-2], w) }) || isTimeUnit(s, toks[i-2])):
	default:
		return "", false
	}
	return p, true
}

func isTimeUnit(s string, t token) bool { _, ok := timeUnitAt(s, t); return ok }

func clauseBreak(t token) bool { return t.kind == tokSym && strings.Contains(",;.!?:|\n", t.text) }

func carriesPeriod(s string, toks []token, p string) bool {
	digit := false
	for i, t := range toks {
		if clauseBreak(t) {
			digit = false
			continue
		}
		if t.kind == tokNum {
			digit = true
			continue
		}
		if u, ok := timeUnitAt(s, t); !ok || u != p {
			continue
		}
		if q, ok := ratePeriodAt(s, toks, i); (ok && q == p) || digit {
			return true
		}
		for k := i - 1; k >= 0 && k >= i-2; k-- {
			if isWordAt(s, toks[k], "trong") {
				return true
			}
			if !isWordAt(s, toks[k], "một") && !isWordAt(s, toks[k], "mỗi") {
				break
			}
		}
	}
	return false
}

func hasRate(s string, toks []token) bool {
	for i := range toks {
		if _, ok := ratePeriodAt(s, toks, i); ok {
			return true
		}
	}
	return false
}

var deadlineWords = []string{"trước", "sau", "vòng", "hạn", "trong"}

func labelledPeriod(s string, toks []token, p string) bool {
	for i, t := range toks {
		if u, ok := timeUnitAt(s, t); !ok || u != p {
			continue
		}
		for j := i + 1; j+1 < len(toks); j++ {
			if t := toks[j]; t.kind == tokSym && strings.Contains(".!?\n", t.text) {
				break
			}
			_, word := lookupNumberWord(toks[j].text)
			if (toks[j].kind != tokNum && !(word && toks[j].kind == tokWord)) || !isTimeUnit(s, toks[j+1]) {
				continue
			}
			lead := false
			for k := j - 1; k >= 0 && k >= j-3; k-- {
				lead = lead || slices.ContainsFunc(deadlineWords, func(w string) bool { return isWordAt(s, toks[k], w) })
			}
			if !lead {
				return true
			}
		}
	}
	return false
}

func countsTime(s string, toks []token) bool {
	for i := 1; i < len(toks); i++ {
		t, prev := toks[i], toks[i-1]
		glued := prev.kind == tokNum && t.kind == tokWord && t.start == prev.end && strings.EqualFold(t.text, "h")
		if !glued && !isTimeUnit(s, t) {
			continue
		}
		if prev.kind == tokNum {
			return true
		}
		if _, ok := lookupNumberWord(prev.text); ok && prev.kind == tokWord {
			return true
		}
	}
	return false
}

var questionWords = []string{"bao lâu", "bao nhiêu", "bao giờ", "khi nào", "lúc nào", "thế nào", "ra sao", "tại sao", "vì sao", "ở đâu", "ai", "mấy", "gì", "nào"}

var accentedOnly = []string{"mấy", "gì", "nào"}

const minAskTokens = 4

const minTopicWords = 3

const maxQuestions = 3

func topicWords(seg string) []string {
	end := len(seg)
	for _, q := range []string{"bao nhiêu", "mấy"} {
		for _, sp := range PhraseSpans(seg, q) {
			if !slices.Contains(accentedOnly, q) || hasDiacritic(seg[sp[0]:sp[1]]) {
				end = min(end, sp[0])
			}
		}
	}
	return ContentWords(seg[:end])
}

func lacksSubject(prev, seg string) bool {
	return asksWhich(prev) && !asksWhich(seg) && len(topicWords(seg)) < minTopicWords
}

func asksWhich(seg string) bool {
	for _, w := range []string{"nào", "gì"} {
		for _, sp := range PhraseSpans(seg, w) {
			ws, we := wordBefore(seg, sp[0])
			if hasDiacritic(seg[sp[0]:sp[1]]) && !slices.Contains([]string{"khi", "lúc", "thế"}, strings.ToLower(seg[ws:we])) {
				return true
			}
		}
	}
	return false
}

func askingClause(seg string) bool {
	for _, w := range questionWords {
		for _, sp := range PhraseSpans(seg, w) {
			if !slices.Contains(accentedOnly, w) || hasDiacritic(seg[sp[0]:sp[1]]) {
				return true
			}
		}
	}
	toks := wordToks(seg)
	n := len(toks)
	for n > 0 && toks[n-1].kind == tokSym {
		n--
	}
	if n < 2 || !isWordAt(seg, toks[n-1], "không") {
		return false
	}
	return slices.ContainsFunc(toks[:n-1], func(t token) bool { return isWordAt(seg, t, "có") })
}

func SplitQuestions(text string) []string {
	s := NFC(text)
	var segs []string
	start := 0
	cut := func(end int) {
		if seg := strings.TrimSpace(s[start:end]); seg != "" {
			segs = append(segs, seg)
		}
	}
	for _, t := range wordToks(s) {
		switch {
		case t.kind == tokSym && (t.text == "," || t.text == ";"):
			cut(t.start)
			start = t.end
		case t.kind == tokSym && t.text == "?":
			cut(t.end)
			start = t.end
		case isWordAt(s, t, "và"):
			cut(t.start)
			start = t.end
		}
	}
	cut(len(s))
	var ctx, asks []string
	for _, seg := range segs {
		switch {
		case askingClause(seg):
			if len(wordToks(strings.TrimRightFunc(seg, unicode.IsPunct))) < minAskTokens || len(asks) > 0 && lacksSubject(asks[len(asks)-1], seg) {
				return nil
			}
			asks = append(asks, seg)
		case len(asks) > 0:
			return nil
		default:
			ctx = append(ctx, seg)
		}
	}
	if len(asks) < 2 || len(asks) > maxQuestions {
		return nil
	}
	if len(ctx) > 0 {
		head := strings.Join(ctx, ", ") + ", "
		for i := range asks {
			asks[i] = head + asks[i]
		}
	}
	return asks
}

var functionWords, functionFolded = map[string]bool{}, map[string]bool{}

func init() {
	for _, w := range strings.Fields("là gì nào bao nhiêu mấy thế sao có không được của cho các những và với thì theo về trong khi nếu ai ở đâu này đó " +
		"phải cần làm như một để từ đến tôi em anh chị ạ vậy nhé hay hoặc bị đã sẽ đang rồi ra lại muốn hỏi xin biết tại hiện " +

		"mn bn ko hok huhu z vs ok e") {
		functionWords[w], functionFolded[Fold(w)] = true, true
	}

	for _, w := range strings.Fields("ơi nhỉ bạn hông") {
		functionWords[w] = true
	}
}

func isFunctionWord(w string) bool {
	if f := Fold(w); f == w {
		return functionFolded[f]
	}
	return functionWords[w]
}

func ContentWords(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(NFC(s)), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if !isFunctionWord(w) && !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

func CoveredBy(words []string, text string) int {
	exact, folded := map[string]bool{}, map[string]bool{}
	for _, w := range ContentWords(text) {
		exact[w], folded[Fold(w)] = true, true
	}
	n := 0
	for _, w := range words {
		if exact[w] || (Fold(w) == w && folded[w]) {
			n++
		}
	}
	return n
}
