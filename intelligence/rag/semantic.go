package rag

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

type Embedder interface {
	Embed(ctx context.Context, texts []string, query bool) ([][]float32, error)
	Name() string
}

type Reranker interface {
	Rerank(ctx context.Context, query string, docs []string) ([]float64, error)
}

type Semantic struct {
	Embedder Embedder

	Vectors  map[string][]float32
	Reranker Reranker
	Pool     int

	MinScore float64

	ChunkFloor, MinRatio float64
}

const rrfK = 60

func EmbedKey(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:])
}

func embedText(c *chunk) string { return c.doc.Title + ": " + c.text }

func releasable(d *Document) bool { return d.Status == "" || d.Status == StatusApproved }

func (ix *MemoryIndex) EmbedTexts() []string {
	seen := map[string]bool{}
	var out []string
	for i := range ix.chunks {
		if !releasable(ix.chunks[i].doc) {
			continue
		}
		if t := embedText(&ix.chunks[i]); !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

func cosine(a, b []float32) float64 {
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / math.Sqrt(na*nb)
}

func (ix *MemoryIndex) hybrid(ctx context.Context, pr contracts.Principal, query string, k int, today string,
	vis map[*Document]bool, serving map[string]int, live map[string]bool, df map[string]int, seen int) ([]contracts.Evidence, error) {
	sem := ix.Semantic
	q := slices.Sorted(maps.Keys(queryTerms(query)))
	type cand struct {
		c                   *chunk
		kw, cos, rrf, score float64
	}

	var cs []*cand
	for i := range ix.chunks {
		c := &ix.chunks[i]
		id := c.doc.ID
		if vis[c.doc] && releasable(c.doc) && (serving[id] == 1 && servable(c.doc, today) || serving[id] != 1 && live[id]) {
			cs = append(cs, &cand{c: c, kw: idfScore(c, q, df, seen)})
		}
	}
	if len(cs) == 0 {
		report(ctx).Silence = "không đoạn nào làm căn cứ được trong tài liệu người hỏi thấy"
		return []contracts.Evidence{}, nil
	}

	missing := 0
	for _, x := range cs {
		if _, ok := sem.Vectors[x.c.key]; !ok {
			missing++
		}
	}
	if missing > 0 {
		return nil, contracts.Errorf(contracts.FaultData, fmt.Sprintf("chỉ mục thiếu vector của %d đoạn trong không gian %s — chạy nhúng lại kho", missing, sem.Embedder.Name()))
	}

	if rq, changes, ok := ix.restoreDiacritics(query, vis); ok {
		query, report(ctx).Restored = rq, changes
	}
	qv, err := sem.Embedder.Embed(ctx, []string{query}, true)
	if err != nil {
		return nil, err
	}
	if len(qv) != 1 {
		return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("embedder trả %d vector cho một câu hỏi", len(qv)))
	}
	for _, x := range cs {
		v := sem.Vectors[x.c.key]
		if len(v) != len(qv[0]) {
			return nil, contracts.Errorf(contracts.FaultData, fmt.Sprintf("vector đã lưu %d chiều, câu hỏi %d chiều (không gian %s) — chạy nhúng lại kho", len(v), len(qv[0]), sem.Embedder.Name()))
		}
		x.cos = cosine(qv[0], v)
	}

	order := func(score func(*cand) float64) func(a, b *cand) int {
		return func(a, b *cand) int {
			if sa, sb := score(a), score(b); sa != sb {
				if sa > sb {
					return -1
				}
				return 1
			}
			if c := strings.Compare(a.c.doc.ID, b.c.doc.ID); c != 0 {
				return c
			}
			if a.c.doc.Version != b.c.doc.Version {
				return a.c.doc.Version - b.c.doc.Version
			}
			return a.c.seq - b.c.seq
		}
	}

	byKw := slices.DeleteFunc(slices.Clone(cs), func(x *cand) bool { return x.kw == 0 || x.kw < ix.MinScore })
	slices.SortFunc(byKw, order(func(x *cand) float64 { return x.kw }))
	for r, x := range byKw {
		x.rrf += 1 / float64(rrfK+r+1)
	}
	slices.SortFunc(cs, order(func(x *cand) float64 { return x.cos }))
	gate := cs[0].cos
	for r, x := range cs {
		x.rrf += 1 / float64(rrfK+r+1)
		x.score = x.cos
	}
	slices.SortFunc(cs, order(func(x *cand) float64 { return x.rrf }))
	n := sem.Pool
	if n <= 0 {
		n = 30
	}
	pool := cs[:min(n, len(cs))]
	if sem.Reranker != nil {
		texts := make([]string, len(pool))
		for i, x := range pool {
			texts[i] = embedText(x.c)
		}
		scores, err := sem.Reranker.Rerank(ctx, query, texts)
		if err != nil {
			return nil, err
		}
		if len(scores) != len(pool) {
			return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("reranker trả %d điểm cho %d đoạn", len(scores), len(pool)))
		}
		for i, x := range pool {
			x.score = scores[i]
		}
		slices.SortFunc(pool, order(func(x *cand) float64 { return x.score }))
		gate = pool[0].score
	}
	if gate < sem.MinScore {
		name := "cosine"
		if sem.Reranker != nil {
			name = "điểm xếp lại"
		}
		report(ctx).Silence = fmt.Sprintf("%s của đoạn đầu %.3f < ngưỡng %.3f", name, gate, sem.MinScore)
		return []contracts.Evidence{}, nil
	}
	if id := pool[0].c.doc.ID; serving[id] != 1 {
		kind := NoticeNoEffective
		if serving[id] > 1 {
			kind = NoticeConflict
		}
		return nil, ix.notice(id, kind, pr)
	}
	out, picked, rep, dup := []contracts.Evidence{}, []*chunk{}, report(ctx), dupText()
	kq, _ := contracts.KnowledgeQueryFrom(ctx)

	floor := kq.Answer && sem.ChunkFloor > 0
	var floored []string
	drop := map[*chunk]bool{}
	for _, x := range pool {
		below := floor && (x.score < sem.ChunkFloor || x.score < sem.MinRatio*gate)
		switch {
		case serving[x.c.doc.ID] != 1 || !servable(x.c.doc, today):
		case dup(x.c):
		case len(out)+len(floored) < k && below:
			floored, drop[x.c] = append(floored, fmt.Sprintf("%s %.3f", evidenceID(x.c.doc, x.c.seq), x.score)), true
		case len(out)+len(floored) < k:
			out, picked = append(out, evidenceOf(x.c, x.score)), append(picked, x.c)
		case x.score >= sem.MinScore && !below:
			rep.Beyond++
		}
	}
	if len(floored) > 0 {
		drops := ""
		if sem.MinRatio > 0 {
			drops = fmt.Sprintf(", tụt dưới %.2f × điểm đoạn đầu %.3f", sem.MinRatio, gate)
		}
		rep.Floored = fmt.Sprintf("sàn từng đoạn loại %d đoạn khỏi ngữ cảnh (sàn %.3f%s): %s", len(floored), sem.ChunkFloor, drops, strings.Join(floored, ", "))
	}
	picked, out = ix.extend(ctx, query, df, seen, func(c *chunk) bool {
		return vis[c.doc] && releasable(c.doc) && serving[c.doc.ID] == 1 && servable(c.doc, today) && !drop[c]
	}, picked, out)
	return widen(ctx, picked, out), nil
}

var wordRe = regexp.MustCompile(`[\p{L}\p{N}]+`)

type docVocab map[[2]string]map[[2]string]int

type lazyVocab struct {
	once sync.Once
	m    map[*Document]docVocab
}

func (ix *MemoryIndex) vocabs() map[*Document]docVocab {
	ix.vocab.once.Do(func() {
		ix.vocab.m = make(map[*Document]docVocab, len(ix.docs))
		for _, d := range ix.docs {
			ix.vocab.m[d] = vocabOf(d.Title + "\n" + d.Body)
		}
	})
	return ix.vocab.m
}

func vocabOf(text string) docVocab {
	t := strings.ToLower(normalization.NFC(text))
	loc := wordRe.FindAllStringIndex(t, -1)
	v := docVocab{}
	for i := 1; i < len(loc); i++ {
		if strings.Trim(t[loc[i-1][1]:loc[i][0]], " \t") != "" {
			continue
		}
		a, b := t[loc[i-1][0]:loc[i-1][1]], t[loc[i][0]:loc[i][1]]
		k := [2]string{normalization.Fold(a), normalization.Fold(b)}
		if v[k] == nil {
			v[k] = map[[2]string]int{}
		}
		v[k][[2]string{a, b}]++
	}
	return v
}

func restorable(q string, l []int) bool {
	w := q[l[0]:l[1]]
	if strings.ContainsFunc(w, unicode.IsDigit) || utf8.RuneCountInString(w) > 1 && strings.ToUpper(w) == w {
		return false
	}
	code := func(r rune) bool { return strings.ContainsRune("-.@/_:\\#+=", r) || unicode.IsDigit(r) }
	before, _ := utf8.DecodeLastRuneInString(q[:l[0]])
	after, _ := utf8.DecodeRuneInString(q[l[1]:])
	return !(l[0] > 0 && code(before)) && !(l[1] < len(q) && code(after))
}

func (ix *MemoryIndex) restoreDiacritics(query string, vis map[*Document]bool) (string, string, bool) {
	q := normalization.NFC(query)
	if normalization.Fold(q) != strings.ToLower(q) {
		return query, "", false
	}
	loc := wordRe.FindAllStringIndex(q, -1)
	if len(loc) > maxRestoreWords {
		return query, "", false
	}
	pair := func(i int) ([2]string, bool) {
		if i+1 >= len(loc) || !restorable(q, loc[i]) || !restorable(q, loc[i+1]) || strings.Trim(q[loc[i][1]:loc[i+1][0]], " \t") != "" {
			return [2]string{}, false
		}
		return [2]string{strings.ToLower(q[loc[i][0]:loc[i][1]]), strings.ToLower(q[loc[i+1][0]:loc[i+1][1]])}, true
	}
	out := make([]string, len(loc))
	for i := range loc {
		k, ok := pair(i)
		if !ok {
			continue
		}
		counts := map[[2]string]int{}
		for d, v := range ix.vocabs() {
			if vis[d] {
				for form, n := range v[k] {
					counts[form] += n
				}
			}
		}
		best, ok := bestForm(counts)
		if !ok || out[i] != "" && out[i] != best[0] {
			continue
		}
		for j, w := range []string{best[0], best[1]} {
			if out[i+j] == "" {
				out[i+j] = w
			}
		}
	}
	var b strings.Builder
	var changes []string
	last := 0
	for i, l := range loc {
		orig, w := q[l[0]:l[1]], out[i]
		if w == "" || w == strings.ToLower(orig) {
			w = orig
		} else {
			if r, _ := utf8.DecodeRuneInString(orig); unicode.IsUpper(r) {
				first, n := utf8.DecodeRuneInString(w)
				w = string(unicode.ToUpper(first)) + w[n:]
			}
			changes = append(changes, orig+" → "+w)
		}
		b.WriteString(q[last:l[0]] + w)
		last = l[1]
	}
	if len(changes) == 0 {
		return query, "", false
	}
	return b.String() + q[last:], strings.Join(changes, ", "), true
}

const maxRestoreWords = 64

func bestForm(counts map[[2]string]int) ([2]string, bool) {
	var best [2]string
	top, ties := 0, 0
	for f, n := range counts {
		switch {
		case n > top:
			best, top, ties = f, n, 1
		case n == top:
			ties++
		}
	}
	return best, ties == 1
}
