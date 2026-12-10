package rag

import "math"

type LexicalScorer interface {
	Score(c *chunk, q []string, df map[string]int, seen int, avgDocLen float64) float64
}

type IDFScorer struct{}

func (IDFScorer) Score(c *chunk, q []string, df map[string]int, seen int, _ float64) float64 {
	return idfScore(c, q, df, seen)
}

type BM25Scorer struct {
	K1 float64
	B  float64
}

func DefaultBM25Scorer() BM25Scorer {
	return BM25Scorer{K1: 1.5, B: 0.75}
}

func (s BM25Scorer) Score(c *chunk, q []string, df map[string]int, seen int, avgDocLen float64) float64 {
	if c == nil || seen <= 0 || len(q) == 0 {
		return 0
	}
	k1 := s.K1
	if k1 <= 0 || math.IsNaN(k1) || math.IsInf(k1, 0) {
		k1 = 1.5
	}
	b := s.B
	if b < 0 || b > 1 || math.IsNaN(b) || math.IsInf(b, 0) {
		b = 0.75
	}
	dl := float64(max(1, c.docLen))
	avg := avgDocLen
	if avg <= 0 {
		avg = dl
	}
	norm := 1.0 - b + b*(dl/avg)
	total := 0.0
	n := float64(seen)
	for _, t := range q {
		tf := c.terms[t]
		if tf <= 0 {
			continue
		}
		docFreq := float64(df[t])
		idf := math.Log(1.0 + (n-docFreq+0.5)/(docFreq+0.5))
		f := float64(tf)
		total += idf * (f * (k1 + 1.0)) / (f + k1*norm)
	}
	return total
}
