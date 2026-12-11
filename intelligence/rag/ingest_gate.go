package rag

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type IngestStatus string

const (
	IngestGreen  IngestStatus = "GREEN"
	IngestYellow IngestStatus = "YELLOW"
	IngestRed    IngestStatus = "RED"
)

func (s IngestStatus) Valid() bool {
	return s == IngestGreen || s == IngestYellow || s == IngestRed
}

type IngestDryRunReport struct {
	Status            IngestStatus
	TotalChunks       int
	TinyChunks        int
	LowQualityChunks  int
	FloodCellsCleaned int
	MinRunes          int
	MaxRunes          int
	Coverage          float64
	Sanitize          SanitizeReport
	Warnings          []string
	BlockReasons      []string
	SampleChunks      []string
}

func IngestDryRun(doc Document) IngestDryRunReport {
	cleanBody, san := SanitizeIngestText(doc.Body)
	doc.Body = cleanBody
	if doc.Tenant == "" {
		doc.Tenant = "dry-run"
	}
	if len(doc.ACL) == 0 {
		doc.ACL = []string{"*"}
	}
	rep := IngestDryRunReport{
		Status:   IngestGreen,
		Sanitize: san,
	}
	if san.DefangedInjection || strings.Contains(doc.Body, "[REDACTED_DIRECTIVE]") {
		rep.Sanitize.DefangedInjection = true
		withoutRedacted := strings.TrimSpace(strings.ReplaceAll(doc.Body, "[REDACTED_DIRECTIVE]", ""))
		if utf8.RuneCountInString(withoutRedacted) < 40 {
			rep.BlockReasons = append(rep.BlockReasons, "prompt injection directive detected in document content")
		} else {
			rep.Warnings = append(rep.Warnings, "prompt injection directive was defanged during sanitization")
		}
	}
	if strings.TrimSpace(doc.Body) == "" {
		rep.Status = IngestRed
		rep.BlockReasons = append(rep.BlockReasons, "document body is empty after sanitization")
		return rep
	}

	ix := NewMemoryIndex(doc.Tenant, []Document{doc})
	rep.TotalChunks = len(ix.chunks)
	if rep.TotalChunks == 0 {
		rep.Status = IngestRed
		rep.BlockReasons = append(rep.BlockReasons, "zero indexable chunks produced")
		return rep
	}

	rawChunks := make([]string, 0, len(ix.chunks))
	allTable := true
	for i := range ix.chunks {
		c := &ix.chunks[i]
		if !c.table {
			allTable = false
		}
		rawChunks = append(rawChunks, c.text)
		em := embedText(c)
		n := utf8.RuneCountInString(em)
		if i == 0 || n < rep.MinRunes {
			rep.MinRunes = n
		}
		if n > rep.MaxRunes {
			rep.MaxRunes = n
		}
		if n < 35 {
			rep.TinyChunks++
		}
		if c.table && CleanTabularForEmbedding(c.text, 120, 6) != c.text {
			rep.FloodCellsCleaned++
		}
		if q := ScoreChunkQuality(c.text, 0.45); !q.Passed {
			rep.LowQualityChunks++
		}
		if len(rep.SampleChunks) < 5 {
			rep.SampleChunks = append(rep.SampleChunks, em)
		}
	}
	rep.Coverage, _ = CheckChunkCoverage(doc.Body, rawChunks)

	if rep.LowQualityChunks*2 > rep.TotalChunks {
		rep.BlockReasons = append(rep.BlockReasons, fmt.Sprintf("majority of chunks failed quality check (%d/%d)", rep.LowQualityChunks, rep.TotalChunks))
	}
	if len(rep.BlockReasons) > 0 {
		rep.Status = IngestRed
		return rep
	}

	if rep.LowQualityChunks > 0 {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("%d/%d chunks have low quality score", rep.LowQualityChunks, rep.TotalChunks))
	}
	if rep.TinyChunks*5 > rep.TotalChunks {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("%d/%d chunks are shorter than 35 runes", rep.TinyChunks, rep.TotalChunks))
	}
	if rep.FloodCellsCleaned > 0 {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("%d table chunks had flood cells stripped for embedding", rep.FloodCellsCleaned))
	}
	if allTable && rep.TotalChunks <= 25 && strings.TrimSpace(doc.Summary) == "" && rep.MaxRunes < 220 {
		rep.Warnings = append(rep.Warnings, "short table lacks Document.Summary contextual prefix")
	}
	if len(rep.Warnings) > 0 {
		rep.Status = IngestYellow
	}
	return rep
}
