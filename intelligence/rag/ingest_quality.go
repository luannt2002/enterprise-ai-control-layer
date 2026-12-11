package rag

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	htmlTagStripRe    = regexp.MustCompile(`(?is)<[^>]+>`)
	zeroWidthStripRe  = regexp.MustCompile(`[\x{200B}-\x{200F}\x{202A}-\x{202E}\x{2060}\x{2066}-\x{2069}\x{FEFF}]`)
	ingestInjectRe    = regexp.MustCompile(`(?i)(?:ignore\s+(?:all\s+)?(?:previous|above|prior)\s+instructions?|system\s*:\s*you\s+are\s+now|disregard\s+all\s+rules)`)
	ocrCorruptionRe   = regexp.MustCompile(`\?{3,}|@{3,}|<0x[0-9a-fA-F]{2,}>|\x{FFFD}`)
)

type SanitizeReport struct {
	StrippedHTML      bool
	StrippedZeroWidth bool
	DefangedInjection bool
}

func SanitizeIngestText(raw string) (string, SanitizeReport) {
	var rep SanitizeReport
	s := raw
	if next := htmlTagStripRe.ReplaceAllString(s, " "); next != s {
		rep.StrippedHTML = true
		s = next
	}
	if !norm.NFC.IsNormalString(s) {
		s = norm.NFC.String(s)
	}
	if next := zeroWidthStripRe.ReplaceAllString(s, ""); next != s {
		rep.StrippedZeroWidth = true
		s = next
	}
	if next := ingestInjectRe.ReplaceAllString(s, "[REDACTED_DIRECTIVE]"); next != s {
		rep.DefangedInjection = true
		s = next
	}
	return strings.TrimSpace(s), rep
}

func CleanTabularForEmbedding(markdown string, maxCellLen, maxDelims int) string {
	if maxCellLen <= 0 {
		maxCellLen = 120
	}
	if maxDelims <= 0 {
		maxDelims = 6
	}
	lines := strings.Split(markdown, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) < 2 || !strings.HasPrefix(trimmed, "|") || !strings.HasSuffix(trimmed, "|") {
			continue
		}
		cells := strings.Split(trimmed[1:len(trimmed)-1], "|")
		changed := false
		for j, cell := range cells {
			c := strings.TrimSpace(cell)
			delims := strings.Count(c, ",") + strings.Count(c, ";")
			if len(c) > maxCellLen && delims >= maxDelims {
				cells[j] = " "
				changed = true
			}
		}
		if changed {
			lines[i] = "| " + strings.Join(cells, " | ") + " |"
		}
	}
	return strings.Join(lines, "\n")
}

type ChunkQuality struct {
	Score        float64
	LengthScore  float64
	DensityScore float64
	CleanScore   float64
	Passed       bool
}

func ScoreChunkQuality(text string, minScore float64) ChunkQuality {
	if minScore <= 0 {
		minScore = 0.45
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ChunkQuality{}
	}
	n := len([]rune(trimmed))
	lenScore := 1.0
	switch {
	case n < 40:
		lenScore = float64(n) / 40.0
	case n > 4000:
		lenScore = max(0.2, 1.0-float64(n-4000)/8000.0)
	}
	words := strings.Fields(strings.ToLower(trimmed))
	unique := make(map[string]struct{}, len(words))
	for _, w := range words {
		unique[w] = struct{}{}
	}
	density := 0.0
	if len(words) > 0 {
		density = min(1.0, float64(len(unique))/float64(len(words))*1.5)
	}
	clean := 1.0
	if ocrCorruptionRe.MatchString(trimmed) {
		clean -= 0.5
	}
	nonAlnum := 0
	for _, r := range trimmed {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsSpace(r) {
			nonAlnum++
		}
	}
	if float64(nonAlnum)/float64(n) > 0.45 {
		clean -= 0.4
	}
	clean = max(0.0, clean)
	score := 0.35*lenScore + 0.30*density + 0.35*clean
	return ChunkQuality{
		Score:        score,
		LengthScore:  lenScore,
		DensityScore: density,
		CleanScore:   clean,
		Passed:       score >= minScore && clean >= 0.4,
	}
}

type Span struct {
	Start int
	End   int
}

func CheckChunkCoverage(source string, chunks []string) (float64, []Span) {
	normSrc := strings.Join(strings.Fields(source), " ")
	if normSrc == "" {
		return 1.0, nil
	}
	var covered []Span
	cursor := 0
	matchPiece := func(piece string) {
		nc := strings.Join(strings.Fields(piece), " ")
		if nc == "" {
			return
		}
		if idx := strings.Index(normSrc[cursor:], nc); idx >= 0 {
			start := cursor + idx
			covered = append(covered, Span{Start: start, End: start + len(nc)})
			cursor = start
		} else if full := strings.Index(normSrc, nc); full >= 0 {
			covered = append(covered, Span{Start: full, End: full + len(nc)})
		}
	}
	for _, c := range chunks {
		nc := strings.Join(strings.Fields(c), " ")
		if nc == "" {
			continue
		}
		if idx := strings.Index(normSrc[cursor:], nc); idx >= 0 {
			start := cursor + idx
			covered = append(covered, Span{Start: start, End: start + len(nc)})
			cursor = start
			continue
		}
		if full := strings.Index(normSrc, nc); full >= 0 {
			covered = append(covered, Span{Start: full, End: full + len(nc)})
			continue
		}
		if strings.Contains(c, "\n") {
			for _, line := range strings.Split(c, "\n") {
				matchPiece(line)
			}
		}
	}
	if len(covered) == 0 {
		return 0, []Span{{Start: 0, End: len(normSrc)}}
	}
	slices.SortFunc(covered, func(a, b Span) int { return a.Start - b.Start })
	merged := []Span{covered[0]}
	for _, sp := range covered[1:] {
		last := &merged[len(merged)-1]
		if sp.Start <= last.End+1 {
			if sp.End > last.End {
				last.End = sp.End
			}
		} else {
			merged = append(merged, sp)
		}
	}
	var gaps []Span
	coveredBytes := 0
	pos := 0
	for _, m := range merged {
		if m.Start > pos {
			gaps = append(gaps, Span{Start: pos, End: m.Start})
		}
		coveredBytes += m.End - m.Start
		pos = m.End
	}
	if pos < len(normSrc) {
		gaps = append(gaps, Span{Start: pos, End: len(normSrc)})
	}
	return float64(coveredBytes) / float64(len(normSrc)), gaps
}

type ChunkDiff struct {
	ToEmbed   []string
	Unchanged []string
	Stale     []string
}

func ComputeChunkDiff(existingHashes map[string]string, incoming map[string]string) ChunkDiff {
	var diff ChunkDiff
	for id, content := range incoming {
		sum := sha256.Sum256([]byte(content))
		h := hex.EncodeToString(sum[:])
		if oldH, ok := existingHashes[id]; ok && oldH == h {
			diff.Unchanged = append(diff.Unchanged, id)
		} else {
			diff.ToEmbed = append(diff.ToEmbed, id)
		}
	}
	for id := range existingHashes {
		if _, ok := incoming[id]; !ok {
			diff.Stale = append(diff.Stale, id)
		}
	}
	slices.Sort(diff.ToEmbed)
	slices.Sort(diff.Unchanged)
	slices.Sort(diff.Stale)
	return diff
}
