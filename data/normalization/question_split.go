package normalization

import (
	"slices"
	"strings"
	"unicode"
)

var questionWords = []string{"bao lâu", "bao nhiêu", "bao giờ", "khi nào", "lúc nào", "thế nào", "ra sao", "tại sao", "vì sao", "ở đâu", "ai", "mấy", "gì", "nào"}

var accentedOnly = map[string]bool{"mấy": true, "gì": true, "nào": true}

const (
	minAskTokens  = 4
	minTopicWords = 3
	maxQuestions  = 3
)

func topicWords(seg string) []string {
	end := len(seg)
	for _, q := range []string{"bao nhiêu", "mấy"} {
		for _, sp := range PhraseSpans(seg, q) {
			if !accentedOnly[q] || hasDiacriticNFC(seg[sp[0]:sp[1]]) {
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
			if hasDiacriticNFC(seg[sp[0]:sp[1]]) && !slices.Contains([]string{"khi", "lúc", "thế"}, strings.ToLower(seg[ws:we])) {
				return true
			}
		}
	}
	return false
}

func askingClause(seg string) bool {
	for _, w := range questionWords {
		for _, sp := range PhraseSpans(seg, w) {
			if !accentedOnly[w] || hasDiacriticNFC(seg[sp[0]:sp[1]]) {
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
