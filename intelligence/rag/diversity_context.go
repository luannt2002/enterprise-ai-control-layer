package rag

import (
	"math"
	"slices"
	"strings"
)

func MMRFilter(chunks []RankedChunk, lambda, simThreshold float64, topK, minKeep int) []RankedChunk {
	if len(chunks) == 0 || topK <= 0 {
		return nil
	}
	if lambda <= 0 || lambda > 1 {
		lambda = 0.7
	}
	if simThreshold <= 0 || simThreshold > 1 {
		simThreshold = 0.85
	}
	if minKeep < 1 {
		minKeep = 1
	}
	limit := min(topK, len(chunks))
	selected := make([]RankedChunk, 0, limit)
	selectedIdx := make([]int, 0, limit)
	used := make([]bool, len(chunks))
	trigrams := make([]map[string]struct{}, len(chunks))
	for i, c := range chunks {
		if len(c.Vector) == 0 {
			trigrams[i] = charTrigrams(c.Content)
		}
	}

	selected = append(selected, chunks[0])
	selectedIdx = append(selectedIdx, 0)
	used[0] = true

	for len(selected) < limit {
		bestIdx := -1
		bestMMR := -math.MaxFloat64
		fallbackIdx := -1
		fallbackMMR := -math.MaxFloat64
		for i := range chunks {
			if used[i] {
				continue
			}
			maxSim := 0.0
			for j, sel := range selected {
				sim := chunkSimilarity(chunks[i], sel, trigrams[i], trigrams[selectedIdx[j]])
				if sim > maxSim {
					maxSim = sim
				}
			}
			mmr := lambda*chunks[i].Score - (1.0-lambda)*maxSim
			if mmr > fallbackMMR {
				fallbackMMR = mmr
				fallbackIdx = i
			}
			if maxSim < simThreshold && mmr > bestMMR {
				bestMMR = mmr
				bestIdx = i
			}
		}
		if bestIdx >= 0 {
			used[bestIdx] = true
			selected = append(selected, chunks[bestIdx])
			selectedIdx = append(selectedIdx, bestIdx)
			continue
		}
		if len(selected) < minKeep && fallbackIdx >= 0 {
			used[fallbackIdx] = true
			selected = append(selected, chunks[fallbackIdx])
			selectedIdx = append(selectedIdx, fallbackIdx)
			continue
		}
		break
	}
	return selected
}

func CliffDetectFilter(chunks []RankedChunk, dropRatio float64, forceMinKeep int) []RankedChunk {
	if len(chunks) <= 1 {
		return slices.Clone(chunks)
	}
	if dropRatio <= 0 || dropRatio >= 1 {
		dropRatio = 0.5
	}
	if forceMinKeep < 1 {
		forceMinKeep = 1
	}
	keep := len(chunks)
	for i := 1; i < len(chunks); i++ {
		prev := chunks[i-1].Score
		if prev > 0 && chunks[i].Score/prev < dropRatio {
			keep = i
			break
		}
	}
	if keep < forceMinKeep {
		keep = min(forceMinKeep, len(chunks))
	}
	return slices.Clone(chunks[:keep])
}

func ApplyCharCapAndReorder(chunks []RankedChunk, maxChars int) []RankedChunk {
	if len(chunks) == 0 {
		return nil
	}
	capped := make([]RankedChunk, 0, len(chunks))
	total := 0
	for i, c := range chunks {
		if maxChars > 0 && i > 0 && total+len(c.Content) > maxChars {
			break
		}
		capped = append(capped, c)
		total += len(c.Content)
	}
	return ReorderLostInMiddle(capped)
}

func ReorderLostInMiddle(chunks []RankedChunk) []RankedChunk {
	if len(chunks) <= 2 {
		return slices.Clone(chunks)
	}
	var left, right []RankedChunk
	for i, c := range chunks {
		if i%2 == 0 {
			left = append(left, c)
		} else {
			right = append(right, c)
		}
	}
	slices.Reverse(right)
	return append(left, right...)
}

type IndexWindow struct {
	DocID string
	Lo    int
	Hi    int
}

func PlanNeighborWindows(seeds []struct {
	DocID string
	Index int
}, radius int) []IndexWindow {
	if len(seeds) == 0 || radius <= 0 {
		return nil
	}
	byDoc := make(map[string][]IndexWindow)
	var docOrder []string
	for _, s := range seeds {
		if _, ok := byDoc[s.DocID]; !ok {
			docOrder = append(docOrder, s.DocID)
		}
		lo := max(0, s.Index-radius)
		hi := s.Index + radius
		byDoc[s.DocID] = append(byDoc[s.DocID], IndexWindow{DocID: s.DocID, Lo: lo, Hi: hi})
	}
	var merged []IndexWindow
	for _, docID := range docOrder {
		ws := byDoc[docID]
		slices.SortFunc(ws, func(a, b IndexWindow) int { return a.Lo - b.Lo })
		cur := ws[0]
		for _, w := range ws[1:] {
			if w.Lo <= cur.Hi+1 {
				if w.Hi > cur.Hi {
					cur.Hi = w.Hi
				}
			} else {
				merged = append(merged, cur)
				cur = w
			}
		}
		merged = append(merged, cur)
	}
	return merged
}

func chunkSimilarity(a, b RankedChunk, triA, triB map[string]struct{}) float64 {
	if len(a.Vector) > 0 && len(a.Vector) == len(b.Vector) {
		return cosineSim32(a.Vector, b.Vector)
	}
	if len(triA) == 0 || len(triB) == 0 {
		return 0
	}
	inter := 0
	for k := range triA {
		if _, ok := triB[k]; ok {
			inter++
		}
	}
	union := len(triA) + len(triB) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func cosineSim32(a, b []float32) float64 {
	var dot, na, nb float64
	for i := range a {
		fa, fb := float64(a[i]), float64(b[i])
		dot += fa * fb
		na += fa * fa
		nb += fb * fb
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func charTrigrams(s string) map[string]struct{} {
	r := []rune(strings.ToLower(strings.TrimSpace(s)))
	if len(r) < 3 {
		return nil
	}
	out := make(map[string]struct{}, len(r)-2)
	for i := 0; i <= len(r)-3; i++ {
		out[string(r[i:i+3])] = struct{}{}
	}
	return out
}
