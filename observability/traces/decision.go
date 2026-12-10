package traces

import (
	"fmt"
	"regexp"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type Decision struct {
	TraceID    string            `json:"trace_id"`
	Tenant     string            `json:"tenant"`
	Principal  string            `json:"principal"`
	Kind       string            `json:"kind"`
	Roles      []string          `json:"roles"`
	Attributes map[string]string `json:"attributes,omitempty"`

	Now         time.Time `json:"now"`
	PackVersion string    `json:"pack_version"`
	CodeVersion string    `json:"code_version"`
	DataVersion string    `json:"data_version"`
	Question    string    `json:"question"`

	Normalized []string `json:"normalized"`
	Entities   []string `json:"entities"`
	Intent     string   `json:"intent"`
	Slots      []string `json:"slots"`
	Route      string   `json:"route"`
	Outcome    string   `json:"outcome"`
	Evidence   []string `json:"evidence"`
	Verdict    string   `json:"verdict"`
	Answer     string   `json:"answer"`

	Why Why `json:"why,omitzero"`
}

type Notes struct {
	Reasons  []string `json:"reasons,omitempty"`
	Rejected []string `json:"rejected,omitempty"`
}

func (n Notes) Recorded() bool { return len(n.Reasons) > 0 }

func (n *Notes) Reason(format string, a ...any) {
	n.Reasons = append(n.Reasons, fmt.Sprintf(format, a...))
}

func (n *Notes) Reject(format string, a ...any) {
	n.Rejected = append(n.Rejected, fmt.Sprintf(format, a...))
}

type Why struct {
	Normalize Notes `json:"normalize,omitzero"`
	Resolve   Notes `json:"resolve,omitzero"`
	Intent    Notes `json:"intent,omitzero"`
	Route     Notes `json:"route,omitzero"`
	Execute   Notes `json:"execute,omitzero"`
	Context   Notes `json:"context,omitzero"`
	Validate  Notes `json:"validate,omitzero"`
	Generate  Notes `json:"generate,omitzero"`
	Respond   Notes `json:"respond,omitzero"`
}

var quoted = regexp.MustCompile(contracts.QuoteOpen + `[^` + contracts.QuoteClose + `]*` + contracts.QuoteClose)

const Withheld = contracts.QuoteOpen + "đã che" + contracts.QuoteClose

func (w Why) WithholdQuoted() Why {
	return w.apply(func(lines []string) []string {
		if len(lines) == 0 {
			return lines
		}
		out := make([]string, len(lines))
		for i, l := range lines {
			out[i] = quoted.ReplaceAllString(l, Withheld)
		}
		return out
	})
}

const OutOfScope = "‹ngoài phạm vi›"

func (w Why) Map(f func(string) string) Why {
	return w.apply(func(lines []string) []string {
		if len(lines) == 0 {
			return lines
		}
		out := make([]string, len(lines))
		for i, l := range lines {
			out[i] = f(l)
		}
		return out
	})
}

func (w Why) Compact(limit, maxRunes int) Why {
	return w.apply(func(lines []string) []string { return compactLines(lines, limit, maxRunes) })
}

func (w Why) apply(f func([]string) []string) Why {
	for _, n := range []*Notes{&w.Normalize, &w.Resolve, &w.Intent, &w.Route, &w.Execute, &w.Context, &w.Validate, &w.Generate, &w.Respond} {
		n.Reasons, n.Rejected = f(n.Reasons), f(n.Rejected)
	}
	return w
}

func compactLines(lines []string, limit, maxRunes int) []string {
	if len(lines) == 0 {
		return lines
	}
	count := map[string]int{}
	var order []string
	for _, l := range lines {
		if count[l]++; count[l] == 1 {
			order = append(order, l)
		}
	}
	out := make([]string, 0, min(len(order), limit+1))
	for i, l := range order {
		if i == limit {
			out = append(out, fmt.Sprintf("… và %d ý khác không in (trần %d ý mỗi danh sách)", len(order)-limit, limit))
			break
		}
		c := count[l]
		l = clipRunes(l, maxRunes)
		if c > 1 {
			l += fmt.Sprintf(" (×%d)", c)
		}
		out = append(out, l)
	}
	return out
}

func clipRunes(l string, max int) string {
	if max <= 0 || utf8.RuneCountInString(l) <= max {
		return l
	}
	return string([]rune(l)[:max]) + fmt.Sprintf("… (cắt: dòng dài quá %d ký tự)", max)
}

func Diff(a, b Decision) []string {
	var out []string
	add := func(name string, same bool) {
		if !same {
			out = append(out, name)
		}
	}
	add("normalize", slices.Equal(a.Normalized, b.Normalized))
	add("resolve", slices.Equal(a.Entities, b.Entities))
	add("intent", a.Intent == b.Intent && slices.Equal(a.Slots, b.Slots))
	add("route", a.Route == b.Route)
	add("outcome", a.Outcome == b.Outcome)
	add("evidence", slices.Equal(a.Evidence, b.Evidence))
	add("verdict", a.Verdict == b.Verdict)
	add("answer", a.Answer == b.Answer)
	return out
}
