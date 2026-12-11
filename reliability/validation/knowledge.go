package validation

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	unicodenorm "golang.org/x/text/unicode/norm"
)

func Dimensions(norm *normalization.Engine, text string, now time.Time) map[string]bool {
	out := map[string]bool{}
	in := norm.Normalize(text, normalization.Options{Now: now})
	for _, sp := range in.Spans {
		switch sp.Kind {
		case contracts.ValueQuantity:
			if u, ok := norm.Unit(sp.Value.Unit); ok {
				out[u.Dimension] = true
			}
		case contracts.ValueTerm:
			if t, ok := norm.Term(sp.Value.Text); ok && t.DefaultUnit != "" {
				if u, ok := norm.Unit(t.DefaultUnit); ok {
					out[u.Dimension] = true
				}
			}
		}
	}
	return out
}

func ForbidUnitWords(text string, words []string) []contracts.Violation {
	text = foldLookalikes(text)
	var out []contracts.Violation
	masked := dateRe.ReplaceAllStringFunc(text, func(s string) string { return strings.Repeat(" ", len(s)) })
	for _, m := range numRe.FindAllStringSubmatchIndex(masked, -1) {
		num := masked[m[2]:m[3]]
		w, ok := unitAfter(masked[m[3]:], words, quantityLike(num) && opensBefore(masked[:m[2]]), quantityLike(num))
		if !ok {
			w, ok = unitBefore(masked[:m[2]], num, words)
		}
		if ok {
			out = append(out, contracts.Violation{Validator: "knowledge_quantity_independent", Code: "QUANTITY_FROM_DOCUMENT",
				Severity: contracts.SeverityS1, Detail: fmt.Sprintf("lượng %q %s lấy từ tài liệu (bộ đếm độc lập)", masked[m[2]:m[3]], w)})
		}
	}
	return out
}

func foldLookalikes(s string) string {
	mapped := strings.Map(func(r rune) rune {
		switch {
		case r >= 0xFF01 && r <= 0xFF5E:
			return r - 0xFEE0
		case r != '\n' && r != '\r' && unicode.IsSpace(r):
			return ' '
		case r == 0x2113:
			return 'l'
		}
		return r
	}, s)
	if unicodenorm.NFC.IsNormalString(mapped) {
		return mapped
	}
	return unicodenorm.NFC.String(mapped)
}

func isGap(r rune) bool { return r == ' ' || unicode.Is(unicode.Cf, r) }

func unitAfter(rest string, words []string, enclosed, quantityShaped bool) (string, bool) {
	rest, cell := skipDecoration(rest)
	if r, w := utf8.DecodeRuneInString(rest); enclosed && (r == ')' || r == ']' || r == '}') {
		rest, cell = skipDecoration(rest[w:])
	}
	bracketed := false
	if r, w := utf8.DecodeRuneInString(rest); r == '(' || r == '[' || r == '{' {
		rest, bracketed = skipUnitLabel(strings.TrimLeftFunc(rest[w:], isGap)), true
	}
	for _, w := range words {
		after, ok := cutPrefixFold(rest, w)
		if !ok || w == "" {
			continue
		}
		if bracketed {
			if !bracketTail(after) {
				continue
			}
		} else if r, _ := utf8.DecodeRuneInString(after); after != "" && isWordRune(r) {
			continue
		}
		if cell && !cellEndsAfter(after) {
			continue
		}

		if !quantityShaped && ambiguousUnitWord(w) && properNameStart(rest, after) {
			continue
		}
		return w, true
	}
	return "", false
}

func ambiguousUnitWord(w string) bool {
	return strings.EqualFold(w, "khối") || strings.EqualFold(w, "khoi")
}

func properNameStart(text, after string) bool {
	r, _ := utf8.DecodeRuneInString(text)
	n, _ := utf8.DecodeRuneInString(strings.TrimLeft(after, " \t"))
	return unicode.IsUpper(r) && unicode.IsUpper(n)
}

func skipDecoration(rest string) (string, bool) {
	cell := false
	for {
		rest = strings.TrimLeftFunc(rest, isGap)
		switch {
		case rest == "":
			return rest, cell
		case strings.IndexByte("*_`~,", rest[0]) >= 0:
			rest = rest[1:]
		case rest[0] == '|':
			rest, cell = rest[1:], true
		case rest[0] == '<':
			end := strings.IndexByte(rest, '>')
			if end < 2 || end > 24 || strings.ContainsAny(rest[1:end], "<\n") {
				return rest, cell
			}
			if r, _ := utf8.DecodeRuneInString(rest[1:]); !unicode.IsLetter(r) && r != '/' {
				return rest, cell
			}
			rest = rest[end+1:]
		default:
			return rest, cell
		}
	}
}

func cellEndsAfter(after string) bool {
	after = trimDenominatorHead(strings.TrimLeftFunc(after, isGap))
	after = strings.TrimLeftFunc(after, isGap)
	return after == "" || after[0] == '|' || after[0] == '\n'
}

func trimDenominatorHead(s string) string {
	if !strings.HasPrefix(s, "/") {
		return s
	}
	i := 1
	for i < len(s) {
		r, w := utf8.DecodeRuneInString(s[i:])
		if !isWordRune(r) {
			break
		}
		i += w
	}
	return s[i:]
}

var unitLabels = []string{"đơn vị tính", "đơn vị", "đvt", "đv", "tính bằng", "tính theo", "theo đơn vị"}

func skipUnitLabel(rest string) string {
	for _, l := range unitLabels {
		if after, ok := cutPrefixFold(rest, l); ok {
			if r, _ := utf8.DecodeRuneInString(after); after != "" && isWordRune(r) {
				continue
			}
			return strings.TrimLeftFunc(after, func(r rune) bool { return isGap(r) || r == ':' || r == '=' })
		}
	}
	return rest
}

func bracketTail(after string) bool {
	trimmed := strings.TrimLeftFunc(after, isGap)
	if trimmed == "" {
		return false
	}
	if strings.ContainsRune(")]}/", rune(trimmed[0])) {
		return true
	}
	if r, _ := utf8.DecodeRuneInString(trimmed); len(trimmed) == len(after) || !unicode.IsLetter(r) {
		return false
	}
	rest, isLuong := cutPrefixFold(trimmed, "lượng")
	if r, _ := utf8.DecodeRuneInString(rest); isLuong && (rest == "" || !isWordRune(r)) {
		return false
	}
	return true
}

func quantityLike(num string) bool {
	return strings.ContainsAny(num, ".,") || len(strings.TrimLeft(num, "-")) >= 2
}

func opensBefore(before string) bool {
	before = strings.TrimRightFunc(before, isGap)
	return before != "" && strings.ContainsRune("([{", rune(before[len(before)-1]))
}

func unitBefore(before, num string, words []string) (string, bool) {
	trimmed := strings.TrimRightFunc(before, func(r rune) bool { return isGap(r) || strings.ContainsRune(":=)]}", r) })
	plainGap := strings.TrimFunc(before[len(trimmed):], isGap) == ""
	trimmed = trimDenominator(trimmed)
	for _, w := range words {
		head, ok := cutSuffixFold(trimmed, w)
		if !ok || w == "" {
			continue
		}
		if r, _ := utf8.DecodeLastRuneInString(head); head != "" && (isWordRune(r) || r == '/') {
			continue
		}
		if plainGap && !quantityLike(num) {
			continue
		}
		return w, true
	}
	return "", false
}

func trimDenominator(s string) string {
	i := len(s)
	for i > 0 {
		r, w := utf8.DecodeLastRuneInString(s[:i])
		if !isWordRune(r) {
			break
		}
		i -= w
	}
	if i < len(s) && i > 0 && s[i-1] == '/' {
		return s[:i-1]
	}
	return s
}

func cutPrefixFold(s, prefix string) (string, bool) {
	for _, pr := range prefix {
		r, w := utf8.DecodeRuneInString(s)
		if w == 0 || unicode.ToLower(r) != unicode.ToLower(pr) {
			return s, false
		}
		s = s[w:]
	}
	return s, true
}

func cutSuffixFold(s, suffix string) (string, bool) {
	for i := len(suffix); i > 0; {
		sr, sw := utf8.DecodeLastRuneInString(suffix[:i])
		r, w := utf8.DecodeLastRuneInString(s)
		if w == 0 || unicode.ToLower(r) != unicode.ToLower(sr) {
			return s, false
		}
		s, i = s[:len(s)-w], i-sw
	}
	return s, true
}

func Bound(draft contracts.Draft, ev []contracts.Evidence) []contracts.Violation {
	if len(draft.Claims) == 0 {
		return []contracts.Violation{{Validator: "claim_binding", Code: "CLAIM_UNBOUND", Severity: contracts.SeverityS1,
			Detail: "bản nháp không có claim nào gắn với bằng chứng"}}
	}
	known := map[string]bool{}
	for _, e := range ev {
		known[e.ID] = true
	}
	var out []contracts.Violation
	for _, c := range draft.Claims {
		if c.Kind == contracts.ClaimExpert {
			continue
		}
		ok := len(c.EvidenceIDs) > 0
		for _, id := range c.EvidenceIDs {
			ok = ok && known[id]
		}
		if !ok {
			out = append(out, contracts.Violation{Validator: "claim_binding", Code: "CLAIM_UNBOUND", Severity: contracts.SeverityS1,
				Detail: fmt.Sprintf("claim %q trỏ tới bằng chứng ngoài ngữ cảnh %v", c.Text, c.EvidenceIDs)})
		}
	}
	return out
}

func ForbidDimensions(norm *normalization.Engine, draft contracts.Draft, dims map[string]bool, now time.Time) []contracts.Violation {
	var out []contracts.Violation
	in := norm.Normalize(draft.Text, normalization.Options{Now: now, Layout: true})
	for _, sp := range in.Spans {
		if sp.Kind != contracts.ValueQuantity {
			continue
		}
		if u, ok := norm.Unit(sp.Value.Unit); ok && dims[u.Dimension] {
			out = append(out, contracts.Violation{
				Validator: "knowledge_quantity", Code: "QUANTITY_FROM_DOCUMENT", Severity: contracts.SeverityS1,
				Detail: fmt.Sprintf("lượng %q lấy từ tài liệu — số liệu nghiệp vụ chỉ được đến từ fact", sp.Raw),
			})
		}
	}
	return out
}
