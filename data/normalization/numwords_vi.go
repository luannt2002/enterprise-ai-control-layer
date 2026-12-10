package normalization

import (
	"math/big"
	"slices"
	"strings"
)

type viWord int

const (
	vwDigit viWord = iota + 1
	vwMuoi
	vwTens
	vwHundred
	vwScale
	vwFiller
	vwHalf
	vwMuoiOrTens
)

type viNumWord struct {
	kind  viWord
	value int64
}

var viNumberBase = map[string]viNumWord{
	"không": {vwDigit, 0}, "một": {vwDigit, 1}, "mốt": {vwDigit, 1}, "hai": {vwDigit, 2},
	"ba": {vwDigit, 3}, "bốn": {vwDigit, 4}, "tư": {vwDigit, 4}, "năm": {vwDigit, 5},
	"lăm": {vwDigit, 5}, "nhăm": {vwDigit, 5}, "sáu": {vwDigit, 6}, "bảy": {vwDigit, 7},
	"bẩy": {vwDigit, 7}, "tám": {vwDigit, 8}, "chín": {vwDigit, 9},
	"mười": {vwMuoi, 10}, "mươi": {vwTens, 10}, "chục": {vwTens, 10},
	"trăm": {vwHundred, 100}, "nghìn": {vwScale, 1000}, "ngàn": {vwScale, 1000},
	"triệu": {vwScale, 1000000}, "tỷ": {vwScale, 1000000000}, "tỉ": {vwScale, 1000000000},
	"linh": {vwFiller, 0}, "lẻ": {vwFiller, 0}, "rưỡi": {vwHalf, 0},
}

var viNumberWords = func() map[string]viNumWord {
	base := viNumberBase
	m := map[string]viNumWord{}
	folded := map[string][]viNumWord{}
	for w, v := range base {
		m[w] = v

		if f := Fold(w); f != w {
			if _, exists := base[f]; !exists && !slices.Contains(folded[f], v) {
				folded[f] = append(folded[f], v)
			}
		}
	}

	for f, vs := range folded {
		switch {
		case len(vs) == 1:
			m[f] = vs[0]
		case len(vs) == 2 && slices.Contains(vs, viNumWord{vwMuoi, 10}) && slices.Contains(vs, viNumWord{vwTens, 10}):
			m[f] = viNumWord{vwMuoiOrTens, 10}
		}
	}
	return m
}()

func ratioWord(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	return (a == "tỉ" || a == "tỷ" || a == "ti" || a == "ty") && (b == "lệ" || b == "le")
}

func lookupNumberWord(word string) (viNumWord, bool) {
	w := strings.ToLower(word)
	if v, ok := viNumberWords[w]; ok {
		return v, true
	}
	if !HasDiacritic(w) {
		if v, ok := viNumberWords[Fold(w)]; ok {
			return v, true
		}
	}
	return viNumWord{}, false
}

func percentWord(toks []token, i int) bool {
	if w, _ := lookupNumberWord(toks[i].text); w.kind != vwHundred || i < 2 || toks[i-1].kind != tokSpace || toks[i-2].kind != tokWord {
		return false
	}
	return Fold(strings.ToLower(toks[i-2].text)) == "phan"
}

func readNumberPhrase(toks []token, i int) (value *big.Rat, next int, hasScale, ok, colloquial, unitOnly bool) {
	if toks[i].kind != tokWord {
		return nil, i, false, false, false, false
	}
	if _, isNum := lookupNumberWord(toks[i].text); !isNum {
		return nil, i, false, false, false, false
	}
	for s := runStart(toks, i); s < i; {
		_, n, _, read, _, _, _ := readViNumberWords(toks, s)
		if !read {
			n = s + 1
		}
		if n > i {
			return nil, i, false, false, false, false
		}
		if s = n; s < len(toks) && toks[s].kind == tokSpace {
			s++
		}
	}
	value, next, hasScale, ok, colloquial, core, bare := readViNumberWords(toks, i)
	if !ok || !(core || bare) {
		return nil, i, false, false, false, false
	}
	consistent := typedConsistently(toks, i, next)
	if !consistent && !hasScale {
		return nil, i, false, false, false, false
	}
	unitOnly = bare || !consistent
	return value, next, hasScale, true, colloquial || unitOnly, unitOnly
}

func runStart(toks []token, i int) int {
	for i >= 2 && toks[i-1].kind == tokSpace && toks[i-2].kind == tokWord {
		if _, ok := lookupNumberWord(toks[i-2].text); !ok {
			break
		}
		i -= 2
	}
	return i
}

func typedConsistently(toks []token, i, n int) bool {
	folded := func(t token) bool {
		_, exact := viNumberBase[strings.ToLower(t.text)]
		return t.kind == tokWord && !exact && !HasDiacritic(t.text)
	}
	accentedAt := func(k, step int) bool {
		if k >= 0 && k < len(toks) && toks[k].kind == tokSpace {
			k += step
		}
		return k >= 0 && k < len(toks) && toks[k].kind == tokWord && HasDiacritic(toks[k].text)
	}
	var accented, plain bool
	for _, t := range toks[i:n] {
		accented = accented || (t.kind == tokWord && HasDiacritic(t.text))
		plain = plain || folded(t)
	}
	switch {
	case !plain:
		return true
	case accented:
		return false
	}
	return !(folded(toks[i]) && accentedAt(i-1, -1)) && !(folded(toks[n-1]) && accentedAt(n, 1))
}

func AmbiguousNumberWords(s string) bool {
	toks := tokenize(s)
	for i := 0; i < len(toks); i++ {
		if toks[i].kind != tokWord {
			continue
		}
		if _, isNum := lookupNumberWord(toks[i].text); !isNum {
			continue
		}
		_, next, _, ok, colloquial, unitOnly := readNumberPhrase(toks, i)
		if ok && colloquial && !(unitOnly && afterDigits(toks, i)) {
			return true
		}
		if next > i {
			i = next - 1
		}
	}
	return false
}

func afterDigits(toks []token, i int) bool {
	k := i - 1
	if k > 0 && toks[k].kind == tokSpace {
		k--
	}
	return k >= 0 && toks[k].kind == tokNum
}

func HasThousandsWord(s string) bool {
	for _, t := range tokenize(s) {
		if w, ok := lookupNumberWord(t.text); ok && t.kind == tokWord && w.kind == vwScale {
			return true
		}
	}
	return false
}
