package validation

import (
	"cmp"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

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
				k.evidence = append(k.evidence, AskedNumber{
					Raw: sp.Raw, Number: sp.Value.Number, Unit: key, Before: before(ev.Raw, sp.Start),
					PercentColumn: key == "" && percent,
				})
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
		k.checkEquationAt(norm, got, idx, n)
	}
}

func (k *numberKinds) checkEquationAt(norm *normalization.Engine, got contracts.NormalizedInput, idx []int, n int) {
	res := got.Spans[idx[n]]
	op, ok := k.gap(got.Spans[idx[n-1]], res.Start)
	if !ok || op != '=' && op != '~' {
		return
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
		return
	}
	if last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(got.Raw[:terms[0].sp.Start], " ")); strings.ContainsRune("×*·/÷+-−()", last) {
		return
	}
	r := k.term(got, idx[n])
	if slices.ContainsFunc(terms, func(t calcTerm) bool { return t.key == r.key && decimal.Equal(t.sp.Value.Number, r.sp.Value.Number) }) {
		return
	}
	asked := map[int]string{}
	for _, t := range terms {
		if slices.ContainsFunc(k.evidence, func(e AskedNumber) bool {
			return (e.Unit == t.key || e.PercentColumn && t.key == "%") && decimal.Equal(e.Number, t.sp.Value.Number)
		}) {
			continue
		}
		a, ok := match(k.asked, t.sp.Value.Number, t.key)
		if !ok {
			return
		}
		asked[t.i] = a.Raw
	}
	if v, ok := compute(norm, terms, ops, r, op == '~'); ok {
		expr := strings.TrimSpace(got.Raw[terms[0].sp.Start:res.End])
		k.results[idx[n]] = fmt.Sprintf("phép tính %s, S9 tính lại ra %s", contracts.Quote(expr), decimal.Format(v))
		for i, raw := range asked {
			k.operands[i] = "khớp " + contracts.Quote(raw) + " của câu hỏi, toán hạng của phép tính " + contracts.Quote(expr)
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
	var acc *big.Rat
	if additive {
		acc, ok = computeAdditive(qs, ops, res.dim)
	} else {
		acc, ok = computeMultiplicative(qs, ops, res.dim)
	}
	if !ok {
		return nil, false
	}
	if strings.HasPrefix(res.dim, "chiều:") {
		def, _ := norm.Unit(r.key)
		f, _ := decimal.Parse(cmp.Or(def.ToBase, "1"))
		acc.Quo(acc, f)
	}
	if approx {
		return acc, RoundsTo(acc, r.sp.Value.Number)
	}
	want, _ := decimal.Parse(r.sp.Value.Number)
	return acc, acc.Cmp(want) == 0
}

func computeAdditive(qs []calcQty, ops []byte, resDim string) (*big.Rat, bool) {
	acc := new(big.Rat)
	for i, q := range qs {
		v := q.v
		if q.dim != resDim && (q.dim != "" || resDim != "%") {
			return nil, false
		}
		if i > 0 && ops[i-1] == '-' {
			v = new(big.Rat).Neg(v)
		}
		acc.Add(acc, v)
	}
	return acc, true
}

func computeMultiplicative(qs []calcQty, ops []byte, resDim string) (*big.Rat, bool) {
	var num, den []string
	acc := big.NewRat(1, 1)
	for i, q := range qs {
		v, dim := q.v, q.dim
		if dim == "%" {
			v, dim = new(big.Rat).Quo(v, big.NewRat(100, 1)), ""
		}
		if i > 0 && ops[i-1] == '/' {
			if v.Sign() == 0 {
				return nil, false
			}
			acc.Quo(acc, v)
			if dim != "" {
				den = append(den, dim)
			}
		} else {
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
	case len(num) == 0 && resDim == "%":
		acc.Mul(acc, big.NewRat(100, 1))
	case len(num) == 0 && resDim == "":
	case len(num) == 1 && num[0] == resDim:
	default:
		return nil, false
	}
	return acc, true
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
