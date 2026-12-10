package decimal

import (
	"fmt"
	"math/big"
	"strings"
)

func Parse(s string) (*big.Rat, bool) {
	if s == "" {
		return nil, false
	}
	return new(big.Rat).SetString(s)
}

func Format(r *big.Rat) string {
	if r == nil {
		return ""
	}
	if r.IsInt() {
		return r.Num().String()
	}
	s := strings.TrimRight(r.FloatString(6), "0")
	return strings.TrimSuffix(s, ".")
}

func Canonical(s string) (string, bool) {
	r, ok := Parse(s)
	if !ok {
		return "", false
	}
	return Format(r), true
}

func Equal(a, b string) bool {
	x, ok1 := Parse(a)
	y, ok2 := Parse(b)
	return ok1 && ok2 && x.Cmp(y) == 0
}

func binary(a, b string, op func(x, y *big.Rat) *big.Rat) (string, error) {
	x, ok1 := Parse(a)
	y, ok2 := Parse(b)
	if !ok1 || !ok2 {
		return "", fmt.Errorf("số không hợp lệ: %q, %q", a, b)
	}
	return Format(op(x, y)), nil
}

func Add(a, b string) (string, error) {
	return binary(a, b, func(x, y *big.Rat) *big.Rat { return new(big.Rat).Add(x, y) })
}

func Sub(a, b string) (string, error) {
	return binary(a, b, func(x, y *big.Rat) *big.Rat { return new(big.Rat).Sub(x, y) })
}

func Mul(a, b string) (string, error) {
	return binary(a, b, func(x, y *big.Rat) *big.Rat { return new(big.Rat).Mul(x, y) })
}

func Quo(a, b string) (string, error) {
	y, ok := Parse(b)
	if ok && y.Sign() == 0 {
		return "", fmt.Errorf("chia cho 0")
	}
	return binary(a, b, func(x, y *big.Rat) *big.Rat { return new(big.Rat).Quo(x, y) })
}

func Cmp(a, b string) (int, error) {
	x, ok1 := Parse(a)
	y, ok2 := Parse(b)
	if !ok1 || !ok2 {
		return 0, fmt.Errorf("số không hợp lệ: %q, %q", a, b)
	}
	return x.Cmp(y), nil
}

// Within báo |a - b| <= tol bằng số hữu tỷ chính xác (không làm tròn trung gian).
func Within(a, b, tol string) (bool, error) {
	x, ok1 := Parse(a)
	y, ok2 := Parse(b)
	t, ok3 := Parse(tol)
	if !ok1 || !ok2 || !ok3 {
		return false, fmt.Errorf("số không hợp lệ: %q, %q, %q", a, b, tol)
	}
	if t.Sign() < 0 {
		return false, fmt.Errorf("sai số tol không được âm: %q", tol)
	}
	diff := new(big.Rat).Sub(x, y)
	diff.Abs(diff)
	return diff.Cmp(t) <= 0, nil
}
