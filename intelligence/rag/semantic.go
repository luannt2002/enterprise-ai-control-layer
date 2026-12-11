package rag

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type Embedder interface {
	Embed(ctx context.Context, texts []string, query bool) ([][]float32, error)
	Name() string
}

type Reranker interface {
	Rerank(ctx context.Context, query string, docs []string) ([]float64, error)
}

type Semantic struct {
	Embedder             Embedder
	Vectors              map[string][]float32
	Reranker             Reranker
	Calibrator           ScoreCalibrator
	Pool                 int
	MinScore             float64
	ChunkFloor, MinRatio float64
}

const rrfK = 60

func EmbedKey(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:])
}

func embedText(c *chunk) string {
	t := c.text
	if c.table {
		t = CleanTabularForEmbedding(stripSyntheticPathLine(t, c.doc.Title), 120, 6)
	}
	if s := strings.TrimSpace(c.doc.Summary); s != "" {
		return c.doc.Title + " (" + s + "): " + t
	}
	return c.doc.Title + ": " + t
}

func stripSyntheticPathLine(text, title string) string {
	idx := strings.IndexByte(text, '\n')
	if idx < 0 {
		return text
	}
	first := strings.TrimSpace(text[:idx])
	if strings.EqualFold(first, strings.TrimSpace(title)) || syntheticPartitionHeadingRe.MatchString(first) {
		return text[idx+1:]
	}
	return text
}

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
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	res := dot / math.Sqrt(na*nb)
	if math.IsNaN(res) || math.IsInf(res, 0) {
		return 0
	}
	return res
}

type hybridCand struct {
	c                   *chunk
	kw, cos, rrf, score float64
}

func candOrder(score func(*hybridCand) float64) func(a, b *hybridCand) int {
	return func(a, b *hybridCand) int {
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

func (ix *MemoryIndex) hybrid(ctx context.Context, pr contracts.Principal, query string, k int, today string,
	vis map[*Document]bool, serving map[string]int, live map[string]bool, df map[string]int, seen int, avgDocLen float64) ([]contracts.Evidence, error) {
	sem := ix.Semantic
	q := slices.Sorted(maps.Keys(queryTerms(query)))

	var cs []*hybridCand
	for i := range ix.chunks {
		c := &ix.chunks[i]
		id := c.doc.ID
		if vis[c.doc] && releasable(c.doc) && (serving[id] == 1 && servable(c.doc, today) || serving[id] != 1 && live[id]) {
			cs = append(cs, &hybridCand{c: c, kw: ix.lexicalScore(c, q, df, seen, avgDocLen)})
		}
	}
	if len(cs) == 0 {
		report(ctx).Silence = "không đoạn nào làm căn cứ được trong tài liệu người hỏi thấy"
		return []contracts.Evidence{}, nil
	}

	if rq, changes, ok := ix.restoreDiacritics(query, vis); ok {
		query, report(ctx).Restored = rq, changes
	}
	qvec, err := scoreCosine(ctx, sem, query, cs)
	if err != nil {
		return nil, err
	}
	cacheKey := ""
	if ix.Cache != nil {
		cacheKey = CacheKey(ctx, pr, query, k)
	}
	if ix.Cache != nil && cacheKey != "" && len(qvec) > 0 {
		if cached, rep, ok := ix.Cache.GetSemantic(CacheScope(ctx, pr, k), qvec, 0.96); ok {
			if dst := report(ctx); dst != nil {
				*dst = rep
			}
			return cached, nil
		}
	}

	pool, gate, err := ix.fuseAndRerank(ctx, sem, query, cs)
	if err != nil {
		return nil, err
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
	out := ix.selectHybridResults(ctx, sem, query, k, today, gate, pool, vis, serving, df, seen)
	if ix.Cache != nil && cacheKey != "" && len(qvec) > 0 {
		var rep contracts.RetrievalReport
		if src := report(ctx); src != nil {
			rep = *src
		}
		ix.Cache.PutWithVector(pr.TenantID, cacheKey, CacheScope(ctx, pr, k), qvec, out, rep)
	}
	return out, nil
}

func scoreCosine(ctx context.Context, sem *Semantic, query string, cs []*hybridCand) ([]float32, error) {
	missing := 0
	for _, x := range cs {
		if _, ok := sem.Vectors[x.c.key]; !ok {
			missing++
		}
	}
	if missing > 0 {
		return nil, contracts.Errorf(contracts.FaultData, fmt.Sprintf("chỉ mục thiếu vector của %d đoạn trong không gian %s — chạy nhúng lại kho", missing, sem.Embedder.Name()))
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
	return qv[0], nil
}

func (ix *MemoryIndex) fuseAndRerank(ctx context.Context, sem *Semantic, query string, cs []*hybridCand) ([]*hybridCand, float64, error) {
	byKw := slices.DeleteFunc(slices.Clone(cs), func(x *hybridCand) bool { return x.kw == 0 || x.kw < ix.MinScore })
	slices.SortFunc(byKw, candOrder(func(x *hybridCand) float64 { return x.kw }))
	for r, x := range byKw {
		x.rrf += 1 / float64(rrfK+r+1)
	}
	slices.SortFunc(cs, candOrder(func(x *hybridCand) float64 { return x.cos }))
	gate := cs[0].cos
	for r, x := range cs {
		x.rrf += 1 / float64(rrfK+r+1)
		x.score = x.cos
	}
	slices.SortFunc(cs, candOrder(func(x *hybridCand) float64 { return x.rrf }))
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
			return nil, 0, err
		}
		if len(scores) != len(pool) {
			return nil, 0, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("reranker trả %d điểm cho %d đoạn", len(scores), len(pool)))
		}
		if sem.Calibrator != nil {
			scores = sem.Calibrator.Calibrate(scores)
		}
		for i, x := range pool {
			x.score = scores[i]
		}
		if ix.Booster != nil {
			for _, x := range pool {
				if b := ix.Booster.Compute(query, embedText(x.c)); b > x.score {
					x.score = b
				}
			}
		}
		slices.SortFunc(pool, candOrder(func(x *hybridCand) float64 { return x.score }))
		gate = pool[0].score
	} else if ix.Booster != nil {
		for _, x := range pool {
			if b := ix.Booster.Compute(query, embedText(x.c)); b > x.score {
				x.score = b
			}
		}
		slices.SortFunc(pool, candOrder(func(x *hybridCand) float64 { return x.score }))
		gate = pool[0].score
	}
	return pool, gate, nil
}

func (ix *MemoryIndex) selectHybridResults(ctx context.Context, sem *Semantic, query string, k int, today string, gate float64,
	pool []*hybridCand, vis map[*Document]bool, serving map[string]int, df map[string]int, seen int) []contracts.Evidence {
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
	return widen(ctx, picked, out)
}
