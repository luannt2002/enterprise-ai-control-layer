package normalization

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func NFC(s string) string {
	if norm.NFC.IsNormalString(s) {
		return s
	}
	return norm.NFC.String(s)
}

var foldTable = func() map[rune]rune {
	groups := map[rune]string{
		'a': "áàảãạăắằẳẵặâấầẩẫậ",
		'e': "éèẻẽẹêếềểễệ",
		'i': "íìỉĩị",
		'o': "óòỏõọôốồổỗộơớờởỡợ",
		'u': "úùủũụưứừửữự",
		'y': "ýỳỷỹỵ",
		'd': "đ",
	}
	m := map[rune]rune{}
	for base, chars := range groups {
		for _, c := range chars {
			m[c] = base
			m[unicode.ToUpper(c)] = unicode.ToUpper(base)
		}
	}
	return m
}()

func FoldRune(r rune) rune {
	r = unicode.ToLower(r)
	if f, ok := foldTable[r]; ok {
		return f
	}
	return r
}

func Fold(s string) string {
	s = NFC(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		b.WriteRune(FoldRune(r))
	}
	return b.String()
}

var toneMarks = map[rune]bool{'\u0301': true, '\u0300': true, '\u0309': true, '\u0303': true, '\u0323': true}

func ToneKey(s string) string {
	var base strings.Builder
	var tone []rune
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		if toneMarks[r] {
			tone = append(tone, r)
			continue
		}
		base.WriteRune(r)
	}
	return norm.NFC.String(base.String()) + string(tone)
}

func HasDiacritic(s string) bool {
	return hasDiacriticNFC(NFC(s))
}

func hasDiacriticNFC(s string) bool {
	for _, r := range s {
		if _, ok := foldTable[unicode.ToLower(r)]; ok {
			return true
		}
	}
	return false
}

func CollapseSpaces(s string) string { return strings.Join(strings.Fields(s), " ") }

type tokKind int

const (
	tokWord tokKind = iota
	tokNum
	tokSym
	tokSpace
)

type token struct {
	kind       tokKind
	text       string
	start, end int
}

func isSignedNumberAt(s string, i int) bool {
	r, w := utf8.DecodeRuneInString(s[i:])
	if r != '-' && r != '−' {
		return false
	}
	if next, _ := utf8.DecodeRuneInString(s[i+w:]); i+w >= len(s) || !unicode.IsDigit(next) {
		return false
	}
	if i == 0 {
		return true
	}
	prev, _ := utf8.DecodeLastRuneInString(s[:i])
	return unicode.IsSpace(prev) || prev == '('
}

func tokenize(s string) []token {
	var toks []token
	i := 0
	for i < len(s) {
		r, w := utf8.DecodeRuneInString(s[i:])
		start := i
		switch {
		case unicode.IsSpace(r):
			i = scanSpace(s, i)
			toks = append(toks, token{tokSpace, s[start:i], start, i})
		case unicode.IsDigit(r) || isSignedNumberAt(s, i):
			i = scanNumber(s, i+w)
			toks = append(toks, token{tokNum, s[start:i], start, i})
		case unicode.IsLetter(r) || unicode.Is(unicode.Mn, r):
			i = scanWord(s, i+w)
			toks = append(toks, token{tokWord, s[start:i], start, i})
		default:
			i += w
			toks = append(toks, token{tokSym, s[start:i], start, i})
		}
	}
	return toks
}

func scanSpace(s string, i int) int {
	for i < len(s) {
		r, w := utf8.DecodeRuneInString(s[i:])
		if !unicode.IsSpace(r) {
			break
		}
		i += w
	}
	return i
}

func scanNumber(s string, i int) int {
	for i < len(s) {
		r, w := utf8.DecodeRuneInString(s[i:])
		if unicode.IsDigit(r) {
			i += w
			continue
		}
		if (r == '.' || r == ',') && i+w < len(s) {
			r3, _ := utf8.DecodeRuneInString(s[i+w:])
			if unicode.IsDigit(r3) {
				i += w
				continue
			}
		}
		break
	}
	return i
}

func scanWord(s string, i int) int {
	for i < len(s) {
		r, w := utf8.DecodeRuneInString(s[i:])
		if !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) {
			break
		}
		i += w
	}
	return i
}

func isBoundaryAfter(s string, i int) bool {
	if i >= len(s) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r)
}

func isBoundaryBefore(s string, i int) bool {
	if i <= 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r)
}

func ContainsPhrase(text, phrase string) bool {
	text, phrase = NFC(text), NFC(phrase)
	hasDia := hasDiacriticNFC(text)
	for i := 0; i < len(text); {
		if isBoundaryBefore(text, i) {
			if _, ok := matchAliasAtWithHint(text, i, phrase, false, &hasDia); ok {
				return true
			}
		}
		_, w := utf8.DecodeRuneInString(text[i:])
		i += w
	}
	return false
}

func PhraseSpans(text, phrase string) [][2]int {
	text, phrase = NFC(text), NFC(phrase)
	hasDia := hasDiacriticNFC(text)
	var out [][2]int
	for i := 0; i < len(text); {
		if isBoundaryBefore(text, i) {
			if j, ok := matchAliasAtWithHint(text, i, phrase, false, &hasDia); ok {
				out = append(out, [2]int{i, j})
			}
		}
		_, w := utf8.DecodeRuneInString(text[i:])
		i += w
	}
	return out
}

func matchAliasAt(s string, i int, alias string, caseSensitive bool) (int, bool) {
	return matchAliasAtWithHint(s, i, alias, caseSensitive, nil)
}

func matchAliasAtWithHint(s string, i int, alias string, caseSensitive bool, sHasDia *bool) (int, bool) {
	j, ok := matchAliasPrefixWithHint(s, i, alias, caseSensitive, sHasDia)
	if !ok || !isBoundaryAfter(s, j) {
		return 0, false
	}
	return j, true
}

func matchAliasPrefix(s string, i int, alias string, caseSensitive bool) (int, bool) {
	return matchAliasPrefixWithHint(s, i, alias, caseSensitive, nil)
}

func matchAliasPrefixWithHint(s string, i int, alias string, caseSensitive bool, sHasDia *bool) (int, bool) {
	if alias == "" || i >= len(s) {
		return 0, false
	}
	j := i
	segHasDiacritic := false
	for _, ar := range alias {
		if j >= len(s) {
			return 0, false
		}
		r, w := utf8.DecodeRuneInString(s[j:])
		if _, ok := foldTable[unicode.ToLower(r)]; ok {
			segHasDiacritic = true
		}
		switch {
		case caseSensitive:
			if r != ar {
				return 0, false
			}
		case unicode.ToLower(r) == unicode.ToLower(ar):
		case FoldRune(r) == FoldRune(ar):
		default:
			return 0, false
		}
		j += w
	}
	if !caseSensitive && !strings.EqualFold(s[i:j], alias) {
		hasDia := segHasDiacritic
		if !hasDia {
			if sHasDia != nil {
				hasDia = *sHasDia
			} else {
				hasDia = hasDiacriticNFC(s)
			}
		}
		if hasDia {
			return 0, false
		}
	}
	return j, true
}
