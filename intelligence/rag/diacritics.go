package rag

import (
	"regexp"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

const maxRestoreWords = 64

var wordRe = regexp.MustCompile(`[\p{L}\p{N}]+`)

type docVocab map[[2]string]map[[2]string]int

type lazyVocab struct {
	once sync.Once
	m    map[*Document]docVocab
}

func (ix *MemoryIndex) vocabs() map[*Document]docVocab {
	ix.vocab.once.Do(func() {
		ix.vocab.m = make(map[*Document]docVocab, len(ix.docs))
		for _, d := range ix.docs {
			ix.vocab.m[d] = vocabOf(d.Title + "\n" + d.Body)
		}
	})
	return ix.vocab.m
}

func vocabOf(text string) docVocab {
	t := strings.ToLower(normalization.NFC(text))
	loc := wordRe.FindAllStringIndex(t, -1)
	v := docVocab{}
	for i := 1; i < len(loc); i++ {
		if strings.Trim(t[loc[i-1][1]:loc[i][0]], " \t") != "" {
			continue
		}
		a, b := t[loc[i-1][0]:loc[i-1][1]], t[loc[i][0]:loc[i][1]]
		k := [2]string{normalization.Fold(a), normalization.Fold(b)}
		if v[k] == nil {
			v[k] = map[[2]string]int{}
		}
		v[k][[2]string{a, b}]++
	}
	return v
}

func restorable(q string, l []int) bool {
	w := q[l[0]:l[1]]
	if strings.ContainsFunc(w, unicode.IsDigit) || utf8.RuneCountInString(w) > 1 && strings.ToUpper(w) == w {
		return false
	}
	code := func(r rune) bool { return strings.ContainsRune("-.@/_:\\#+=", r) || unicode.IsDigit(r) }
	before, _ := utf8.DecodeLastRuneInString(q[:l[0]])
	after, _ := utf8.DecodeRuneInString(q[l[1]:])
	return !(l[0] > 0 && code(before)) && !(l[1] < len(q) && code(after))
}

func (ix *MemoryIndex) restoreDiacritics(query string, vis map[*Document]bool) (string, string, bool) {
	q := normalization.NFC(query)
	if normalization.Fold(q) != strings.ToLower(q) {
		return query, "", false
	}
	loc := wordRe.FindAllStringIndex(q, -1)
	if len(loc) > maxRestoreWords {
		return query, "", false
	}
	pair := func(i int) ([2]string, bool) {
		if i+1 >= len(loc) || !restorable(q, loc[i]) || !restorable(q, loc[i+1]) || strings.Trim(q[loc[i][1]:loc[i+1][0]], " \t") != "" {
			return [2]string{}, false
		}
		return [2]string{strings.ToLower(q[loc[i][0]:loc[i][1]]), strings.ToLower(q[loc[i+1][0]:loc[i+1][1]])}, true
	}
	out := make([]string, len(loc))
	for i := range loc {
		k, ok := pair(i)
		if !ok {
			continue
		}
		counts := map[[2]string]int{}
		for d, v := range ix.vocabs() {
			if vis[d] {
				for form, n := range v[k] {
					counts[form] += n
				}
			}
		}
		best, ok := bestForm(counts)
		if !ok || out[i] != "" && out[i] != best[0] {
			continue
		}
		for j, w := range []string{best[0], best[1]} {
			if out[i+j] == "" {
				out[i+j] = w
			}
		}
	}
	var b strings.Builder
	var changes []string
	last := 0
	for i, l := range loc {
		orig, w := q[l[0]:l[1]], out[i]
		if w == "" || w == strings.ToLower(orig) {
			w = orig
		} else {
			if r, _ := utf8.DecodeRuneInString(orig); unicode.IsUpper(r) {
				first, n := utf8.DecodeRuneInString(w)
				w = string(unicode.ToUpper(first)) + w[n:]
			}
			changes = append(changes, orig+" → "+w)
		}
		b.WriteString(q[last:l[0]] + w)
		last = l[1]
	}
	if len(changes) == 0 {
		return query, "", false
	}
	return b.String() + q[last:], strings.Join(changes, ", "), true
}

func bestForm(counts map[[2]string]int) ([2]string, bool) {
	var best [2]string
	top, ties := 0, 0
	for f, n := range counts {
		switch {
		case n > top:
			best, top, ties = f, n, 1
		case n == top:
			ties++
		}
	}
	return best, ties == 1
}
