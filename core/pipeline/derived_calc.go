package pipeline

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

func (a *Ask) knowledgeValues(e contracts.Evidence, now time.Time) []contracts.Value {
	out := a.valuesOf(e.Text, now)
	for _, sp := range a.RT.Normalizer.Normalize(e.Source.Name+"\n"+e.Text, normalization.Options{Now: now}).Spans {
		if sp.Kind == contracts.ValueCode {
			out = append(out, sp.Value)
		}
	}
	return out
}

func lenientNumbers(draft, asked contracts.NormalizedInput, ev []contracts.Evidence) ([]string, []string) {
	var inEv []string
	var pct []evPercent
	for _, e := range ev {
		for _, v := range e.Values {
			if v.Number != "" {
				inEv = append(inEv, v.Number)
			}
		}
		for _, p := range percentsOf(e.Text) {
			pct = append(pct, evPercent{p, e.ID})
		}
	}
	amounts := askedAmounts(asked)
	inAsk := make([]string, 0, len(amounts))
	for _, x := range amounts {
		inAsk = append(inAsk, x.n)
	}
	for _, sp := range asked.Spans {
		if sp.Value.Number != "" {
			inAsk = append(inAsk, sp.Value.Number)
		}
	}
	for _, m := range askedNumRe.FindAllString(asked.Raw, -1) {
		inAsk = append(inAsk, strings.Replace(m, ",", ".", 1))
	}
	var nums []draftNum
	for _, sp := range draft.Spans {
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
			if sp.Value.Number != "" {
				nums = append(nums, draftNum{sp.Raw, sp.Value.Number, unitOf(sp, draft.Raw)})
			}
		}
	}
	isAmount := func(d draftNum) bool {
		return d.unit != "" && slices.ContainsFunc(amounts, func(x draftNum) bool { return x.unit == d.unit && decimal.Equal(x.n, d.n) })
	}
	used := map[int]bool{}
	var out, why []string
	for i, x := range nums {
		if hasNum(inEv, x.n) || hasNum(inAsk, x.n) {
			continue
		}
		if a, b, ok := derived(x, nums, i, isAmount, pct); ok {
			out, used[a] = append(out, x.raw), true
			why = append(why, fmt.Sprintf("«%s» = %s %s × %s %% / 100 (a = %[2]s %[3]s người hỏi gõ; b = %[4]s %% ở %[5]s)", x.raw, nums[a].n, nums[a].unit, b.n, b.id))
		}
	}
	for i, x := range nums {
		if used[i] && !hasNum(inEv, x.n) && hasNum(inAsk, x.n) {
			out = append(out, x.raw)
		}
	}
	return out, why
}

func hasNum(set []string, n string) bool {
	return slices.ContainsFunc(set, func(x string) bool { return decimal.Equal(x, n) })
}

type draftNum struct{ raw, n, unit string }

type evPercent struct{ n, id string }

func derived(x draftNum, nums []draftNum, skip int, isAmount func(draftNum) bool, pct []evPercent) (int, evPercent, bool) {
	for i, a := range nums {
		av, ok := decimal.Parse(a.n)
		if i == skip || !ok || a.unit != x.unit || !isAmount(a) {
			continue
		}
		for _, b := range pct {
			bv, ok := decimal.Parse(b.n)
			if !ok {
				continue
			}
			if r := new(big.Rat).Mul(av, bv); validation.RoundsTo(r.Quo(r, big.NewRat(100, 1)), x.n) {
				return i, b, true
			}
		}
	}
	return 0, evPercent{}, false
}

var pctRe, pctCellRe = regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s?%`), regexp.MustCompile(`^\d+(?:[.,]\d+)?$`)

func percentsOf(text string) []string {
	var out []string
	for _, m := range pctRe.FindAllStringSubmatch(text, -1) {
		out = append(out, strings.Replace(m[1], ",", ".", 1))
	}
	for off := 0; off < len(text); {
		line, _, _ := strings.Cut(text[off:], "\n")
		for j := strings.IndexByte(line, '|'); j >= 0; {
			k := strings.IndexByte(line[j+1:], '|')
			if k < 0 {
				break
			}
			if c := strings.TrimSpace(line[j+1 : j+1+k]); pctCellRe.MatchString(c) {
				if _, pct := validation.PercentCell(text, off+j+1); pct {
					out = append(out, strings.Replace(c, ",", ".", 1))
				}
			}
			j += 1 + k
		}
		off += len(line) + 1
	}
	return out
}

func askedAmounts(asked contracts.NormalizedInput) []draftNum {
	var refs [][2]int
	for _, m := range amountRefPattern.FindAllStringSubmatchIndex(asked.Raw, -1) {
		refs = append(refs, [2]int{m[6], m[7]})
	}
	var out []draftNum
	for _, m := range askedNumRe.FindAllStringIndex(asked.Raw, -1) {
		s, e := m[0], m[1]
		if r, _ := utf8.DecodeLastRuneInString(asked.Raw[:s]); s > 0 && (unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("-.,/", r)) {
			continue
		}
		if slices.ContainsFunc(refs, func(x [2]int) bool { return s < x[1] && e > x[0] }) {
			continue
		}
		if u := wordAfter(asked.Raw, e); u != "" {
			out = append(out, draftNum{asked.Raw[s:e], strings.Replace(asked.Raw[s:e], ",", ".", 1), u})
		}
	}
	return out
}

var amountRefPattern, _ = refRegexps(append(append(slices.Clone(refLabels), docLabels...), "câu"))

func unitOf(sp contracts.Span, raw string) string {
	if sp.Value.Unit != "" {
		return normalization.Fold(strings.ToLower(sp.Value.Unit))
	}
	return wordAfter(raw, sp.End)
}

func wordAfter(raw string, i int) string {
	if i > len(raw) {
		return ""
	}
	rest := raw[i:]
	if t := strings.TrimLeft(rest, " "); len(rest)-len(t) <= 1 {
		rest = t
	}
	end := strings.IndexFunc(rest, func(r rune) bool { return !unicode.IsLetter(r) })
	if end < 0 {
		end = len(rest)
	}
	return normalization.Fold(strings.ToLower(rest[:end]))
}

var askedNumRe = regexp.MustCompile(`\d+(?:[.,]\d+)?`)
