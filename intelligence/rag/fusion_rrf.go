package rag

import (
	"slices"
	"strings"
)

type RankedChunk struct {
	ID        string
	ParentID  string
	Entity    string
	ChunkType string
	Content   string
	Score     float64
	Vector    []float32
}

func RRFRoundRobin(lists [][]RankedChunk, rrfK, topK, perEntityQuota int) []RankedChunk {
	if rrfK <= 0 {
		rrfK = 60
	}
	if topK <= 0 {
		return nil
	}
	fused := make(map[string]RankedChunk)
	for _, list := range lists {
		for rank, item := range list {
			if item.ID == "" {
				continue
			}
			cur, ok := fused[item.ID]
			if !ok {
				cur = item
				cur.Score = 0
			}
			cur.Score += 1.0 / float64(rrfK+rank+1)
			fused[item.ID] = cur
		}
	}
	global := make([]RankedChunk, 0, len(fused))
	for _, item := range fused {
		global = append(global, item)
	}
	slices.SortStableFunc(global, func(a, b RankedChunk) int {
		if a.Score > b.Score {
			return -1
		}
		if a.Score < b.Score {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	if perEntityQuota <= 0 || len(global) <= topK {
		if len(global) > topK {
			return global[:topK]
		}
		return global
	}

	byEntity := make(map[string][]RankedChunk)
	var entities []string
	for _, item := range global {
		ent := strings.TrimSpace(item.Entity)
		if ent == "" {
			continue
		}
		if _, ok := byEntity[ent]; !ok {
			entities = append(entities, ent)
		}
		byEntity[ent] = append(byEntity[ent], item)
	}

	selected := make([]RankedChunk, 0, topK)
	picked := make(map[string]struct{}, topK)
	for round := 0; round < perEntityQuota && len(selected) < topK; round++ {
		for _, ent := range entities {
			if len(selected) >= topK {
				break
			}
			bucket := byEntity[ent]
			if round >= len(bucket) {
				continue
			}
			cand := bucket[round]
			if _, ok := picked[cand.ID]; ok {
				continue
			}
			picked[cand.ID] = struct{}{}
			selected = append(selected, cand)
		}
	}
	for _, cand := range global {
		if len(selected) >= topK {
			break
		}
		if _, ok := picked[cand.ID]; ok {
			continue
		}
		picked[cand.ID] = struct{}{}
		selected = append(selected, cand)
	}
	return selected
}

func AutoMergeSiblings(chunks []RankedChunk, parentContent map[string]string, siblingThreshold, maxParents int) []RankedChunk {
	if siblingThreshold < 2 {
		siblingThreshold = 2
	}
	if maxParents <= 0 {
		maxParents = 4
	}
	countByParent := make(map[string]int)
	maxScoreByParent := make(map[string]float64)
	for _, c := range chunks {
		if c.ParentID == "" {
			continue
		}
		if _, hasParent := parentContent[c.ParentID]; !hasParent {
			continue
		}
		countByParent[c.ParentID]++
		if c.Score > maxScoreByParent[c.ParentID] {
			maxScoreByParent[c.ParentID] = c.Score
		}
	}
	mergedParents := make(map[string]bool)
	emittedParents := make(map[string]bool)
	out := make([]RankedChunk, 0, len(chunks))
	for _, c := range chunks {
		if c.ParentID != "" && countByParent[c.ParentID] >= siblingThreshold {
			if !mergedParents[c.ParentID] && len(mergedParents) < maxParents {
				mergedParents[c.ParentID] = true
			}
			if mergedParents[c.ParentID] {
				if !emittedParents[c.ParentID] {
					emittedParents[c.ParentID] = true
					out = append(out, RankedChunk{
						ID:        c.ParentID,
						ParentID:  c.ParentID,
						Entity:    c.Entity,
						ChunkType: "parent",
						Content:   parentContent[c.ParentID],
						Score:     maxScoreByParent[c.ParentID],
					})
				}
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

func ApplyModalityBoost(chunks []RankedChunk, intent string, boosts map[string]float64) []RankedChunk {
	out := slices.Clone(chunks)
	if len(boosts) == 0 || intent == "" {
		return out
	}
	for i := range out {
		key := intent + ":" + out[i].ChunkType
		if mult, ok := boosts[key]; ok && mult > 0 {
			out[i].Score *= mult
		}
	}
	slices.SortStableFunc(out, func(a, b RankedChunk) int {
		if a.Score > b.Score {
			return -1
		}
		if a.Score < b.Score {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

func ApplyRerankSafetyNet(reranked, preRerank []RankedChunk, keepPreTopN int) []RankedChunk {
	if keepPreTopN <= 0 || len(preRerank) == 0 {
		return slices.Clone(reranked)
	}
	out := slices.Clone(reranked)
	seen := make(map[string]struct{}, len(out))
	floorScore := 0.0
	for i, c := range out {
		seen[c.ID] = struct{}{}
		if i == 0 || c.Score < floorScore {
			floorScore = c.Score
		}
	}
	limit := min(keepPreTopN, len(preRerank))
	for i := 0; i < limit; i++ {
		cand := preRerank[i]
		if _, ok := seen[cand.ID]; ok {
			continue
		}
		cand.Score = floorScore
		seen[cand.ID] = struct{}{}
		out = append(out, cand)
	}
	return out
}
