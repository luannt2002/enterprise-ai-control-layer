package main

import (
	"regexp"
	"strconv"
	"strings"
)

var unitNumber = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)(?:\s*[-–—]\s*(\d+(?:[.,]\d+)?))?\s*(%|°\s?c|[μµ]m|um|mpa[.·]?s|cps?|ku|mn/m|gu|nm|mm|phút|giây)(?:[^\p{L}\p{N}]|$)`)

var anyNumber = regexp.MustCompile(`\d+(?:[.,]\d+)*`)

const maxUnverifiedListed = 12

func numForms(s string) []string {
	var out []string
	for _, c := range []string{strings.ReplaceAll(s, ",", "."), strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")} {
		if f, err := strconv.ParseFloat(c, 64); err == nil {
			out = append(out, strconv.FormatFloat(f, 'f', -1, 64))
		}
	}
	return out
}

func unverifiedNumbers(answer string, haystack ...string) []string {
	known := map[string]bool{}
	for _, h := range haystack {
		for _, n := range anyNumber.FindAllString(h, -1) {
			for _, f := range numForms(n) {
				known[f] = true
			}
		}
	}
	ok := func(n string) bool {
		if n == "" {
			return true
		}
		for _, f := range numForms(n) {
			if known[f] {
				return true
			}
		}
		return false
	}
	var out []string
	for _, m := range unitNumber.FindAllStringSubmatch(answer, -1) {
		if ok(m[1]) && ok(m[2]) {
			continue
		}
		s := strings.TrimRight(strings.TrimSpace(m[0]), " ,.;:)]")
		if !contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

func unverifiedNote(nums []string, withImages bool) string {
	if len(nums) == 0 || withImages {
		return ""
	}
	more := ""
	if len(nums) > maxUnverifiedListed {
		more = " …"
		nums = nums[:maxUnverifiedListed]
	}
	return "Số chưa đối chiếu được với chữ của tệp / tài liệu đã nạp: " + strings.Join(nums, "; ") + more
}
