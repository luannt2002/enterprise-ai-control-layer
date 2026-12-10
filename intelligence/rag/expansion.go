package rag

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

func (ix *MemoryIndex) extend(ctx context.Context, query string, df map[string]int, seen int, ok func(*chunk) bool, cs []*chunk,
	out []contracts.Evidence) ([]*chunk, []contracts.Evidence) {
	kq, has := contracts.KnowledgeQueryFrom(ctx)
	if !has || (kq.AdjacentChunks <= 0 && (kq.TableSlots <= 0 || !kq.WholeTables)) || len(cs) == 0 {
		return cs, out
	}
	in := map[*chunk]bool{}
	for _, c := range cs {
		in[c] = true
	}

	floor := out[len(out)-1].Confidence
	var lines []string
	if n := kq.AdjacentChunks; n > 0 {
		var ncs []*chunk
		near := func(c *chunk, d int) *chunk {
			p := c.pos + d
			if p < 0 || p >= len(ix.chunks) {
				return nil
			}
			x := &ix.chunks[p]
			if x.doc != c.doc || x.path != c.path || x.label != "" || x.whole != nil || in[x] || !ok(x) {
				return nil
			}
			return x
		}
		budget := max(len(cs), 2*n)
		for i, c := range cs {
			if c.label != "" || c.whole != nil || budget <= 0 {
				continue
			}
			var before, after []*chunk
			for d := 1; d <= n && budget > 0; d++ {
				x := near(c, -d)
				if x == nil {
					break
				}
				before, in[x], budget = append([]*chunk{x}, before...), true, budget-1
			}
			for d := 1; d <= n && budget > 0; d++ {
				x := near(c, d)
				if x == nil {
					break
				}
				after, in[x], budget = append(after, x), true, budget-1
			}
			for _, x := range before {
				ncs = append(ncs, x)
				lines = append(lines, fmt.Sprintf("%s: đoạn kề trước %s (cùng mục)", evidenceID(x.doc, x.seq), out[i].ID))
			}
			for _, x := range after {
				ncs = append(ncs, x)
				lines = append(lines, fmt.Sprintf("%s: đoạn kề sau %s (cùng mục)", evidenceID(x.doc, x.seq), out[i].ID))
			}
		}
		for _, x := range ncs {
			cs, out = append(cs, x), append(out, evidenceOf(x, floor))
		}
	}
	if n := kq.TableSlots; n > 0 && kq.WholeTables {
		have := map[*wholeTable]bool{}
		for _, c := range cs {
			if c.whole != nil {
				have[c.whole] = true
			}
		}
		q := slices.Sorted(maps.Keys(queryTerms(query)))
		best := map[*wholeTable]*chunk{}
		score := map[*wholeTable]float64{}
		for i := range ix.chunks {
			c := &ix.chunks[i]
			if c.label == "" || c.whole == nil || c.whole.text == "" || have[c.whole] || !labelAsked(c.label, query) || !ok(c) {
				continue
			}
			if s := idfScore(c, q, df, seen); best[c.whole] == nil || s > score[c.whole] {
				best[c.whole], score[c.whole] = c, s
			}
		}
		tabs := slices.Collect(maps.Keys(best))
		slices.SortFunc(tabs, func(a, b *wholeTable) int {
			if score[a] != score[b] {
				if score[a] > score[b] {
					return -1
				}
				return 1
			}
			if c := strings.Compare(best[a].doc.ID, best[b].doc.ID); c != 0 {
				return c
			}
			return a.seq - b.seq
		})
		for _, t := range tabs[:min(n, len(tabs))] {
			c := best[t]
			cs, out = append(cs, c), append(out, evidenceOf(c, floor))
			lines = append(lines, fmt.Sprintf("%s: thêm bảng — hàng «%s» khớp chỉ tiêu câu hỏi nêu, điểm từ khoá %.2f", evidenceID(c.doc, c.seq), c.label, score[t]))
		}
	}
	report(ctx).Added = strings.Join(lines, "\n")
	return cs, out
}

func labelAsked(label, query string) bool {
	if i := strings.IndexAny(label, "(0123456789,:"); i >= 0 {
		label = label[:i]
	}
	var w []string
	for _, x := range strings.Fields(label) {
		if f := normalization.Fold(strings.ToLower(x)); f == "tai" || f == "o" {
			break
		}
		w = append(w, x)
	}
	return len(w) >= 2 && normalization.ContainsPhrase(query, strings.Join(w, " "))
}

const commonMinDocs = 3

var (
	numbered      = regexp.MustCompile(`(\pL+)\s+([0-9]+|[IVXLCDM]+|[A-Z])(?:$|[^\pL\pN])`)
	numberedRange = regexp.MustCompile(`(\pL+)\s+([0-9]+)\s*[-–—]\s*([0-9]+)(?:$|[^\pL\pN])`)
	subRef        = regexp.MustCompile(`(\pL+)\s+([0-9]+)\s+(\pL+)\s+([0-9]+|[IVXLCDM]+|[A-Z])(?:$|[^\pL\pN])`)
	itemNo        = regexp.MustCompile(`^([0-9]{1,3})[.)]\s`)
)

func sectionRef(word, label string) string {
	switch {
	case label[0] >= '0' && label[0] <= '9':
		if label = strings.TrimLeft(label, "0"); label == "" {
			label = "0"
		}
	case strings.Trim(label, "IVXLCDM") == "":
		val := map[byte]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}
		n := 0
		for i := range len(label) {
			if v := val[label[i]]; i+1 < len(label) && v < val[label[i+1]] {
				n -= v
			} else {
				n += v
			}
		}
		label = strconv.Itoa(n)
	default:
		label = strings.ToLower(label)
	}
	return strings.ToLower(normalization.NFC(word)) + " " + label
}

type lazySections struct {
	once     sync.Once
	prefixes map[*Document]map[string]int
	occurs   map[*Document]map[string]bool
	subs     map[*Document]map[string]bool
	items    map[*Document]map[string]map[string]bool
}

func (ix *MemoryIndex) sectionsOf() *lazySections {
	s := ix.sections
	s.once.Do(func() {
		s.prefixes, s.occurs = map[*Document]map[string]int{}, map[*Document]map[string]bool{}
		s.subs, s.items = map[*Document]map[string]bool{}, map[*Document]map[string]map[string]bool{}
		for _, d := range ix.docs {
			ps, oc, sub, its := map[string]int{}, map[string]bool{}, map[string]bool{}, map[string]map[string]bool{}
			cur := ""
			for _, l := range strings.Split(d.Body, "\n") {
				if h := headingRe.FindStringSubmatch(strings.TrimSpace(l)); h != nil {
					cur = ""
					if m := numbered.FindStringSubmatchIndex(h[2]); m != nil && m[0] == 0 {
						cur = sectionRef(h[2][m[2]:m[3]], h[2][m[4]:m[5]])
						ps[strings.Fields(cur)[0]]++
					}
				} else if m := itemNo.FindStringSubmatch(strings.TrimSpace(l)); m != nil && cur != "" {
					if its[cur] == nil {
						its[cur] = map[string]bool{}
					}
					its[cur][strings.Fields(sectionRef("x", m[1]))[1]] = true
				}
			}
			text := normalization.NFC(d.Title + "\n" + d.Body)
			for _, m := range numbered.FindAllStringSubmatch(text, -1) {
				oc[sectionRef(m[1], m[2])] = true
			}
			for _, m := range numberedRange.FindAllStringSubmatch(text, -1) {
				a, _ := strconv.Atoi(m[2])
				b, _ := strconv.Atoi(m[3])
				for n := a; n <= b && b-a <= 500; n++ {
					oc[sectionRef(m[1], strconv.Itoa(n))] = true
				}
			}
			for _, m := range subRef.FindAllStringSubmatch(text, -1) {
				if p := strings.Fields(sectionRef(m[3], m[4]))[0]; ps[p] > 0 {
					sub[strings.Fields(sectionRef(m[1], m[2]))[0]+" "+p] = true
				}
			}
			s.prefixes[d], s.occurs[d], s.subs[d], s.items[d] = ps, oc, sub, its
		}
	})
	return s
}

func (ix *MemoryIndex) missingSections(query string, vis map[*Document]bool) string {
	q := normalization.NFC(query)
	allCaps := strings.ToUpper(q) == q
	sec := ix.sectionsOf()
	var refs []string

	for _, m := range subRef.FindAllStringSubmatchIndex(q, -1) {
		if allCaps && (q[m[8]] < '0' || q[m[8]] > '9') {
			continue
		}
		child, parent := sectionRef(q[m[2]:m[3]], q[m[4]:m[5]]), sectionRef(q[m[6]:m[7]], q[m[8]:m[9]])
		c, p := strings.Fields(child), strings.Fields(parent)[0]
		known, listed, has := false, false, false
		for d, sub := range sec.subs {
			if vis[d] {
				known = known || sub[c[0]+" "+p]
				listed = listed || len(sec.items[d][parent]) > 0
				has = has || sec.items[d][parent][c[1]]
			}
		}
		if known && listed && !has {
			refs = append(refs, child+" "+parent)
			q = q[:m[0]] + strings.Repeat(" ", m[1]-m[0]) + q[m[1]:]
		}
	}
	for _, m := range numbered.FindAllStringSubmatch(q, -1) {
		if allCaps && (m[2][0] < '0' || m[2][0] > '9') {
			continue
		}
		ref := sectionRef(m[1], m[2])
		p, n := strings.Fields(ref)[0], 0
		for d, ps := range sec.prefixes {
			if vis[d] {
				n += ps[p]
			}
		}
		if n < 2 {
			continue
		}
		for d, oc := range sec.occurs {
			if vis[d] && oc[ref] {
				return ""
			}
		}
		refs = append(refs, ref)
	}
	slices.Sort(refs)
	return strings.Join(slices.Compact(refs), ", ")
}

func widen(ctx context.Context, cs []*chunk, out []contracts.Evidence) []contracts.Evidence {
	if kq, ok := contracts.KnowledgeQueryFrom(ctx); !ok || !kq.WholeTables {
		return out
	}
	res, lines, at := make([]contracts.Evidence, 0, len(out)), []string{}, map[*wholeTable]int{}
	for i, c := range cs {
		t := c.whole
		j, seen := at[t]
		switch {
		case t == nil:
			res = append(res, out[i])
			continue
		case t.text == "":
			res = append(res, out[i])
			if !seen {
				lines = append(lines, fmt.Sprintf("bảng %s: %d hàng / %d ký tự, vượt trần %d hàng / %d ký tự — không mở rộng, giữ từng hàng đã chấm:",
					evidenceID(c.doc, t.seq), t.rows, t.runes, maxTableRows, maxTableRunes))
			}
		case !seen:
			e := out[i]
			e.ID, e.Text = evidenceID(c.doc, t.seq), t.text
			res = append(res, e)
			lines = append(lines, fmt.Sprintf("%s: mở rộng thành cả bảng (%d hàng, %d ký tự) từ đoạn đã chấm:", e.ID, t.rows, t.runes))
		}
		if !seen {
			j = len(lines) - 1
			at[t] = j
		}
		lines[j] += fmt.Sprintf(" #%d", c.seq)
	}
	report(ctx).Tables = strings.Join(lines, "\n")
	return res
}
