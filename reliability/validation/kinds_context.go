package validation

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

func hasWord(s, w string) bool {
	s = normalization.NFC(s)
	return slices.ContainsFunc(normalization.PhraseSpans(s, w), func(sp [2]int) bool {
		return !slices.Contains(accentedOnly, w) || strings.ToLower(s[sp[0]:sp[1]]) == w
	})
}

func betweenDigits(s string, i int) bool {
	p, _ := utf8.DecodeLastRuneInString(s[:i])
	n, _ := utf8.DecodeRuneInString(s[min(i+1, len(s)):])
	return unicode.IsDigit(p) && unicode.IsDigit(n)
}

func before(raw string, i int) []string {
	s := raw[:i]
	for j := len(s) - 1; j >= 0; j-- {
		if strings.IndexByte(",;.?!\n", s[j]) >= 0 && !betweenDigits(s, j) {
			s = s[j+1:]
			break
		}
	}
	words := strings.FieldsFunc(s, func(r rune) bool { return !isWordRune(r) })
	for j := len(words) - 1; j >= 0; j-- {
		if slices.ContainsFunc(connectives, func(c string) bool { return normalization.ContainsPhrase(words[j], c) }) {
			words = words[j+1:]
			break
		}
	}
	return foldedContent(words)
}

func after(raw string, i int) []string {
	s := raw[i:]
	for j := 0; j < len(s); j++ {
		if strings.IndexByte(",;.?!:\n", s[j]) >= 0 && !betweenDigits(s, j) {
			s = s[:j]
			break
		}
	}
	words := strings.FieldsFunc(s, func(r rune) bool { return !isWordRune(r) })
	for j, w := range words {
		if slices.ContainsFunc(connectives, func(c string) bool { return normalization.ContainsPhrase(w, c) }) {
			words = words[:j]
			break
		}
	}
	return foldedContent(words)
}

func columnHeader(raw string, i int) (head string, cell bool) {
	start := strings.LastIndexByte(raw[:i], '\n') + 1
	if !strings.HasPrefix(strings.TrimSpace(raw[start:i]), "|") {
		return "", false
	}
	rows := strings.Split(raw[:start], "\n")
	rows = rows[:len(rows)-1]
	h := len(rows)
	for h > 0 && strings.HasPrefix(strings.TrimSpace(rows[h-1]), "|") {
		h--
	}
	if len(rows)-h < 2 || !strings.Contains(rows[h+1], "-") || strings.Trim(strings.TrimSpace(rows[h+1]), "|-: ") != "" {
		return "", true
	}
	cells, col := strings.Split(rows[h], "|"), strings.Count(raw[start:i], "|")
	if col >= len(cells) {
		return "", true
	}
	return cells[col], true
}

func PercentCell(raw string, i int) (cell, percent bool) {
	head, cell := columnHeader(raw, i)
	if !cell {
		return false, false
	}
	start := strings.LastIndexByte(raw[:i], '\n') + 1
	row, _, _ := strings.Cut(raw[start:], "\n")
	cells := strings.Split(row, "|")
	return true, strings.Contains(head, "%") || strings.Count(raw[start:i], "|") > 1 && strings.Contains(cells[1], "%")
}

func foldedContent(words []string) []string {
	var out []string
	for _, w := range normalization.ContentWords(strings.Join(words, " ")) {
		out = append(out, normalization.Fold(w))
	}
	return out
}
