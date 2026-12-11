package validation

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"golang.org/x/text/unicode/norm"
)

func TypedClaims(norm *normalization.Engine, claims []contracts.Claim, pkg contracts.ContextPackage, now time.Time) []contracts.Violation {
	var out []contracts.Violation
	bad := func(code, detail string) {
		out = append(out, contracts.Violation{Validator: "typed_claims", Code: code, Severity: contracts.SeverityS1, Detail: detail})
	}
	var docs []string
	for _, c := range claims {
		switch c.Kind {
		case contracts.ClaimEvidence:
			docs = append(docs, c.Text)
			out = append(out, Fidelity(norm, contracts.Draft{Text: c.Text}, pkg, nil, now)...)
		case contracts.ClaimExpert:
			if HasNumber(norm, c.Text, now) {
				bad("EXPERT_NUMBER", fmt.Sprintf("ý kiến thức nghề %s mang số / mã / từ chỉ số không có nguồn (P4)", contracts.Quote(c.Text)))
			}
		default:
			bad("CLAIM_KIND", fmt.Sprintf("ý %s không khai kiểu hợp lệ (%q)", contracts.Quote(c.Text), c.Kind))
		}
	}

	if len(docs) > 1 {
		for _, v := range Fidelity(norm, contracts.Draft{Text: strings.Join(docs, " ")}, pkg, nil, now) {
			if !slices.ContainsFunc(out, func(o contracts.Violation) bool { return o.Code == v.Code && o.Detail == v.Detail }) {
				out = append(out, v)
			}
		}
	}
	return out
}

var numberWords = []string{"một", "hai", "ba", "bốn", "năm", "lăm", "nhăm", "sáu", "bảy", "bẩy", "tám", "chín", "mười", "mươi", "mốt", "chục", "trăm",
	"nghìn", "ngàn", "vạn", "triệu", "tỷ", "tỉ", "rưỡi", "nửa", "đôi"}

var otherMeaning = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`
		hài hái hải hãi hại   bà bá bả bã bạ   bồn bổn bộn bôn bon   nằm nắm nặm nam   lắm lặm lam   nhằm nhắm nhặm nham   sau   bay bày
		bây bầy bấy bẫy bậy   tam tàm tạm   chỉn   chúc   trắm   ngan ngán ngạn   triều triêu   ty tý tỳ tỵ   ti tí tì tị   rươi rưới rượi
		nữa nứa   đối đồi đổi đỗi đội   van ván vàn vãn   khống khổng   từ tứ tử tự tu`) {
		m[w] = true
	}
	return m
}()

var notNumber = []string{"tỷ lệ", "tỉ lệ", "tỷ trọng", "tỉ trọng", "tỷ số", "tỉ số", "triệu chứng"}

var measureWords = []string{"độ", "phẩy", "giờ", "phút", "giây", "ngày", "đêm", "tuần", "tháng", "ký", "kí", "lạng", "gam", "mét", "tấn", "tạ", "yến",
	"lần", "lớp", "mẻ"}

type wordSet struct {
	exact    map[string]bool
	folded   map[string]bool
	toneless map[string]bool
}

func compileWordSet(items []string) wordSet {
	s := wordSet{
		exact:    make(map[string]bool, len(items)),
		folded:   make(map[string]bool, len(items)),
		toneless: make(map[string]bool, len(items)),
	}
	for _, it := range items {
		s.exact[it] = true
		s.folded[normalization.Fold(it)] = true
		s.toneless[toneless(it)] = true
	}
	return s
}

func (s wordSet) matchesExactOrFolded(w string, allowFold bool) bool {
	return s.exact[w] || (allowFold && s.folded[w])
}

func (s wordSet) matchesSpelled(w string, allowFold bool) bool {
	if s.matchesExactOrFolded(w, allowFold) {
		return true
	}
	if otherMeaning[w] {
		return false
	}
	return s.toneless[toneless(w)] || (normalization.Fold(w) == w && s.folded[w])
}

var (
	numberWordSet  = compileWordSet(numberWords)
	notNumberSet   = compileWordSet(notNumber)
	measureWordSet = compileWordSet(measureWords)
	zeroOrFourSet  = compileWordSet([]string{"không", "tư"})
	fourWordSet    = compileWordSet([]string{"tư"})
	fourPrefixSet  = compileWordSet([]string{"gấp", "chia", "nhân", "phần", "thứ", "mùng", "mồng"})
)

func HasNumber(norm *normalization.Engine, text string, now time.Time) bool {
	return hasNumber(norm, text, now, false)
}

func AsksNumber(norm *normalization.Engine, text string, now time.Time) bool {
	return hasNumber(norm, text, now, true)
}

type word struct {
	w          string
	start, end int
}

func hasNumber(norm *normalization.Engine, text string, now time.Time, perWord bool) bool {
	text = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, text)
	if strings.IndexFunc(text, unicode.IsNumber) >= 0 {
		return true
	}
	got := norm.Normalize(text, normalization.Options{Now: now})
	if slices.ContainsFunc(got.Spans, func(sp contracts.Span) bool {
		return sp.Kind == contracts.ValueQuantity || sp.Kind == contracts.ValueMoney || sp.Kind == contracts.ValueNumber || sp.Kind == contracts.ValueCode
	}) {
		return true
	}
	raw := got.Raw
	var words []word
	for i := 0; i < len(raw); {
		j := i + strings.IndexFunc(raw[i:], isWordRune)
		if j < i {
			break
		}
		k := j + strings.IndexFunc(raw[j:], func(r rune) bool { return !isWordRune(r) })
		if k < j {
			k = len(raw)
		}
		words = append(words, word{strings.ToLower(raw[j:k]), j, k})
		i = k
	}
	for i := range words {
		if symbolAt(raw, got.Spans, words, i) {
			return true
		}
	}
	lower := strings.ToLower(raw)
	plain := normalization.Fold(lower) == lower

	allowFold := func(w string) bool {
		return plain || perWord && normalization.Fold(w) == w
	}
	next := func(i int) string {
		if i+1 < len(words) && strings.TrimSpace(raw[words[i].end:words[i+1].start]) == "" {
			return words[i+1].w
		}
		return ""
	}
	measure := func(i int) bool {
		n := next(i)
		return n != "" && next(i+1) != "nào" && measureWordSet.matchesExactOrFolded(n, allowFold(n))
	}
	for i, wd := range words {
		w := wd.w
		if n := next(i); n != "" && notNumberSet.matchesSpelled(w+" "+n, allowFold(w+" "+n)) {
			continue
		}
		if numberWordSet.matchesSpelled(w, allowFold(w)) {
			return true
		}
		if zeroOrFourSet.matchesSpelled(w, allowFold(w)) && measure(i) {
			return true
		}
		if fourWordSet.matchesSpelled(w, allowFold(w)) && i > 0 && next(i-1) == w && fourPrefixSet.matchesExactOrFolded(words[i-1].w, allowFold(words[i-1].w)) {
			return true
		}
	}
	return false
}

func toneless(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if !strings.ContainsRune("\u0300\u0301\u0303\u0309\u0323", r) {
			b.WriteRune(r)
		}
	}
	return norm.NFC.String(b.String())
}

func symbolAt(raw string, spans []contracts.Span, words []word, i int) bool {
	wd := words[i]
	if slices.ContainsFunc(spans, func(sp contracts.Span) bool {
		return sp.Kind == contracts.ValueTerm && sp.Start <= wd.start && wd.end <= sp.End
	}) {
		return false
	}
	rs := []rune(raw[wd.start:wd.end])
	if slices.ContainsFunc(rs[1:], unicode.IsUpper) {
		return true
	}

	if len(rs) == 1 && unicode.IsUpper(rs[0]) {
		before := raw[:wd.start]
		t := strings.TrimRight(before, " \t\n")
		start := t == "" || strings.Contains(before[len(t):], "\n") || len(t) < len(before) && strings.ContainsAny(t[len(t)-1:], ".!?:;")
		if !start || !strings.ContainsAny(toneless(strings.ToLower(string(rs))), "aăâeêioôơuưy") {
			return true
		}
	}
	joined := func(a, b int) bool { g := raw[words[a].end:words[b].start]; return g == "-" || g == "_" }
	return i > 0 && joined(i-1, i) || i+1 < len(words) && joined(i, i+1)
}
