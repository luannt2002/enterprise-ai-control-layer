package validation

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	KindAsked    = "người hỏi đưa"
	KindComputed = "tính ra"
)

type NumberKind struct {
	Raw    string
	Kind   string
	Detail string
}

type AskedNumber struct {
	Raw, Number, Unit string
	Before, After     []string
	PercentColumn     bool
}

func numberAt(raw string, sp contracts.Span) AskedNumber {
	key, end := unitKey(raw, sp)
	return AskedNumber{Raw: sp.Raw, Number: sp.Value.Number, Unit: key, Before: before(raw, sp.Start), After: after(raw, end)}
}

func TypedFidelity(norm *normalization.Engine, draft contracts.Draft, pkg contracts.ContextPackage, asked []AskedNumber,
	now time.Time, ignore ...string) ([]contracts.Violation, []NumberKind) {

	return fidelity(norm, draft, pkg, ignore, &numberKinds{asked: asked}, now)
}

type numberKinds struct {
	asked    []AskedNumber
	evidence []AskedNumber
	raw      string
	results  map[int]string
	operands map[int]string
}

func (k *numberKinds) kind(got contracts.NormalizedInput, i int) (NumberKind, bool) {
	if k == nil {
		return NumberKind{}, false
	}
	sp := got.Spans[i]
	if expr, ok := k.results[i]; ok {
		return NumberKind{Raw: sp.Raw, Kind: KindComputed, Detail: expr}, true
	}
	if d, ok := k.operands[i]; ok {
		return NumberKind{Raw: sp.Raw, Kind: KindAsked, Detail: d}, true
	}

	key, end := unitKey(got.Raw, sp)
	pre, post := before(got.Raw, sp.Start), after(got.Raw, end)
	within := func(ws, phrase []string) bool {
		return !slices.ContainsFunc(ws, func(w string) bool { return !slices.Contains(phrase, w) })
	}
	for _, a := range k.asked {
		if a.Unit == key && decimal.Equal(a.Number, sp.Value.Number) && len(a.Before) > 0 && slices.Contains(pre, a.Before[0]) &&
			within(pre, a.Before) && within(post, a.After) && !k.contradicted(sp.Value.Number, key, pre) {
			return NumberKind{Raw: sp.Raw, Kind: KindAsked, Detail: "khớp " + contracts.Quote(a.Raw) + " của câu hỏi"}, true
		}
	}
	return NumberKind{}, false
}

func (k *numberKinds) contradicted(number, key string, pre []string) bool {
	return slices.ContainsFunc(k.evidence, func(e AskedNumber) bool {
		return e.Unit == key && len(e.Before) > 0 && e.Before[len(e.Before)-1] == pre[len(pre)-1] && !decimal.Equal(e.Number, number)
	})
}

func match(ns []AskedNumber, number, unit string) (AskedNumber, bool) {
	for _, a := range ns {
		if a.Unit == unit && decimal.Equal(a.Number, number) {
			return a, true
		}
	}
	return AskedNumber{}, false
}

func unitKey(raw string, sp contracts.Span) (string, int) {
	if sp.Value.Unit != "" {
		n := unitRest(raw[sp.End:])
		return sp.Value.Unit + normalization.Fold(strings.ToLower(raw[sp.End:sp.End+n])), sp.End + n
	}
	w, n := wordAfter(raw[sp.End:])
	return w, sp.End + n
}

func wordAfter(s string) (string, int) {
	t := strings.TrimLeft(s, " ")
	r, w := utf8.DecodeRuneInString(t)
	switch {
	case r == '%' || r == '‰':
		return string(r), len(s) - len(t) + w
	case unicode.Is(unicode.So, r) || unicode.IsLetter(r):
		n := w + unitRest(t[w:])
		if len(normalization.ContentWords(t[:n])) == 0 && !unicode.Is(unicode.So, r) {
			return "", 0
		}
		return normalization.Fold(strings.ToLower(t[:n])), len(s) - len(t) + n
	}
	return "", 0
}

func unitRest(s string) int {
	n := 0
	for n < len(s) {
		r, w := utf8.DecodeRuneInString(s[n:])
		if next, _ := utf8.DecodeRuneInString(s[n+w:]); r == '/' && unicode.IsLetter(next) ||
			unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r) || unicode.Is(unicode.So, r) {
			n += w
			continue
		}
		break
	}
	if c, w := utf8.DecodeRuneInString(s[min(n+1, len(s)):]); strings.HasPrefix(s[n:], " ") && unicode.IsUpper(c) && c != 'X' {
		if d, _ := utf8.DecodeRuneInString(s[n+1+w:]); !isWordRune(d) {
			n += 1 + w
		}
	}
	return n
}

var gluedUnit = regexp.MustCompile(`(\d+(?:,\d+)?)(\p{Ll}+)`)

var yesNoMarks = []string{"không", "ko", "k", "hông", "hok", "hem", "chưa", "chứ", "à", "ư", "hả", "nhỉ", "chăng", "có phải", "hay", "hoặc"}

var questionWords = []string{"bao nhiêu", "bao lâu", "bao giờ", "sao", "mấy", "gì", "nào"}

var accentedOnly = []string{"mấy", "gì", "nào", "à", "ư"}

var connectives = []string{"mà", "thì", "nhưng", "còn", "nên", "vì", "nếu", "khi", "và", "hay", "hoặc"}

func AskedNumbers(q contracts.NormalizedInput, skip [][2]int) []AskedNumber {
	premise := premiseSentences(q.Raw)
	touches := func(s, e int, rs [][2]int) bool {
		return slices.ContainsFunc(rs, func(r [2]int) bool { return s < r[1] && e > r[0] })
	}
	inPremise := func(s, e int) bool {
		return slices.ContainsFunc(premise, func(r [2]int) bool { return s >= r[0] && e <= r[1] })
	}
	var out []AskedNumber
	var taken [][2]int
	for _, sp := range q.Spans {
		taken = append(taken, [2]int{sp.Start, sp.End})
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
			if !touches(sp.Start, sp.End, skip) && inPremise(sp.Start, sp.End) {
				out = append(out, numberAt(q.Raw, sp))
			}
		}
	}
	for _, m := range gluedUnit.FindAllStringSubmatchIndex(q.Raw, -1) {
		s, e := m[0], m[1]+unitRest(q.Raw[m[1]:])
		prev, _ := utf8.DecodeLastRuneInString(q.Raw[:s])
		next, _ := utf8.DecodeRuneInString(q.Raw[e:])
		if s > 0 && (isWordRune(prev) || prev == '.' || prev == ',') || e < len(q.Raw) && isWordRune(next) ||
			touches(s, e, taken) || touches(s, e, skip) || !inPremise(s, e) {
			continue
		}
		if n, ok := decimal.Canonical(strings.Replace(q.Raw[m[2]:m[3]], ",", ".", 1)); ok {
			out = append(out, AskedNumber{Raw: q.Raw[s:e], Number: n, Unit: normalization.Fold(strings.ToLower(q.Raw[m[4]:e])), Before: before(q.Raw, s),
				After: after(q.Raw, e)})
		}
	}
	return out
}

func premiseSentences(raw string) [][2]int {
	var out [][2]int
	start := 0
	for i, r := range raw + "\n" {
		if r == '?' || r == '!' || r == ';' || r == '\n' || r == '.' && !betweenDigits(raw, i) {
			end := min(i, len(raw))
			if s := raw[start:end]; asksContent(s) && !echoSao(s) && !slices.ContainsFunc(yesNoMarks, func(w string) bool { return hasWord(s, w) }) {
				out = append(out, [2]int{start, end})
			}
			start = i + 1
		}
	}
	return out
}

func asksContent(s string) bool {
	return slices.ContainsFunc(questionWords, func(w string) bool { return hasWord(s, w) })
}

func echoSao(s string) bool {
	s = normalization.NFC(s)
	return slices.ContainsFunc(normalization.PhraseSpans(s, "sao"), func(sp [2]int) bool {
		prev := strings.FieldsFunc(s[:sp[0]], func(r rune) bool { return !isWordRune(r) })
		next, _ := utf8.DecodeRuneInString(strings.TrimLeft(s[sp[1]:], " "))
		return !isWordRune(next) && (len(prev) == 0 || !slices.ContainsFunc([]string{"thì", "vì", "tại", "làm"}, func(w string) bool {
			return normalization.ContainsPhrase(prev[len(prev)-1], w)
		}))
	})
}
