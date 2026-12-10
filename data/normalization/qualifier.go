package normalization

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type QualifierKind string

const (
	QualifierDay     QualifierKind = "day"
	QualifierWeek    QualifierKind = "week"
	QualifierMonth   QualifierKind = "month"
	QualifierQuarter QualifierKind = "quarter"
	QualifierYear    QualifierKind = "year"
	QualifierSpan    QualifierKind = "span"
)

type Qualifier struct {
	Kind  QualifierKind
	Value int
	Raw   string

	Word [2]int
}

var periodWords = []struct {
	word string
	kind QualifierKind
}{
	{"ngày", QualifierDay}, {"hôm", QualifierDay}, {"mùng", QualifierDay}, {"mồng", QualifierDay},
	{"tuần", QualifierWeek}, {"tháng", QualifierMonth}, {"quý", QualifierQuarter}, {"năm", QualifierYear},
}

func PeriodWordBefore(raw string, start int) (ws, we int, ok bool) {
	if start < 0 || start > len(raw) {
		return 0, 0, false
	}
	ws, we = wordBefore(raw, start)
	if we <= ws {
		return 0, 0, false
	}
	for _, pw := range periodWords {
		if pw.kind == QualifierDay && wordIs(raw, ws, we, pw.word) {
			return ws, we, true
		}
	}
	return 0, 0, false
}

var spanWords = []string{"ngày", "tuần", "tháng", "quý", "năm"}

func PeriodQualifier(raw string, start, end int) (Qualifier, bool) {
	if start < 0 || end > len(raw) || start >= end {
		return Qualifier{}, false
	}
	digits := raw[start:end]
	if len(digits) > 4 || strings.Trim(digits, "0123456789") != "" {
		return Qualifier{}, false
	}
	value, _ := strconv.Atoi(digits)

	if ws, we := wordBefore(raw, start); we > ws {
		for _, pw := range periodWords {
			if wordIs(raw, ws, we, pw.word) {
				if rateWordAt(raw, ws) {
					return Qualifier{}, false
				}
				return Qualifier{Kind: pw.kind, Value: value, Raw: raw[ws:end], Word: [2]int{ws, we}}, true
			}
		}

		if wordIs(raw, ws, we, "thứ") || wordIs(raw, ws, we, "số") {
			if ps, pe := wordBefore(raw, ws); pe > ps && !rateWordAt(raw, ps) {
				for _, pw := range periodWords {
					if wordIs(raw, ps, pe, pw.word) {
						return Qualifier{Kind: pw.kind, Value: value, Raw: raw[ps:end], Word: [2]int{ps, pe}}, true
					}
				}
			}
		}
	}

	if ws, we := wordAfter(raw, end); we > ws {
		for _, w := range spanWords {
			if !wordIs(raw, ws, we, w) {
				continue
			}
			if rateWordAt(raw, start) {
				return Qualifier{}, false
			}
			ns, ne := numberAfter(raw, we)
			if w == "tháng" && ne > ns {

				if value < 1 || value > 31 {
					return Qualifier{}, false
				}
				return Qualifier{Kind: QualifierDay, Value: value, Raw: raw[start:ne], Word: [2]int{ws, we}}, true
			}
			if ne > ns {
				return Qualifier{}, false
			}
			if value > 999 {
				return Qualifier{}, false
			}
			return Qualifier{Kind: QualifierSpan, Value: value, Raw: raw[start:we], Word: [2]int{ws, we}}, true
		}
	}
	return Qualifier{}, false
}

func rateWordAt(raw string, pos int) bool {
	ws, we := wordBefore(raw, pos)
	return we > ws && slices.ContainsFunc(rateWords, func(w string) bool { return wordIs(raw, ws, we, w) })
}

var labelBefore = []string{"phiếu", "số", "mã", "ca", "đội", "tổ", "lô", "đợt", "thứ", "khu", "trạm"}

func digitBefore(raw string, pos int) bool {
	p := pos
	for p > 0 {
		r, w := utf8.DecodeLastRuneInString(raw[:p])
		if r != ' ' && !isFormat(r) {
			return unicode.IsDigit(r)
		}
		p -= w
	}
	return false
}

var countAfter = []string{"lần", "đội", "tổ", "đợt", "lượt", "phiếu", "phút", "giây", "vị trí"}

func (e *Engine) LabelContext(raw string, start, end int) bool {
	if start < 0 || end > len(raw) || start >= end {
		return false
	}
	if ws, we := wordBefore(raw, start); we > ws {
		is := func(w string) bool { return wordIs(raw, ws, we, w) }
		if (slices.ContainsFunc(labelBefore, is) || slices.ContainsFunc(e.labels, is)) && !(slices.ContainsFunc(e.unitLabels, is) && digitBefore(raw, ws)) {
			return true
		}

		for _, pw := range periodWords {
			if wordIs(raw, ws, we, pw.word) && rateWordAt(raw, ws) {
				return true
			}
		}
	}
	rest := strings.TrimLeft(raw[end:], " ")
	if r, w := utf8.DecodeRuneInString(rest); r == '-' || r == '–' {
		if ns, ne := numberAfter(rest, w); ne > ns {
			rest = strings.TrimLeft(rest[ne:], " ")
		}
	}
	counted := func(w string) bool { _, ok := matchAliasAt(rest, 0, w, false); return ok }
	return slices.ContainsFunc(countAfter, counted) || slices.ContainsFunc(e.counts, counted)
}

func wordIs(raw string, ws, we int, word string) bool {
	end, ok := matchAliasAt(raw, ws, word, false)
	return ok && end == we
}

func wordBefore(raw string, pos int) (ws, we int) {
	p := pos
	for p > 0 {
		r, w := utf8.DecodeLastRuneInString(raw[:p])
		if r != ' ' && !isFormat(r) {
			break
		}
		p -= w
	}
	we = p
	for p > 0 {
		r, w := utf8.DecodeLastRuneInString(raw[:p])
		if !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) {
			break
		}
		p -= w
	}
	if p == we {
		return 0, 0
	}
	return p, we
}

func wordAfter(raw string, pos int) (ws, we int) {
	ws = skipGap(raw, pos)
	we = ws
	for we < len(raw) {
		r, w := utf8.DecodeRuneInString(raw[we:])
		if !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) {
			break
		}
		we += w
	}
	if we == ws {
		return 0, 0
	}
	return ws, we
}

func numberAfter(raw string, pos int) (ns, ne int) {
	ns = skipGap(raw, pos)
	ne = ns
	for ne < len(raw) && raw[ne] >= '0' && raw[ne] <= '9' {
		ne++
	}
	if ne == ns {
		return 0, 0
	}
	return ns, ne
}

func (e *Engine) DashDateAt(raw string, spans []contracts.Span, i int) (text string, n int) {
	first := spans[i]
	if first.Kind != contracts.ValueNumber || !smallNumberIn(first.Raw, 1, 31) || gluedBefore(raw, first.Start) {
		return "", 0
	}
	if prev, _ := utf8.DecodeLastRuneInString(raw[:first.Start]); prev == '-' || prev == '–' || prev == '/' {
		return "", 0
	}
	last, parts := first, 1
	for k := i + 1; k < len(spans) && parts < 3; k++ {
		nx := spans[k]
		if nx.Kind != contracts.ValueNumber || last.End > nx.Start || (raw[last.End:nx.Start] != "-" && raw[last.End:nx.Start] != "–") {
			break
		}
		if (parts == 1 && !smallNumberIn(nx.Raw, 1, 12)) || (parts == 2 && len(nx.Raw) != 2 && len(nx.Raw) != 4) {
			return "", 0
		}
		last, parts = nx, parts+1
	}

	if parts < 2 || e.LabelContext(raw, last.Start, last.End) || isDigitAt(raw, last.End) {
		return "", 0
	}
	if next, w := utf8.DecodeRuneInString(raw[last.End:]); (next == '-' || next == '–') && isDigitAt(raw, last.End+w) {
		return "", 0
	}
	return raw[first.Start:last.End], parts
}

func smallNumberIn(p string, lo, hi int) bool {
	if p == "" || len(p) > 2 || strings.Trim(p, "0123456789") != "" {
		return false
	}
	v, _ := strconv.Atoi(p)
	return v >= lo && v <= hi
}
