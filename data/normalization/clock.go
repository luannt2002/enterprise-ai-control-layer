package normalization

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

var timePrepositions = []string{"từ", "lúc", "đến", "tới", "khoảng lúc", "bắt đầu"}

var durationVerbs = []string{"chạy", "làm", "hoạt động", "mất", "trong", "tổng"}

var dayParts = map[string]int{"sáng": 0, "trưa": 0, "chiều": 12, "tối": 12, "đêm": 12}

func matchClock(s string, toks []token, i int) (contracts.Span, int, bool) {
	if toks[i].kind != tokNum || strings.ContainsAny(toks[i].text, ".,") {
		return contracts.Span{}, i, false
	}
	hour, err := strconv.Atoi(toks[i].text)
	if err != nil || hour < 0 || hour > 24 {
		return contracts.Span{}, i, false
	}
	j := i + 1
	minute := 0
	hasMinute := false
	isColon := false
	switch {
	case j < len(toks) && toks[j].kind == tokWord && (strings.EqualFold(toks[j].text, "h") || strings.EqualFold(toks[j].text, "g")) && toks[j].start == toks[i].end:
		j++
		if j < len(toks) && toks[j].kind == tokNum && toks[j].start == toks[j-1].end && len(toks[j].text) == 2 {
			minute, _ = strconv.Atoi(toks[j].text)
			hasMinute = true
			j++
		}
	case j+1 < len(toks) && toks[j].kind == tokSym && toks[j].text == ":" && toks[j+1].kind == tokNum && len(toks[j+1].text) == 2:
		minute, _ = strconv.Atoi(toks[j+1].text)
		hasMinute = true
		isColon = true
		j += 2
	default:
		return contracts.Span{}, i, false
	}
	if minute < 0 || minute > 59 || (hour == 24 && minute > 0) || !isBoundaryAfter(s, toks[j-1].end) {
		return contracts.Span{}, i, false
	}
	if isColon {
		return clockSpan(s, toks, i, j, hour, minute, "time:colon")
	}

	if k := skipSpaceToken(toks, j); k < len(toks) && toks[k].kind == tokWord {
		for part, shift := range dayParts {
			if e, ok := matchAliasAt(s, toks[k].start, part, false); ok {
				h := hour
				if shift > 0 && h < 12 {
					h += shift
				}
				sp, _, _ := clockSpan(s, toks, i, j, h, minute, "time:daypart")
				sp.End, sp.Raw = e, s[toks[i].start:e]
				return sp, tokenAt(toks, e), true
			}
		}
	}
	prev := previousWords(toks, i, 2)
	for _, v := range durationVerbs {
		if strings.HasSuffix(prev, v) {
			return contracts.Span{}, i, false
		}
	}
	for _, p := range timePrepositions {
		if strings.HasSuffix(prev, p) {
			return clockSpan(s, toks, i, j, hour, minute, "time:preposition")
		}
	}
	if hasMinute {
		return clockSpan(s, toks, i, j, hour, minute, "time:minutes")
	}
	return contracts.Span{}, i, false
}

func clockSpan(s string, toks []token, i, j, hour, minute int, rule string) (contracts.Span, int, bool) {
	if hour == 24 {
		hour = 0
	}
	start, end := toks[i].start, toks[j-1].end
	return contracts.Span{
		Kind: contracts.ValueTime, Raw: s[start:end], Start: start, End: end,
		Value:      contracts.Value{Kind: contracts.ValueTime, Text: fmt.Sprintf("%02d:%02d", hour, minute)},
		Confidence: 1, Rule: rule,
	}, j, true
}

func previousWords(toks []token, i, n int) string {
	var words []string
	for k := i - 1; k >= 0 && len(words) < n; k-- {
		if toks[k].kind == tokWord {
			words = append([]string{strings.ToLower(toks[k].text)}, words...)
			continue
		}
		if toks[k].kind == tokSpace {
			continue
		}
		break
	}
	return strings.Join(words, " ")
}

func skipSpaceToken(toks []token, k int) int {
	if k < len(toks) && toks[k].kind == tokSpace {
		return k + 1
	}
	return k
}

func isWordAt(s string, t token, word string) bool {
	end, ok := matchAliasAt(s, t.start, word, false)
	return ok && end == t.end
}

func atoiOrZero(x string) int { v, _ := strconv.Atoi(x); return v }

func smallInt(p string) bool { return p != "" && len(p) <= 2 && strings.Trim(p, "0123456789") == "" }

func tokenAt(toks []token, b int) int {
	return sort.Search(len(toks), func(k int) bool { return toks[k].start >= b })
}
