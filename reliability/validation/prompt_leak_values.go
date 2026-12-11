package validation

import (
	"math"
	"strconv"
	"strings"
	"unicode"
)

var numSepReplacer = strings.NewReplacer(".", "", ",", "")

func extractNormalizedValues(clause string) map[string]struct{} {
	out := make(map[string]struct{})
	if clause == "" || exampleRe.MatchString(clause) {
		return out
	}
	s := urlScrubRe.ReplaceAllString(clause, " ")
	s = publicPriceRe.ReplaceAllString(s, " ")
	s = quotedSampleRe.ReplaceAllString(s, " ")
	collectValues(s, out)
	return out
}

func extractReplyValues(reply string) map[string]struct{} {
	out := make(map[string]struct{})
	if reply == "" {
		return out
	}
	s := urlScrubRe.ReplaceAllString(reply, " ")
	collectValues(s, out)
	return out
}

func collectValues(s string, out map[string]struct{}) {
	for _, m := range vnMoneyRe.FindAllStringSubmatch(s, -1) {
		if v, ok := parseVNMoney(m[1], m[2], m[3], m[4]); ok && v >= 1000 {
			out[strconv.FormatInt(v, 10)] = struct{}{}
		}
	}
	for _, raw := range plainNumberRe.FindAllString(s, -1) {
		digits := numSepReplacer.Replace(raw)
		if v, err := strconv.ParseInt(digits, 10, 64); err == nil && v >= 1000 {
			out[strconv.FormatInt(v, 10)] = struct{}{}
		}
	}
	for _, raw := range secretCodeRe.FindAllString(s, -1) {
		if hasLetterAndDigit(raw) {
			out[strings.ToUpper(raw)] = struct{}{}
		}
	}
}

func parseVNMoney(whole, frac, unit, tail string) (int64, bool) {
	base, err := strconv.ParseFloat(whole, 64)
	if err != nil {
		return 0, false
	}
	if frac != "" {
		f, err := strconv.ParseFloat("0."+frac, 64)
		if err != nil {
			return 0, false
		}
		base += f
	}
	var mult float64
	switch strings.ToLower(unit) {
	case "tỷ", "ty":
		mult = 1e9
	case "triệu", "trieu", "tr":
		mult = 1e6
	case "nghìn", "nghin", "ngàn", "ngan", "k":
		mult = 1e3
	default:
		return 0, false
	}
	total := base * mult
	if tail != "" && frac == "" {
		tVal, err := strconv.ParseFloat(tail, 64)
		if err == nil {
			scale := math.Pow(10, float64(len(tail)))
			total += (tVal / scale) * mult
		}
	}
	return int64(math.Round(total)), true
}

func hasLetterAndDigit(s string) bool {
	var hasL, hasD bool
	for _, r := range s {
		if unicode.IsLetter(r) {
			hasL = true
		} else if unicode.IsDigit(r) {
			hasD = true
		}
	}
	return hasL && hasD
}
