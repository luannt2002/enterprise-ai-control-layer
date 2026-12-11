package rag

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

type item struct {
	seq, hseq                int
	text, header, path, tail string
	table                    bool
}

var (
	headingRe                   = regexp.MustCompile(`^(#{1,6})\s+(\S.*)$`)
	syntheticPartitionHeadingRe = regexp.MustCompile(`—\s+\d+\.\.\d+\s+\(\d+/\d+\)$`)
)

var markerRes = []*regexp.Regexp{
	regexp.MustCompile(`^\d{1,3}[.)]\s`),
	regexp.MustCompile(`^[a-zđ]\)\s`),
	regexp.MustCompile(`^\([ivx]+\)\s`),
	regexp.MustCompile(`^[-*•–]\s`),
	regexp.MustCompile(`^\+\s`),
}

func markerRank(line string) int {
	for i, re := range markerRes {
		if re.MatchString(line) {
			return i + 1
		}
	}
	return 0
}

const (
	maxGroup      = 1200
	maxTableRows  = 60
	maxTableRunes = 8000
)

func parseBody(body string) []item {
	lines := strings.Split(body, "\n")

	delimAfter := func(i int, h string) bool {
		if i >= len(lines) {
			return false
		}
		l := strings.TrimSpace(lines[i])
		return isTableSeparator(l) && len(cells(l)) == len(cells(h))
	}
	var out []item
	var stack []string
	path := ""
	join := func(s []string) string {
		return strings.Join(slices.DeleteFunc(slices.Clone(s), func(x string) bool { return x == "" }), " › ")
	}

	pend, pendOut, pendLevel, pendText, pendPath := -1, 0, 0, "", ""
	flush := func(level int) {
		if pend >= 0 && level <= pendLevel && !syntheticPartitionHeadingRe.MatchString(pendText) && !slices.ContainsFunc(out[pendOut:], func(it item) bool { return !it.table }) {
			out = slices.Insert(out, pendOut, item{seq: pend, text: pendText, path: pendPath})
		}
	}
	for n := 0; n < len(lines); n++ {
		line := strings.TrimSpace(lines[n])
		if m := headingRe.FindStringSubmatch(line); m != nil {
			level := len(m[1])
			flush(level)
			for len(stack) < level-1 {
				stack = append(stack, "")
			}
			stack = append(stack[:level-1], strings.TrimSpace(m[2]))
			path = join(stack)
			pend, pendOut, pendLevel, pendText, pendPath = n, len(out), level, stack[level-1], join(stack[:level-1])
			continue
		}
		switch {
		case line == "" || isDecorativeRule(line) || (isTableSeparator(line) && !delimAfter(n+1, line)):
			continue
		case !strings.HasPrefix(line, "|") || !delimAfter(n+1, line):
			if g, last := groupList(lines, n, line, path); g != nil {
				out, n = append(out, g...), last
				continue
			}
			out = append(out, item{seq: n, text: line, path: path})
			continue
		}
		var tbl []item
		tbl, n = parseTable(lines, n, line, path, delimAfter)
		out = append(out, tbl...)
	}
	flush(0)
	attachTableLeadIns(lines, out)
	return mergeOrphanHeadings(out)
}

func isDecorativeRule(line string) bool {
	if utf8.RuneCountInString(line) < 3 {
		return false
	}
	for _, r := range line {
		if !strings.ContainsRune("_-=*─━—– ", r) {
			return false
		}
	}
	return strings.TrimSpace(line) != ""
}

func isOrphanHeading(it item) bool {
	if it.table || it.tail != "" || strings.Contains(it.text, "\n") {
		return false
	}
	t := strings.TrimSpace(it.text)
	n := utf8.RuneCountInString(t)
	if n == 0 || n >= 45 {
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(t)
	return !strings.ContainsRune(".?!;:", last)
}

func mergeOrphanHeadings(in []item) []item {
	if len(in) < 2 {
		return in
	}
	out := make([]item, 0, len(in))
	for i := 0; i < len(in); i++ {
		if !isOrphanHeading(in[i]) {
			out = append(out, in[i])
			continue
		}
		j := i
		var prefix strings.Builder
		prefix.WriteString(in[i].text)
		for j+1 < len(in) && isOrphanHeading(in[j+1]) && in[j+1].path == in[i].path &&
			utf8.RuneCountInString(prefix.String())+1+utf8.RuneCountInString(in[j+1].text) <= maxGroup {
			j++
			prefix.WriteByte('\n')
			prefix.WriteString(in[j].text)
		}
		if j+1 < len(in) && !in[j+1].table && in[j+1].path == in[i].path &&
			utf8.RuneCountInString(prefix.String())+1+utf8.RuneCountInString(in[j+1].text) <= maxGroup {
			merged := in[j+1]
			merged.seq = in[i].seq
			merged.text = prefix.String() + "\n" + merged.text
			out = append(out, merged)
			i = j + 1
			continue
		}
		for k := i; k <= j; k++ {
			out = append(out, in[k])
		}
		i = j
	}
	return out
}

func parseTable(lines []string, start int, header, path string, delimAfter func(int, string) bool) ([]item, int) {
	var out []item
	hseq, rows, n := start, 0, start+1
	for n+1 < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[n+1]), "|") {
		n++
		row := strings.TrimSpace(lines[n])
		if delimAfter(n+1, row) && longDelim(lines[n+1]) {
			if rows == 0 {
				out = append(out, item{seq: hseq, hseq: hseq, header: header, path: path, table: true})
			}
			header, hseq, rows = row, n, 0
			n++
			continue
		}
		out = append(out, item{seq: n, hseq: hseq, text: row, header: header, path: path, table: true})
		rows++
	}
	if rows == 0 {
		out = append(out, item{seq: hseq, hseq: hseq, header: header, path: path, table: true})
	}
	return out, n
}

func attachTableLeadIns(lines []string, out []item) {
	tableByHseq := make(map[int][]item)
	for _, r := range out {
		if r.table && r.text != "" {
			tableByHseq[r.hseq] = append(tableByHseq[r.hseq], r)
		}
	}
	for i := range out {
		it := &out[i]
		if it.table || strings.Contains(it.text, "\n") || (!strings.HasSuffix(it.text, ":") && !strings.HasSuffix(it.text, "：")) {
			continue
		}
		h := it.seq + 1
		for h < len(lines) && strings.TrimSpace(lines[h]) == "" {
			h++
		}
		rows := tableByHseq[h]
		if len(rows) == 0 {
			continue
		}
		var b strings.Builder
		b.WriteString("\n")
		b.WriteString(rows[0].header)
		for _, r := range rows {
			b.WriteString("\n")
			b.WriteString(r.text)
		}
		tail := b.String()
		if utf8.RuneCountInString(it.text+tail) <= maxGroup {
			it.tail, it.hseq = tail, h
		}
	}
}

func groupList(lines []string, n int, lead, path string) ([]item, int) {
	if !strings.HasSuffix(lead, ":") && !strings.HasSuffix(lead, "：") {
		return nil, n
	}
	leadRank, rank := markerRank(lead), 0
	var kids []int
	for j := n + 1; j < len(lines); j++ {
		l := strings.TrimSpace(lines[j])
		if l == "" {
			continue
		}
		r := markerRank(l)
		if rank == 0 {
			if r <= leadRank {
				break
			}
			rank = r
		}
		if r < rank {
			break
		}
		kids = append(kids, j)
	}
	if len(kids) == 0 {
		return nil, n
	}
	type block struct {
		seq  int
		text string
	}
	var blocks []block
	for _, j := range kids {
		l := strings.TrimSpace(lines[j])
		if markerRank(l) == rank {
			blocks = append(blocks, block{j, l})
		} else {
			blocks[len(blocks)-1].text += "\n" + l
		}
	}
	var out []item
	seq, text := n, lead
	for _, b := range blocks {
		if text != lead && utf8.RuneCountInString(text)+1+utf8.RuneCountInString(b.text) > maxGroup {
			out = append(out, item{seq: seq, text: text, path: path})
			seq, text = b.seq, lead
		}
		text += "\n" + b.text
	}
	return append(out, item{seq: seq, text: text, path: path}), kids[len(kids)-1]
}

func longDelim(line string) bool {
	for _, c := range cells(line) {
		if len(strings.Trim(c, ":")) < 3 {
			return false
		}
	}
	return true
}

func cells(row string) []string {
	row = strings.TrimPrefix(strings.TrimSpace(row), "|")
	if strings.HasSuffix(row, "|") && !strings.HasSuffix(row, "\\|") {
		row = row[:len(row)-1]
	}
	var out []string
	var b strings.Builder
	for i := 0; i < len(row); i++ {
		switch {
		case row[i] == '\\' && i+1 < len(row) && row[i+1] == '|':
			b.WriteByte('|')
			i++
		case row[i] == '|':
			out = append(out, strings.TrimSpace(b.String()))
			b.Reset()
		default:
			b.WriteByte(row[i])
		}
	}
	return append(out, strings.TrimSpace(b.String()))
}

func columnName(c string) string { return strings.Join(strings.Fields(normalization.NFC(c)), " ") }

func isTableSeparator(line string) bool {
	if !strings.HasPrefix(line, "|") {
		return false
	}
	for _, c := range cells(line) {
		c = strings.TrimSuffix(strings.TrimPrefix(c, ":"), ":")
		if c == "" || strings.Trim(c, "-") != "" {
			return false
		}
	}
	return true
}
