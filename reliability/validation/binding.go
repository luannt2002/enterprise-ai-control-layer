package validation

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
)

var (
	dateRe = regexp.MustCompile(`(\d{1,2})/(\d{1,2})/(\d{4})`)

	numRe = regexp.MustCompile(`(?:^|[^\p{L}\p{N}\-.,/])(-?\d{1,3}(?:\.\d{3})+(?:,\d+)?|-?\d+(?:,\d+)?)`)
)

func CountNumbers(text string) (numbers, dates []string) {
	for _, m := range dateRe.FindAllStringSubmatchIndex(text, -1) {
		d, mo, y := text[m[2]:m[3]], text[m[4]:m[5]], text[m[6]:m[7]]
		dates = append(dates, fmt.Sprintf("%s-%02s-%02s", y, mo, d))
	}
	masked := dateRe.ReplaceAllStringFunc(text, func(s string) string { return strings.Repeat(" ", len(s)) })
	for _, m := range numRe.FindAllStringSubmatch(masked, -1) {
		numbers = append(numbers, strings.ReplaceAll(strings.ReplaceAll(m[1], ".", ""), ",", "."))
	}
	return numbers, dates
}

func BindClaims(text string, ignore []string, claims []contracts.Claim, ev []contracts.Evidence) []contracts.Violation {
	var out []contracts.Violation
	bad := func(code, detail string) {
		out = append(out, contracts.Violation{Validator: "claim_binding", Code: code, Severity: contracts.SeverityS1, Detail: detail})
	}
	for _, s := range ignore {
		if s != "" {
			text = strings.ReplaceAll(text, s, " ")
		}
	}
	numbers, dates := CountNumbers(text)
	for _, n := range numbers {
		found := false
		for _, c := range claims {
			if c.Value != nil {
				if cmp, err := decimal.Cmp(n, c.Value.Number); err == nil && cmp == 0 {
					found = true
				}
			}
		}
		if !found {
			bad("NUMBER_UNBOUND", "số "+n+" trong câu không thuộc claim nào")
		}
	}
	for _, d := range dates {
		found := false
		for _, c := range claims {
			from, to, ok := strings.Cut(c.Period, "/")
			found = found || d == from || (ok && d == to)
		}
		if !found {
			bad("DATE_UNBOUND", "ngày "+d+" trong câu không là kỳ của claim nào")
		}
	}

	byID := map[string]contracts.Evidence{}
	for _, e := range ev {
		byID[e.ID] = e
	}
	for _, c := range claims {
		if c.Value == nil {
			continue
		}
		if dims := claimMismatch(c, byID); len(dims) > 0 {
			bad("CLAIM_UNBOUND", fmt.Sprintf("claim %s %s %s = %s %s (nguồn %s) lệch ở: %s",
				c.Subject, c.Metric, c.Period, c.Value.Number, c.Value.Unit, c.Source, strings.Join(dims, ", ")))
		}
	}
	return out
}

func claimMismatch(c contracts.Claim, byID map[string]contracts.Evidence) []string {
	if len(c.EvidenceIDs) == 0 {
		return []string{"không trỏ bằng chứng nào"}
	}
	seen := map[string]bool{}
	var dims []string
	add := func(d string) {
		if !seen[d] {
			seen[d] = true
			dims = append(dims, d)
		}
	}
	sum := "0"
	for _, id := range c.EvidenceIDs {
		e, ok := byID[id]
		if !ok {
			add("bằng chứng " + id + " không có trong ngữ cảnh")
			continue
		}
		if e.Subject != c.Subject {
			add("chủ thể")
		}
		if e.Metric != c.Metric {
			add("chỉ số")
		}
		if e.Period != c.Period {
			add("kỳ")
		}
		if e.Source.SourceType != c.Source {
			add("nguồn")
		}
		unit := false
		for _, v := range e.Values {
			if v.Unit == c.Value.Unit && v.Number != "" {
				unit = true
				if s, err := decimal.Add(sum, v.Number); err == nil {
					sum = s
				}
				break
			}
		}
		if !unit {
			add("đơn vị")
		}
	}
	if cmp, err := decimal.Cmp(sum, c.Value.Number); err != nil || cmp != 0 {
		add("giá trị")
	}
	return dims
}
