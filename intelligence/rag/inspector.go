package rag

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

type ChunkDetail struct {
	Index          int     `json:"index"`
	ID             string  `json:"id"`
	Section        string  `json:"section"`
	IsTable        bool    `json:"is_table"`
	CanonicalText  string  `json:"canonical_text"`
	EmbedText      string  `json:"embed_text"`
	CanonicalRunes int     `json:"canonical_runes"`
	EmbedRunes     int     `json:"embed_runes"`
	QualityScore   float64 `json:"quality_score"`
	QualityPassed  bool    `json:"quality_passed"`
	FloodCleaned   bool    `json:"flood_cleaned"`
	Tiny           bool    `json:"tiny"`
}

type HistogramBucket struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

type StageScorecard struct {
	ParseStatus       IngestStatus      `json:"parse_status"`
	ChunkStatus       IngestStatus      `json:"chunk_status"`
	Coverage          float64           `json:"coverage"`
	TotalChunks       int               `json:"total_chunks"`
	TableChunks       int               `json:"table_chunks"`
	TinyChunks        int               `json:"tiny_chunks"`
	LowQualityChunks  int               `json:"low_quality_chunks"`
	FloodCellsCleaned int               `json:"flood_cells_cleaned"`
	MinRunes          int               `json:"min_runes"`
	P50Runes          int               `json:"p50_runes"`
	MaxRunes          int               `json:"max_runes"`
	LengthHistogram   []HistogramBucket `json:"length_histogram"`
}

type IngestInspectReport struct {
	DocumentID   string                `json:"document_id"`
	Title        string                `json:"title"`
	Summary      string                `json:"summary"`
	DryRun       IngestDryRunReport    `json:"dry_run"`
	Scorecard    StageScorecard        `json:"scorecard"`
	Audit        ChunkAuditCertificate `json:"audit"`
	Chunks       []ChunkDetail         `json:"chunks"`
	ChunksCapped bool                  `json:"chunks_capped"`
}

func InspectDocument(doc Document, maxChunks int) IngestInspectReport {
	if maxChunks <= 0 {
		maxChunks = 200
	}
	dry := IngestDryRun(doc)
	cleanBody, _ := SanitizeIngestText(doc.Body)
	doc.Body = cleanBody
	if doc.Tenant == "" {
		doc.Tenant = "inspect"
	}
	if len(doc.ACL) == 0 {
		doc.ACL = []string{"*"}
	}

	out := IngestInspectReport{
		DocumentID: doc.ID,
		Title:      doc.Title,
		Summary:    doc.Summary,
		DryRun:     dry,
		Scorecard: StageScorecard{
			ParseStatus:       parseStageStatus(dry),
			ChunkStatus:       chunkStageStatus(dry),
			Coverage:          dry.Coverage,
			TotalChunks:       dry.TotalChunks,
			TinyChunks:        dry.TinyChunks,
			LowQualityChunks:  dry.LowQualityChunks,
			FloodCellsCleaned: dry.FloodCellsCleaned,
			MinRunes:          dry.MinRunes,
			MaxRunes:          dry.MaxRunes,
			LengthHistogram:   emptyLengthHistogram(),
		},
		Chunks: []ChunkDetail{},
	}
	if strings.TrimSpace(doc.Body) == "" {
		out.Audit = AuditDocumentChunks(doc, nil, dry)
		return out
	}

	ix := NewMemoryIndex(doc.Tenant, []Document{doc})
	out.Audit = AuditDocumentChunks(doc, ix, dry)
	lengths := make([]int, 0, len(ix.chunks))
	for i := range ix.chunks {
		c := &ix.chunks[i]
		em := embedText(c)
		cRunes := utf8.RuneCountInString(c.text)
		eRunes := utf8.RuneCountInString(em)
		lengths = append(lengths, eRunes)
		incrementHistogram(out.Scorecard.LengthHistogram, eRunes)
		if c.table {
			out.Scorecard.TableChunks++
		}
		if len(out.Chunks) >= maxChunks {
			out.ChunksCapped = true
			continue
		}
		q := ScoreChunkQuality(c.text, 0.45)
		flood := c.table && CleanTabularForEmbedding(c.text, 120, 6) != c.text
		out.Chunks = append(out.Chunks, ChunkDetail{
			Index:          i,
			ID:             fmt.Sprintf("%s#%d", c.doc.ID, c.seq),
			Section:        c.path,
			IsTable:        c.table,
			CanonicalText:  c.text,
			EmbedText:      em,
			CanonicalRunes: cRunes,
			EmbedRunes:     eRunes,
			QualityScore:   q.Score,
			QualityPassed:  q.Passed,
			FloodCleaned:   flood,
			Tiny:           eRunes < 35,
		})
	}
	out.Scorecard.P50Runes = percentileInt(lengths, 50)
	return out
}

func parseStageStatus(rep IngestDryRunReport) IngestStatus {
	if rep.Status == IngestRed && (rep.TotalChunks == 0 || rep.Sanitize.DefangedInjection) {
		return IngestRed
	}
	if rep.Coverage > 0 && rep.Coverage < 0.60 {
		return IngestRed
	}
	if rep.Sanitize.DefangedInjection || (rep.Coverage > 0 && rep.Coverage < 0.85) {
		return IngestYellow
	}
	return IngestGreen
}

func chunkStageStatus(rep IngestDryRunReport) IngestStatus {
	if rep.TotalChunks == 0 {
		return IngestRed
	}
	if rep.LowQualityChunks*5 > rep.TotalChunks {
		return IngestRed
	}
	if rep.TinyChunks > 0 || rep.LowQualityChunks > 0 || rep.MaxRunes > 1200 {
		return IngestYellow
	}
	return IngestGreen
}

func emptyLengthHistogram() []HistogramBucket {
	return []HistogramBucket{
		{Label: "<35"},
		{Label: "35-150"},
		{Label: "150-400"},
		{Label: "400-800"},
		{Label: "800-1200"},
		{Label: ">1200"},
	}
}

func incrementHistogram(buckets []HistogramBucket, runes int) {
	switch {
	case runes < 35:
		buckets[0].Count++
	case runes < 150:
		buckets[1].Count++
	case runes < 400:
		buckets[2].Count++
	case runes < 800:
		buckets[3].Count++
	case runes <= 1200:
		buckets[4].Count++
	default:
		buckets[5].Count++
	}
}

func percentileInt(values []int, p int) int {
	if len(values) == 0 {
		return 0
	}
	cp := make([]int, len(values))
	copy(cp, values)
	sort.Ints(cp)
	idx := (len(cp) - 1) * p / 100
	return cp[idx]
}
