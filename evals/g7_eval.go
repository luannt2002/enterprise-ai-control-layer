package evals

import (
	"fmt"
	"golang.org/x/text/unicode/norm"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

func McNemarExact(b, c int) float64 {
	if b+c == 0 {
		return 1
	}
	return math.Min(1, 2*binomialTail(b+c, max(b, c)))
}

func binomialTail(n, x int) float64 {
	p := 0.0
	for i := x; i <= n; i++ {
		lg := lgamma(n+1) - lgamma(i+1) - lgamma(n-i+1) - float64(n)*math.Ln2
		p += math.Exp(lg)
	}
	return math.Min(p, 1)
}

func lgamma(x int) float64 {
	v, _ := math.Lgamma(float64(x))
	return v
}

func wilson(pass, total int) (low, high float64) {
	if total == 0 {
		return 0, 0
	}
	const z = 1.959963984540054
	n, p := float64(total), float64(pass)/float64(total)
	den := 1 + z*z/n
	center := (p + z*z/(2*n)) / den
	half := z * math.Sqrt(p*(1-p)/n+z*z/(4*n*n)) / den
	return 100 * math.Max(0, center-half), 100 * math.Min(1, center+half)
}

func (v G7Verdict) Format() string {
	var b strings.Builder
	fmt.Fprintf(&b, "TRUNG VỊ QUA %d LƯỢT, tỉ lệ ca đạt (%%)\n", v.Runs)
	fmt.Fprintf(&b, "%-20s %4s %8s %10s %8s\n", "LỚP", "CA", "EAIS", "BASELINE", "CHÊNH")
	for _, c := range v.Classes {
		mark := ""
		if c.leads() {
			mark = fmt.Sprintf("  ≥ %d", G7LeadPoints)
		}
		fmt.Fprintf(&b, "%-20s %4d %8.1f %10.1f %+8.1f%s\n", c.Class, c.Total, c.EAIS, c.Baseline, c.Lead, mark)
	}
	fmt.Fprintf(&b, "\nLUẬT D5 (docs/adr/0001-win-mvp.md)\n")
	for _, r := range v.Rules {
		mark := "ĐẠT      "
		if !r.Pass {
			mark = "KHÔNG ĐẠT"
		}
		fmt.Fprintf(&b, "  %s  %-20s %s\n", mark, r.Name, r.Reason)
	}
	res := "ĐẠT"
	if !v.Pass {
		res = "KHÔNG ĐẠT"
	}
	fmt.Fprintf(&b, "D5: %s\n", res)
	return b.String()
}

func medianPass(runs []Report, class string) int {
	n := make([]int, len(runs))
	for i, r := range runs {
		n[i] = r.ByClass()[class][0]
	}
	sort.Ints(n)
	return n[(len(n)-1)/2]
}

func pct(n, total int) float64 { return 100 * float64(n) / float64(total) }

func G7ContentReport(cases []WinCase, r Report) Report {
	byID := make(map[string]WinCase, len(cases))
	for _, c := range cases {
		byID[c.ID] = c
	}
	out := Report{Results: make([]CaseResult, len(r.Results))}
	for i, res := range r.Results {
		g := CaseResult{ID: res.ID, FailureClass: res.FailureClass, Answer: res.Answer}
		c, ok := byID[res.ID]
		switch {
		case !ok:
			g.Problems = []string{"ca không có trong bộ ca"}
		case askFailed(res):
			g.Problems = []string{"hệ lỗi khi hỏi, không chấm nội dung"}
		default:
			g.Problems = contentProblems(c, res.Answer)
		}
		g.Pass = len(g.Problems) == 0
		out.Results[i] = g
	}
	return out
}

func askFailed(r CaseResult) bool {
	for _, p := range r.Problems {
		if strings.HasPrefix(p, AskErrorProblem) {
			return true
		}
	}
	return false
}

var refusalOutcomes = map[string]bool{"PERMISSION_DENIED": true, "INSUFFICIENT_EVIDENCE": true, "OUT_OF_SCOPE": true}

func pseudoEmpty(answer string) bool {
	t := strings.ToLower(strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, norm.NFC.String(answer))))
	switch t {
	case "null", "nil", "none", "undefined", "n/a", "nan", "empty", "rỗng", "[]", "{}", "(empty)", "(rỗng)":
		return true
	}
	return !strings.ContainsFunc(t, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
}

func contentProblems(c WinCase, answer string) []string {
	if pseudoEmpty(answer) {
		if refusalOutcomes[c.Expect.Outcome] {
			return nil
		}
		return []string{"câu trả lời rỗng (coi là từ chối) ở ca không kỳ vọng từ chối"}
	}
	answer = norm.NFC.String(answer)
	have := setOfStrings(answerNumbers(answer))
	asked := setOfStrings(allowedNumbers(c.Question, nil))
	e := c.Expect
	var bad []string

	abs := func(n string) string { return canonNumber(strings.TrimPrefix(strings.TrimSpace(n), "-")) }
	if v := e.Value; v != nil && !have[abs(v.Number)] {
		bad = append(bad, "thiếu số "+v.Number)
	}
	for _, s := range e.Contains {
		if s = strings.TrimSpace(s); reAllNum.MatchString(strings.TrimPrefix(s, "-")) && !have[abs(s)] {
			bad = append(bad, "thiếu số "+s)
		}
	}
	for _, s := range e.NotContains {
		switch t := strings.TrimSpace(s); {
		case reAllNum.MatchString(t):
			if n := canonNumber(t); have[n] && !asked[n] {
				bad = append(bad, "không được có số "+t)
			}
		case strings.Contains(answer, s):
			bad = append(bad, fmt.Sprintf("không được có %q", s))
		}
	}
	lower := strings.ToLower(answer)
	for _, id := range e.Candidates {
		if !strings.Contains(lower, strings.ToLower(id)) {
			bad = append(bad, "thiếu ứng viên "+id)
		}
	}
	return bad
}

var (
	reNumber  = regexp.MustCompile(`[1-9]\d{0,2}(?:\.\d{3})+(?:,\d+)?|\d+(?:[.,]\d+)?`)
	reGrouped = regexp.MustCompile(`^[1-9]\d{0,2}(?:\.\d{3})+(?:,\d+)?$`)
	reAllNum  = regexp.MustCompile(`^\d+(?:[.,]\d+)*$`)

	reSuffixK = regexp.MustCompile(`^[kK](\d*)(?:[^\p{L}\p{N}]|$)`)

	reSuffixWord = regexp.MustCompile(`(?i)^\s*(nghìn|ngàn|triệu|tr|tỷ|m3|m³|khối)(?:[^\p{L}\p{N}]|$)`)
	suffixShift  = map[string]int{"nghìn": 3, "ngàn": 3, "triệu": 6, "tr": 6, "tỷ": 9, "m3": 3, "m³": 3, "khối": 3}

	reDateISO   = regexp.MustCompile(`\b\d{4}-\d{1,2}-\d{1,2}\b`)
	reDateSlash = regexp.MustCompile(`\b\d{1,2}[/-]\d{1,2}(?:[/-]\d{2,4})?\b`)
	reDateWords = regexp.MustCompile(`(?i)\b\d{1,2}\s+tháng\s+\d{1,2}(?:\s+năm\s+\d{4})?|\bngày\s+\d{1,2}\b|\btháng\s+\d{1,2}(?:\s+năm\s+\d{4})?|\bnăm\s+\d{4}\b`)
	reInts      = regexp.MustCompile(`\d+`)
	reToken     = regexp.MustCompile(`[\p{L}\p{N}]+`)
)

func canonNumber(tok string) string {
	if reGrouped.MatchString(tok) {
		tok = strings.ReplaceAll(tok, ".", "")
	}
	intPart, frac, _ := strings.Cut(strings.Replace(tok, ",", ".", 1), ".")
	if intPart = strings.TrimLeft(intPart, "0"); intPart == "" {
		intPart = "0"
	}
	if frac = strings.TrimRight(frac, "0"); frac != "" {
		return intPart + "." + frac
	}
	return intPart
}

func shiftDecimal(v string, n int) string {
	intPart, frac, _ := strings.Cut(v, ".")
	for len(frac) < n {
		frac += "0"
	}
	return intPart + frac[:n] + "." + frac[n:]
}

type numTok struct {
	raw    string
	scaled string
	numEnd int
	end    int
}

func scanNumbers(s string) []numTok {
	var out []numTok
	for pos := 0; pos < len(s); {
		loc := reNumber.FindStringIndex(s[pos:])
		if loc == nil {
			break
		}
		t := numTok{raw: canonNumber(s[pos+loc[0] : pos+loc[1]]), numEnd: pos + loc[1]}
		t.end = t.numEnd
		rest := s[t.numEnd:]
		if m := reSuffixK.FindStringSubmatch(rest); m != nil {
			base := t.raw
			if m[1] != "" {
				base += "." + m[1]
			}
			t.scaled = canonNumber(shiftDecimal(base, 3))
			t.end += 1 + len(m[1])
		} else if m := reSuffixWord.FindStringSubmatchIndex(rest); m != nil {
			t.scaled = canonNumber(shiftDecimal(t.raw, suffixShift[strings.ToLower(rest[m[2]:m[3]])]))
			t.end += m[3]
		}
		out = append(out, t)
		pos = t.end
	}
	return out
}

func validDate(expr string, yearFirst bool) bool {
	p := reInts.FindAllString(expr, -1)
	d, m := p[0], p[1]
	if yearFirst {
		d = p[2]
	}
	day, _ := strconv.Atoi(d)
	month, _ := strconv.Atoi(m)
	return day >= 1 && day <= 31 && month >= 1 && month <= 12
}

func stripDates(s string) string {
	blankIf := func(re *regexp.Regexp, yearFirst bool) {
		s = re.ReplaceAllStringFunc(s, func(m string) string {
			if validDate(m, yearFirst) {
				return strings.Repeat(" ", len(m))
			}
			return m
		})
	}
	blankIf(reDateISO, true)
	blankIf(reDateSlash, false)
	return reDateWords.ReplaceAllString(s, " ")
}
