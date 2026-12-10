package validation

import (
	"cmp"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"math/big"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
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

func (k *numberKinds) prepare(norm *normalization.Engine, got contracts.NormalizedInput, pkg contracts.ContextPackage, now time.Time) {
	if k == nil {
		return
	}
	k.raw, k.results, k.operands = got.Raw, map[int]string{}, map[int]string{}
	for _, e := range pkg.Evidence {
		ev := norm.Normalize(e.Text, normalization.Options{Now: now})
		for _, sp := range ev.Spans {
			switch sp.Kind {
			case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
				key, _ := unitKey(ev.Raw, sp)
				cell, percent := PercentCell(ev.Raw, sp.Start)
				if key == "" && cell && !percent {
					continue
				}
				k.evidence = append(k.evidence, AskedNumber{Raw: sp.Raw, Number: sp.Value.Number, Unit: key, Before: before(ev.Raw, sp.Start),
					PercentColumn: key == "" && percent})
			}
		}
	}
	var idx []int
	for i, sp := range got.Spans {
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
			idx = append(idx, i)
		}
	}
	for n := 1; n < len(idx); n++ {
		res := got.Spans[idx[n]]
		op, ok := k.gap(got.Spans[idx[n-1]], res.Start)
		if !ok || op != '=' && op != '~' {
			continue
		}
		terms := []calcTerm{k.term(got, idx[n-1])}
		var ops []byte
		for j := n - 1; j > 0; j-- {
			o, ok := k.gap(got.Spans[idx[j-1]], got.Spans[idx[j]].Start)
			if !ok || o == '=' || o == '~' {
				break
			}
			terms = slices.Insert(terms, 0, k.term(got, idx[j-1]))
			ops = slices.Insert(ops, 0, o)
		}
		if len(ops) == 0 {
			continue
		}
		if last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(got.Raw[:terms[0].sp.Start], " ")); strings.ContainsRune("×*·/÷+-−()", last) {
			continue
		}
		r := k.term(got, idx[n])
		if slices.ContainsFunc(terms, func(t calcTerm) bool { return t.key == r.key && decimal.Equal(t.sp.Value.Number, r.sp.Value.Number) }) {
			continue
		}
		asked := map[int]string{}
		sourced := true
		for _, t := range terms {
			if slices.ContainsFunc(k.evidence, func(e AskedNumber) bool {
				return (e.Unit == t.key || e.PercentColumn && t.key == "%") && decimal.Equal(e.Number, t.sp.Value.Number)
			}) {
				continue
			}
			a, ok := match(k.asked, t.sp.Value.Number, t.key)
			sourced = sourced && ok
			asked[t.i] = a.Raw
		}
		if !sourced {
			continue
		}
		if v, ok := compute(norm, terms, ops, r, op == '~'); ok {
			expr := strings.TrimSpace(got.Raw[terms[0].sp.Start:res.End])
			k.results[idx[n]] = fmt.Sprintf("phép tính %s, S9 tính lại ra %s", contracts.Quote(expr), decimal.Format(v))
			for i, raw := range asked {
				k.operands[i] = "khớp " + contracts.Quote(raw) + " của câu hỏi, toán hạng của phép tính " + contracts.Quote(expr)
			}
		}
	}
}

type calcTerm struct {
	i   int
	sp  contracts.Span
	key string
}

func (k *numberKinds) term(got contracts.NormalizedInput, i int) calcTerm {
	key, _ := unitKey(got.Raw, got.Spans[i])
	return calcTerm{i: i, sp: got.Spans[i], key: key}
}

func (k *numberKinds) gap(a contracts.Span, end int) (byte, bool) {
	g := k.raw[a.End:end]
	if op, ok := calcOp(g); ok {
		return op, true
	}
	if a.Value.Unit != "" {
		return 0, false
	}
	tok, n := wordAfter(g)
	if tok == "" {
		return 0, false
	}
	return calcOp(g[n:])
}

func calcOp(s string) (byte, bool) {
	switch strings.TrimSpace(s) {
	case "×", "x", "X", "*", "·":
		return '*', true
	case "/", "÷":
		return '/', true
	case "+":
		return '+', true
	case "-", "−":
		return '-', true
	case "=":
		return '=', true
	case "≈":
		return '~', true
	}
	return 0, false
}

type calcQty struct {
	v   *big.Rat
	dim string
}

func quantity(norm *normalization.Engine, t calcTerm) (calcQty, bool) {
	v, ok := decimal.Parse(t.sp.Value.Number)
	if !ok {
		return calcQty{}, false
	}
	switch key := t.key; {
	case key == "" || key == "%":
		return calcQty{v, key}, true
	case t.sp.Value.Unit == "":
		return calcQty{v, "chữ:" + key}, true
	default:
		def, ok := norm.Unit(key)
		if !ok {
			return calcQty{}, false
		}
		f, ok := decimal.Parse(cmp.Or(def.ToBase, "1"))
		return calcQty{v.Mul(v, f), "chiều:" + def.Dimension}, ok
	}
}

func compute(norm *normalization.Engine, terms []calcTerm, ops []byte, r calcTerm, approx bool) (*big.Rat, bool) {
	res, ok := quantity(norm, r)
	if !ok {
		return nil, false
	}
	qs := make([]calcQty, len(terms))
	for i, t := range terms {
		if qs[i], ok = quantity(norm, t); !ok {
			return nil, false
		}
	}
	additive := len(ops) > 0 && (ops[0] == '+' || ops[0] == '-')
	for _, o := range ops {
		if (o == '+' || o == '-') != additive {
			return nil, false
		}
	}
	unitOf := func(dim string) *big.Rat {
		if !strings.HasPrefix(dim, "chiều:") {
			return big.NewRat(1, 1)
		}
		def, _ := norm.Unit(r.key)
		f, _ := decimal.Parse(cmp.Or(def.ToBase, "1"))
		return f
	}
	acc := new(big.Rat)
	if additive {
		for i, q := range qs {
			v := q.v
			if q.dim != res.dim && (q.dim != "" || res.dim != "%") {
				return nil, false
			}
			if i > 0 && ops[i-1] == '-' {
				v = new(big.Rat).Neg(v)
			}
			acc.Add(acc, v)
		}
	} else {
		var num, den []string
		acc.Set(big.NewRat(1, 1))
		for i, q := range qs {
			v, dim := q.v, q.dim
			if dim == "%" {
				v, dim = new(big.Rat).Quo(v, big.NewRat(100, 1)), ""
			}
			switch {
			case i > 0 && ops[i-1] == '/':
				if v.Sign() == 0 {
					return nil, false
				}
				acc.Quo(acc, v)
				if dim != "" {
					den = append(den, dim)
				}
			default:
				acc.Mul(acc, v)
				if dim != "" {
					num = append(num, dim)
				}
			}
		}
		for _, d := range den {
			i := slices.Index(num, d)
			if i < 0 {
				return nil, false
			}
			num = slices.Delete(num, i, i+1)
		}
		switch {
		case len(num) == 0 && res.dim == "%":
			acc.Mul(acc, big.NewRat(100, 1))
		case len(num) == 0 && res.dim == "":
		case len(num) == 1 && num[0] == res.dim:
		default:
			return nil, false
		}
	}
	acc.Quo(acc, unitOf(res.dim))
	if approx {
		return acc, RoundsTo(acc, r.sp.Value.Number)
	}
	want, _ := decimal.Parse(r.sp.Value.Number)
	return acc, acc.Cmp(want) == 0
}

func RoundsTo(v *big.Rat, s string) bool {
	want, ok := decimal.Parse(s)
	if !ok {
		return false
	}
	d := new(big.Rat).Sub(v, want)
	d.Abs(d)
	return d.Cmp(halfULP(s)) <= 0 && new(big.Rat).Mul(d, big.NewRat(100, 1)).Cmp(new(big.Rat).Abs(v)) <= 0
}

func halfULP(s string) *big.Rat {
	_, frac, _ := strings.Cut(s, ".")
	return new(big.Rat).SetFrac(big.NewInt(5), new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(len(frac)+1)), nil))
}
