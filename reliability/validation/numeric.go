package validation

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

func Fidelity(norm *normalization.Engine, draft contracts.Draft, pkg contracts.ContextPackage, ignore []string, now time.Time) []contracts.Violation {
	out, _ := fidelity(norm, draft, pkg, ignore, nil, now)
	return out
}

func fidelity(norm *normalization.Engine, draft contracts.Draft, pkg contracts.ContextPackage, ignore []string, typed *numberKinds,
	now time.Time) ([]contracts.Violation, []NumberKind) {

	text := draft.Text
	for _, s := range ignore {
		text = maskWhole(text, s)
	}
	got := norm.Normalize(text, normalization.Options{Now: now})
	typed.prepare(norm, got, pkg, now)

	var out []contracts.Violation
	var kinds []NumberKind
	for i, sp := range got.Spans {
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
			if !numberBacked(norm, sp.Value, pkg) {
				if k, ok := typed.kind(got, i); ok {
					kinds = append(kinds, k)
					continue
				}
				out = append(out, contracts.Violation{
					Validator: "numeric_fidelity", Code: "number_without_evidence", Severity: contracts.SeverityS1,
					Detail: "câu trả lời có " + sp.Raw + " nhưng không bằng chứng nào chứa giá trị này",
				})
			}
		case contracts.ValueCode:
			if !codeBacked(sp.Value.Text, pkg) {
				out = append(out, contracts.Violation{
					Validator: "code_fidelity", Code: "code_without_evidence", Severity: contracts.SeverityS1,
					Detail: "câu trả lời có mã " + sp.Raw + " nhưng không bằng chứng nào chứa mã này",
				})
			}
		}
	}
	return out, kinds
}

func maskWhole(text, s string) string {
	if s == "" {
		return text
	}
	var b strings.Builder
	for i := 0; ; {
		j := strings.Index(text[i:], s)
		if j < 0 {
			b.WriteString(text[i:])
			return b.String()
		}
		j += i
		if end := j + len(s); !joinedBefore(text[:j], s) && !joinedAfter(text[end:], s) {
			b.WriteString(text[i:j])
			b.WriteByte(' ')
			i = end
			continue
		}

		_, w := utf8.DecodeRuneInString(text[j:])
		b.WriteString(text[i : j+w])
		i = j + w
	}
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) }

func joinedBefore(before, s string) bool {
	prev, w := utf8.DecodeLastRuneInString(before)
	if w == 0 {
		return false
	}
	first, _ := utf8.DecodeRuneInString(s)
	if isWordRune(first) && isWordRune(prev) {
		return true
	}
	if !unicode.IsDigit(first) {
		return false
	}
	if prev == '-' || prev == '−' {
		return true
	}
	if prev == '.' || prev == ',' {
		d, _ := utf8.DecodeLastRuneInString(before[:len(before)-w])
		return unicode.IsDigit(d)
	}
	return false
}

func joinedAfter(after, s string) bool {
	next, w := utf8.DecodeRuneInString(after)
	if w == 0 {
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(s)
	if isWordRune(last) && isWordRune(next) {
		return true
	}
	if unicode.IsDigit(last) && (next == '.' || next == ',') {
		d, _ := utf8.DecodeRuneInString(after[w:])
		return unicode.IsDigit(d)
	}
	return false
}

func numberBacked(norm *normalization.Engine, v contracts.Value, pkg contracts.ContextPackage) bool {
	for _, e := range pkg.Evidence {
		for _, ev := range e.Values {
			if ev.Number == "" {
				continue
			}
			if v.Unit == "" || ev.Unit == "" {
				if decimal.Equal(v.Number, ev.Number) {
					return true
				}
				continue
			}
			if v.Unit == ev.Unit {
				if decimal.Equal(v.Number, ev.Number) {
					return true
				}
				continue
			}
			if conv, err := norm.Convert(v, ev.Unit); err == nil && decimal.Equal(conv.Number, ev.Number) {
				return true
			}
		}
	}
	return false
}

func codeBacked(code string, pkg contracts.ContextPackage) bool {
	for _, e := range pkg.Evidence {
		if strings.Contains(e.Text, code) {
			return true
		}
		for _, ev := range e.Values {
			if ev.Text == code {
				return true
			}
		}
	}
	return false
}
