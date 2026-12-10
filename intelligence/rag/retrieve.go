package rag

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"maps"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

func NewMemoryIndex(tenant string, docs []Document) *MemoryIndex {
	ix := &MemoryIndex{tenant: tenant, MinScore: 2.0, vocab: &lazyVocab{}, sections: &lazySections{}}
	for i := range docs {
		d := &docs[i]
		if d.Tenant != tenant {
			continue
		}
		ix.docs = append(ix.docs, d)

		add := func(seq int, text, scored string, whole *wholeTable, path, label string) {
			ix.chunks = append(ix.chunks, chunk{doc: d, seq: seq, text: text, terms: indexTerms(d.Title + " " + scored), key: EmbedKey(d.Title + ": " + text), whole: whole,
				pos: len(ix.chunks), path: path, label: label})
		}
		items := parseBody(d.Body)
		tables := map[int]*wholeTable{}
		for _, it := range items {
			if it.table && it.text != "" {
				t := tables[it.hseq]
				if t == nil {
					t = &wholeTable{seq: it.hseq, text: pathLine(it.path) + it.header}
					tables[it.hseq] = t
				}
				t.text += "\n" + it.text
				t.rows++
			}
		}
		for _, it := range items {
			if t := tables[it.hseq]; it.tail != "" && t != nil {
				t.seq, t.text = it.seq, pathLine(it.path)+it.text+it.tail
			}
		}
		for _, t := range tables {
			if t.runes = utf8.RuneCountInString(t.text); t.rows > maxTableRows || t.runes > maxTableRunes {
				t.text = ""
			}
		}
		for _, it := range items {

			pre := pathLine(it.path)
			switch {
			case !it.table:
				var whole *wholeTable
				if it.tail != "" {
					whole = tables[it.hseq]
				}
				add(it.seq, pre+it.text+it.tail, it.path+" "+it.text, whole, it.path, "")
			case it.text == "":
				add(it.seq, pre+it.header, it.path+" "+it.header, nil, it.path, "")
			default:

				add(it.seq, pre+it.header+"\n"+it.text, it.text, tables[it.hseq], it.path, cells(it.text)[0])
			}
		}
	}
	return ix
}

func pathLine(path string) string {
	if path == "" {
		return ""
	}
	return path + "\n"
}

func allowed(d *Document, pr contracts.Principal) bool {
	for _, r := range pr.Roles {
		for _, a := range d.ACL {
			if r == a {
				return true
			}
		}
	}
	return false
}

func (ix *MemoryIndex) visible(d *Document, pr contracts.Principal) bool {
	if len(d.Scope) == 0 {
		return allowed(d, pr)
	}
	for _, r := range pr.Roles {
		if !slices.Contains(d.ACL, r) {
			continue
		}
		one := pr
		one.Roles = []string{r}
		if ix.InScope != nil && ix.InScope(one, d.Scope) {
			return true
		}
	}
	return false
}

func servable(d *Document, today string) bool {
	return (d.Status == "" || d.Status == StatusApproved) &&
		(d.EffectiveFrom == "" || today >= d.EffectiveFrom) && (d.EffectiveTo == "" || today < d.EffectiveTo)
}

func (ix *MemoryIndex) today() string {
	if ix.Now != nil {
		return ix.Now().Format(dateLayout)
	}

	return time.Now().Format(dateLayout)
}

func (ix *MemoryIndex) notice(id string, kind NoticeKind, pr contracts.Principal) *VersionNotice {
	n := &VersionNotice{Kind: kind, DocumentID: id}
	top := -1
	for _, d := range ix.docs {
		if d.ID == id && ix.visible(d, pr) {
			if d.Version > top {
				n.Title, top = d.Title, d.Version
			}
			n.Versions = append(n.Versions, VersionInfo{Version: d.Version, Status: d.Status, EffectiveFrom: d.EffectiveFrom, EffectiveTo: d.EffectiveTo, Hold: d.Hold})
		}
	}
	slices.SortFunc(n.Versions, func(a, b VersionInfo) int { return a.Version - b.Version })
	return n
}

func (ix *MemoryIndex) Retrieve(ctx context.Context, pr contracts.Principal, query string, k int) ([]contracts.Evidence, error) {
	if string(pr.TenantID) != ix.tenant {
		return nil, contracts.Errorf(contracts.FaultPolicy, "principal không thuộc tenant của chỉ mục tri thức")
	}

	topic := ""
	if kq, ok := contracts.KnowledgeQueryFrom(ctx); ok {
		topic = kq.Topic
		c := *ix
		if !kq.AsOf.IsZero() {
			c.Now = func() time.Time { return kq.AsOf }
		}
		if kq.InScope != nil {
			c.InScope = kq.InScope
		}
		ix = &c
	}
	today := ix.today()
	serving := map[string]int{}
	live := map[string]bool{}
	vis := map[*Document]bool{}
	for _, d := range ix.docs {
		if vis[d] = ix.visible(d, pr); !vis[d] {
			continue
		}
		if servable(d, today) {
			serving[d.ID]++
		}
		live[d.ID] = live[d.ID] || d.Status != StatusSuperseded
	}

	df, seen := map[string]int{}, 0
	for i := range ix.chunks {
		if vis[ix.chunks[i].doc] {
			seen++
			for t := range ix.chunks[i].terms {
				df[t]++
			}
		}
	}
	rep := report(ctx)
	*rep = contracts.RetrievalReport{Path: "từ khoá", Chunks: seen}
	if ix.Semantic != nil {
		rep.Path = "lai, cosine"
		if ix.Semantic.Reranker != nil {
			rep.Path = "lai, xếp lại"
		}
	}
	for d, v := range vis {
		if v {
			rep.Docs++
			if !servable(d, today) {
				rep.NotServable++
			}
		}
	}
	if miss := ix.missingSections(query, vis); miss != "" {
		rep.Silence = "câu hỏi nhắc mục không có trong tài liệu người hỏi thấy: " + contracts.Quote(miss)
		return []contracts.Evidence{}, nil
	}
	if ix.Semantic != nil && ix.Semantic.MinScore > 0 {
		return ix.hybrid(ctx, pr, query, k, today, vis, serving, live, df, seen)
	}

	if tq := queryTerms(topic); len(tq) > 0 {
		docs, in := map[string]bool{}, map[string]map[string]bool{}
		for i := range ix.chunks {
			if c := &ix.chunks[i]; vis[c.doc] {
				docs[c.doc.ID] = true
				for t := range tq {
					if c.terms[t] {
						if in[t] == nil {
							in[t] = map[string]bool{}
						}
						in[t][c.doc.ID] = true
					}
				}
			}
		}
		unknown, common := 0, 0
		for t := range tq {
			switch n := len(in[t]); {
			case n == 0:
				unknown++
			case len(docs) >= commonMinDocs && n == len(docs):
				common++
			}
		}
		if n := len(tq) - common; n > 0 && 2*unknown >= n {
			rep.Silence = fmt.Sprintf("chủ đề ngoài kho: %d / %d từ của chủ đề không có trong đoạn nào người hỏi thấy", unknown, n)
			if common > 0 {
				rep.Silence += fmt.Sprintf(" (không tính %d từ chung có ở mọi tài liệu)", common)
			}
			return []contracts.Evidence{}, nil
		}
	}
	if ix.Semantic != nil {
		return ix.hybrid(ctx, pr, query, k, today, vis, serving, live, df, seen)
	}
	q := slices.Sorted(maps.Keys(queryTerms(query)))
	type scored struct {
		c *chunk
		s float64
	}
	var hits []scored
	noticeID, noticeScore := "", -1.0
	for i := range ix.chunks {
		c := &ix.chunks[i]
		if !vis[c.doc] {
			continue
		}
		s := idfScore(c, q, df, seen)
		if s < ix.MinScore {
			continue
		}
		switch id := c.doc.ID; {
		case serving[id] == 1 && servable(c.doc, today):
			hits = append(hits, scored{c, s})
		case serving[id] != 1 && live[id] && (s > noticeScore || s == noticeScore && id < noticeID):
			noticeID, noticeScore = id, s
		}

	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].s != hits[j].s {
			return hits[i].s > hits[j].s
		}
		if hits[i].c.doc.ID != hits[j].c.doc.ID {
			return hits[i].c.doc.ID < hits[j].c.doc.ID
		}
		return hits[i].c.seq < hits[j].c.seq
	})
	if noticeID != "" && (len(hits) == 0 || noticeScore >= hits[0].s) {
		kind := NoticeNoEffective
		if serving[noticeID] > 1 {
			kind = NoticeConflict
		}
		return nil, ix.notice(noticeID, kind, pr)
	}
	if len(hits) == 0 {
		rep.Silence = fmt.Sprintf("không đoạn nào đạt ngưỡng từ khoá %.3f", ix.MinScore)
	}
	dup, kept := dupText(), hits[:0]
	for _, h := range hits {
		if !dup(h.c) {
			kept = append(kept, h)
		}
	}
	hits = kept
	if len(hits) > k {
		rep.Beyond, hits = len(hits)-k, hits[:k]
	}
	out, cs := make([]contracts.Evidence, 0, len(hits)), make([]*chunk, 0, len(hits))
	for _, h := range hits {
		out, cs = append(out, evidenceOf(h.c, h.s)), append(cs, h.c)
	}
	cs, out = ix.extend(ctx, query, df, seen, func(c *chunk) bool {
		return vis[c.doc] && serving[c.doc.ID] == 1 && servable(c.doc, today)
	}, cs, out)
	return widen(ctx, cs, out), nil
}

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

func report(ctx context.Context) *contracts.RetrievalReport {
	if kq, ok := contracts.KnowledgeQueryFrom(ctx); ok && kq.Report != nil {
		return kq.Report
	}
	return &contracts.RetrievalReport{}
}

func idfScore(c *chunk, q []string, df map[string]int, seen int) float64 {
	s := 0.0
	for _, t := range q {
		if c.terms[t] {
			s += math.Log(1 + float64(seen)/float64(df[t]))
		}
	}
	return s
}

func dupText() func(*chunk) bool {
	seen := map[string]bool{}
	return func(c *chunk) bool {
		k := strings.ToLower(normalization.CollapseSpaces(normalization.NFC(c.text)))
		if seen[k] {
			return true
		}
		seen[k] = true
		return false
	}
}

func evidenceOf(c *chunk, score float64) contracts.Evidence {
	return contracts.Evidence{
		ID: evidenceID(c.doc, c.seq), Kind: contracts.EvidencePassage, Text: c.text,
		Source: contracts.SourceRef{SourceType: "document", Name: c.doc.Title, DocumentID: c.doc.ID,
			DocumentVersion: c.doc.Version},
		Confidence: score,
	}
}

func evidenceID(d *Document, seq int) string {
	if d.Version > 0 {
		return fmt.Sprintf("%s@v%d#%d", d.ID, d.Version, seq)
	}
	return fmt.Sprintf("%s#%d", d.ID, seq)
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
