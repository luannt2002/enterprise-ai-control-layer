package normalization

import (
	"math/big"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
)

func parseDecimal(s string) (*big.Rat, bool) { return decimal.Parse(s) }

func formatDecimal(r *big.Rat) string { return decimal.Format(r) }

func parseLocaleNumber(s string) (value string, ambiguous bool, ok bool) {
	for _, minus := range []string{"-", "−"} {
		if rest, found := strings.CutPrefix(s, minus); found {
			v, amb, ok := parseLocaleNumber(rest)
			if !ok || strings.HasPrefix(v, "-") {
				return "", false, false
			}
			if v != "0" {
				v = "-" + v
			}
			return v, amb, true
		}
	}
	dots := strings.Count(s, ".")
	commas := strings.Count(s, ",")
	clean := func(intPart, fracPart string) (string, bool) {
		n := strings.NewReplacer(".", "", ",", "").Replace(intPart)
		if fracPart != "" {
			n += "." + fracPart
		}
		return decimal.Canonical(n)
	}
	switch {
	case dots == 0 && commas == 0:
		v, ok := decimal.Canonical(s)
		return v, false, ok
	case dots > 0 && commas > 0:
		last := strings.LastIndexAny(s, ".,")
		if !validThousands(s[:last]) {
			return "", false, false
		}
		v, ok := clean(s[:last], s[last+1:])
		return v, false, ok
	default:
		sep := "."
		if commas > 0 {
			sep = ","
		}
		parts := strings.Split(s, sep)
		if len(parts) > 2 {
			for _, p := range parts[1:] {
				if len(p) != 3 {
					return "", false, false
				}
			}
			v, ok := clean(strings.Join(parts, ""), "")
			return v, false, ok
		}
		intPart, frac := parts[0], parts[1]
		if len(frac) == 3 && strings.TrimLeft(intPart, "0") != "" {
			v, ok := clean(intPart+frac, "")
			return v, sep == ".", ok
		}
		v, ok := clean(intPart, frac)
		return v, false, ok
	}
}

func validThousands(s string) bool {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '.' || r == ',' })
	if len(parts) == 0 {
		return false
	}
	for _, p := range parts[1:] {
		if len(p) != 3 {
			return false
		}
	}
	return true
}
