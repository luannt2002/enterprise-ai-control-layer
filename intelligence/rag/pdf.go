package rag

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func pdfClean(text string, headings []*regexp.Regexp) (string, []string) {
	pages := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\f")
	lines := make([][]string, len(pages))
	for i, p := range pages {
		lines[i] = strings.Split(p, "\n")
	}
	drop := map[[2]int]string{}
	edges := func(i int) (first, last int) {
		first, last = -1, -1
		for j, l := range lines[i] {
			if strings.TrimSpace(l) != "" && drop[[2]int{i, j}] == "" {
				if first < 0 {
					first = j
				}
				last = j
			}
		}
		return first, last
	}
	seq := map[[2]int][][2]int{}
	for i := range lines {
		first, last := edges(i)
		for at, j := range []int{first, last} {
			if m := pageNumber.FindStringSubmatch(strings.TrimSpace(lines[i][max(j, 0)])); j >= 0 && m != nil {
				n, _ := strconv.Atoi(m[1])
				seq[[2]int{at, n - i}] = append(seq[[2]int{at, n - i}], [2]int{i, j})
			}
		}
	}
	for _, where := range seq {
		if len(where) >= pdfPageSeq {
			for _, w := range where {
				drop[w] = "số trang"
			}
		}
	}

	type pos struct {
		top bool
		key string
	}
	at := map[pos][][2]int{}
	for i := range lines {
		first, last := edges(i)
		if first < 0 {
			continue
		}
		top, bottom := pos{true, strings.Join(strings.Fields(lines[i][first]), " ")}, pos{false, strings.Join(strings.Fields(lines[i][last]), " ")}
		at[top] = append(at[top], [2]int{i, first})
		if last != first {
			at[bottom] = append(at[bottom], [2]int{i, last})
		}
	}
	for _, where := range at {
		if len(where) >= pdfRepeatPages {
			for _, w := range where[1:] {
				drop[w] = fmt.Sprintf("dòng lặp ở %d trang (giữ lần đầu, trang %d)", len(where), where[0][0]+1)
			}
		}
	}

	var widths []int
	for i := range lines {
		for j, l := range lines[i] {
			if strings.TrimSpace(l) != "" && drop[[2]int{i, j}] == "" {
				widths = append(widths, utf8.RuneCountInString(strings.TrimRight(l, " \t")))
			}
		}
	}
	slices.Sort(widths)
	wrap := 0
	if len(widths) > 0 {
		wrap = int(pdfWrap * float64(widths[len(widths)/2]))
	}
	var out, dropped []string
	blank := false
	lastW, lastIndent := 0, 0
	for i := range lines {
		first, last := edges(i)
		for j, l := range lines[i] {
			if why := drop[[2]int{i, j}]; why != "" {
				dropped = append(dropped, fmt.Sprintf("trang %d: %s %q", i+1, why, strings.TrimSpace(l)))
				continue
			}
			t := strings.TrimSpace(l)
			if t == "" {
				if j > first && j < last {
					blank = true
				}
				continue
			}
			w, indent := utf8.RuneCountInString(strings.TrimRight(l, " \t")), utf8.RuneCountInString(l)-utf8.RuneCountInString(strings.TrimLeft(l, " \t"))

			full := lastW >= wrap && indent < lastIndent+pdfIndent
			lastW, lastIndent = w, indent
			if n := len(out); n > 0 && !blank && continues(strings.TrimSpace(out[n-1]), t, full, headings) {
				out[n-1] = strings.TrimRight(out[n-1], " \t") + " " + t
				continue
			}
			if blank {
				out = append(out, "")
			}
			out, blank = append(out, l), false
		}
	}
	return strings.Join(out, "\n") + "\n", dropped
}

func pdfLines(text string, headings []*regexp.Regexp) string {
	s, _ := pdfClean(text, headings)
	return s
}

const pdfWrap = 0.85

const pdfIndent = 10

const pdfPageSeq = 2

const pdfRepeatPages = 3

var (
	pageNumber = regexp.MustCompile(`^(?i:(?:trang|page|p\.?)\s*)?[-–—]?\s*(\d{1,4})\s*(?:(?:/|of|trên)\s*\d{1,4})?\s*[-–—]?$`)
	layoutGap  = regexp.MustCompile(`\S {3,}\S`)
	numberedHd = regexp.MustCompile(`^\d{1,3}(?:\.\d{1,3})+\.?\s`)
	pdfBullet  = regexp.MustCompile(`^[o◦▪▫■□●○·]\s`)
)

func continues(prev, next string, full bool, headings []*regexp.Regexp) bool {
	last, _ := utf8.DecodeLastRuneInString(prev)
	first, _ := utf8.DecodeRuneInString(next)
	switch {
	case strings.ContainsRune(".:!?…：", last),
		last == ';' && !unicode.IsLower(first),
		strings.HasPrefix(prev, "|") || strings.HasPrefix(next, "|"),
		layoutGap.MatchString(prev) || layoutGap.MatchString(next),
		markerRank(next) > 0 || numberedHd.MatchString(next) || pdfBullet.MatchString(next),
		pageNumber.MatchString(prev) || pageNumber.MatchString(next),
		upperLine(prev):
		return false
	}
	for _, re := range headings {
		if re.MatchString(next) || re.MatchString(prev) && !unicode.IsLower(first) {
			return false
		}
	}
	return unicode.IsLower(first) || unicode.IsDigit(first) || full && (unicode.IsLetter(first) || first == '(')
}

func upperLine(l string) bool {
	return strings.ContainsFunc(l, unicode.IsLetter) && !strings.ContainsFunc(l, unicode.IsLower)
}
