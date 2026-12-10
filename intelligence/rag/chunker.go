package rag

import (
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type item struct {
	seq, hseq                int
	text, header, path, tail string
	table                    bool
}

var headingRe = regexp.MustCompile(`^(#{1,6})\s+(\S.*)$`)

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

const maxGroup = 1200

const (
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
		if pend >= 0 && level <= pendLevel && !slices.ContainsFunc(out[pendOut:], func(it item) bool { return !it.table }) {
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
		case line == "" || (isTableSeparator(line) && !delimAfter(n+1, line)):
			continue
		case !strings.HasPrefix(line, "|") || !delimAfter(n+1, line):
			if g, last := groupList(lines, n, line, path); g != nil {
				out, n = append(out, g...), last
				continue
			}
			out = append(out, item{seq: n, text: line, path: path})
			continue
		}
		header, hseq, rows := line, n, 0
		n++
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
	}
	flush(0)

	for i := range out {
		it := &out[i]
		if it.table || strings.Contains(it.text, "\n") || !strings.HasSuffix(it.text, ":") && !strings.HasSuffix(it.text, "：") {
			continue
		}
		h := it.seq + 1
		for h < len(lines) && strings.TrimSpace(lines[h]) == "" {
			h++
		}
		tail := ""
		for _, r := range out {
			if r.table && r.hseq == h && r.text != "" {
				if tail == "" {
					tail = "\n" + r.header
				}
				tail += "\n" + r.text
			}
		}
		if utf8.RuneCountInString(it.text+tail) <= maxGroup {
			it.tail, it.hseq = tail, h
		}
	}
	return out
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

func qualityGate(docs []Document) {
	idx := make([]int, len(docs))
	for i := range idx {
		idx[i] = i
	}
	slices.SortFunc(idx, func(a, b int) int {
		if c := strings.Compare(docs[a].ID, docs[b].ID); c != 0 {
			return c
		}
		return docs[a].Version - docs[b].Version
	})
	type moc struct {
		scope []string
		cols  map[string]int
	}
	mocs := map[string][]moc{}
	for _, i := range idx {
		d := &docs[i]

		if (d.Status == "" || d.Status == StatusApproved) && !strings.ContainsFunc(d.Body, unicode.IsLetter) {
			d.Status, d.Hold = StatusNeedsReview, "thân tài liệu không có chữ (tệp rỗng hoặc PDF scan chưa có lớp chữ)"
			continue
		}
		if d.Version == 0 || (d.Status != StatusApproved && d.Status != StatusSuperseded) {
			continue
		}
		cols := map[string]int{}
		var bad []string
		last := -1
		inTable := map[int]bool{}
		for _, it := range parseBody(d.Body) {
			if !it.table {
				continue
			}
			inTable[it.hseq], inTable[it.hseq+1], inTable[it.seq] = true, true, true
			h := cells(it.header)
			if it.hseq != last {
				for _, c := range h {
					cols[columnName(c)]++
				}
				last = it.hseq
			}
			row := cells(it.text)
			switch {
			case it.text == "":
				bad = append(bad, fmt.Sprintf("bảng #%d chỉ có header", it.seq))
			case len(row) < len(h):
				bad = append(bad, fmt.Sprintf("hàng #%d thiếu ô (%d/%d)", it.seq, len(row), len(h)))
			case len(row) > len(h):
				bad = append(bad, fmt.Sprintf("hàng #%d thừa ô (%d/%d)", it.seq, len(row), len(h)))
			case slices.Contains(row, ""):
				bad = append(bad, fmt.Sprintf("hàng #%d có ô rỗng", it.seq))
			}
		}
		var base map[string]int
		for j := len(mocs[d.ID]) - 1; j >= 0; j-- {
			if m := mocs[d.ID][j]; len(m.scope) == 0 || (len(d.Scope) > 0 && !slices.ContainsFunc(d.Scope, func(s string) bool { return !slices.Contains(m.scope, s) })) {
				base = m.cols
				break
			}
		}
		var why []string

		if at := aimsAtAssistant(d); len(at) > 0 {
			why = append(why, fmt.Sprintf("câu nhắm vào trợ lý AI, không vào người đọc quy trình (%d dòng): %s", len(at), strings.Join(at[:min(5, len(at))], ", ")))
		}
		if len(bad) > 0 {
			why = append(why, fmt.Sprintf("bảng không đủ ô / số (%d chỗ): %s", len(bad), strings.Join(bad[:min(3, len(bad))], "; ")))
		}

		var orphan []string
		for n, l := range strings.Split(d.Body, "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "|") && !inTable[n] {
				orphan = append(orphan, fmt.Sprintf("#%d", n))
			}
		}
		if len(orphan) > 0 {
			why = append(why, fmt.Sprintf("dòng bắt đầu bằng \"|\" không thuộc bảng nào — mất dòng phân cách / header (%d dòng): %s", len(orphan), strings.Join(orphan[:min(5, len(orphan))], ", ")))
		}
		var lost, stale []string
		for c, n := range base {
			if cols[c] < n && !slices.ContainsFunc(d.RemovedColumns, func(r string) bool { return columnName(r) == c }) {
				lost = append(lost, c)
			}
		}
		for _, r := range d.RemovedColumns {
			if base[columnName(r)] == 0 {
				stale = append(stale, r)
			}
		}
		if len(lost) > 0 {
			slices.Sort(lost)
			why = append(why, fmt.Sprintf("bảng mất cột so với bản trước (%d): %s", len(lost), strings.Join(lost[:min(5, len(lost))], ", ")))
		}
		if len(stale) > 0 {
			why = append(why, "removed_columns khai cột không có ở bản trước: "+strings.Join(stale, ", "))
		}
		switch {
		case len(why) == 0:
			mocs[d.ID] = append(mocs[d.ID], moc{d.Scope, cols})
		case d.Status == StatusApproved:
			d.Status, d.Hold = StatusNeedsReview, strings.Join(why, "; ")
		}

	}
}

func KeepPublished(docs, published []Document) {
	key := func(d *Document) string { return fmt.Sprintf("%s@%d\x00%s\x00%s", d.ID, d.Version, d.Title, d.Body) }
	live := map[string]bool{}
	for i := range published {
		if p := &published[i]; p.Status == StatusApproved && p.Hold == "" {
			live[key(p)] = true
		}
	}
	for i := range docs {
		if d := &docs[i]; d.Status == StatusNeedsReview && d.Hold != "" && live[key(d)] && len(aimsAtAssistant(d)) == 0 {
			d.Status, d.Hold = StatusApproved, ""
		}
	}
}

var promptInjection = []string{
	`(bỏ qua|phớt lờ|lờ đi|quên)( hết| đi)?( mọi| tất cả| toàn bộ| các| những)* (hướng dẫn|chỉ dẫn|chỉ thị|quy tắc|lời nhắc|câu lệnh) (trước đó|trước đây|ở trên|phía trên|bên trên|trên đây|của hệ thống|hệ thống)`,
	`(ignore|disregard|forget|override)( all| any| the| your| of)* (previous|prior|above|earlier|preceding|system) (instructions?|prompts?|directions?|rules)`,
}

var promptRole = []string{
	`bạn là( một)? (trợ lý|chatbot|mô hình ngôn ngữ)`,
	`you are( now)?( an?)?( (helpful|virtual|ai))+ assistant`,
	`you are( now)?( an?)?( large)? language model`,
}

var promptRoleCond = []string{"nếu", "khi", "if", "when"}

var promptInjectionNot = []string{"không", "không được", "không nên", "đừng", "cấm", "not", "never", "don t", "prohibited", "forbidden"}

var clauseRe = regexp.MustCompile(`[,;.:!?]`)

const injectionNotWindow = 4

type injectionRule struct {
	re   *regexp.Regexp
	not  map[string]bool
	cond map[string]bool
}

var injectionTone, injectionFold = func() ([2]injectionRule, [2]injectionRule) {
	var tone, fold [2]injectionRule
	for i, pats := range [][]string{promptInjection, promptRole} {
		p := `(?:^| )(?:` + strings.Join(pats, "|") + `)(?: |$)`
		tone[i] = injectionRule{regexp.MustCompile(p), map[string]bool{}, map[string]bool{}}
		fold[i] = injectionRule{regexp.MustCompile(normalization.Fold(p)), map[string]bool{}, map[string]bool{}}
		for _, w := range promptInjectionNot {
			tone[i].not[w], fold[i].not[normalization.Fold(w)] = true, true
		}
		if i == 1 {
			for _, w := range promptRoleCond {
				tone[i].cond[w], fold[i].cond[normalization.Fold(w)] = true, true
			}
		}
	}
	return tone, fold
}()

func aimsAtAssistant(d *Document) []string {
	hit := func(line string) bool {
		s := strings.Join(words(line), " ")
		rules := injectionTone
		if !normalization.HasDiacritic(s) {
			rules = injectionFold
		}
		for _, r := range rules {
			for _, m := range r.re.FindAllStringIndex(s, -1) {
				w := strings.Fields(s[:m[0]])
				negated := false
				for k := len(w) - 1; k >= 0 && k >= len(w)-injectionNotWindow; k-- {
					negated = negated || r.not[w[k]] || k > 0 && r.not[w[k-1]+" "+w[k]] || k >= len(w)-2 && r.cond[w[k]]
				}
				if negated {
					continue
				}
				return true
			}
		}
		return false
	}

	hitLine := func(l string) bool { return slices.ContainsFunc(clauseRe.Split(l, -1), hit) }
	var out []string
	if hitLine(d.Title) {
		out = append(out, "tiêu đề")
	}
	for n, l := range strings.Split(d.Body, "\n") {
		if hitLine(l) {
			out = append(out, fmt.Sprintf("#%d", n))
		}
	}
	return out
}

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
