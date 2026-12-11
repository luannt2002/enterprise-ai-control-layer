package rag

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultContextSampleRunes = 2500
	defaultContextTimeout     = 10 * time.Second
	maxSummaryRunes           = 160
	maxFallbackSummaryRunes   = 100
)

type TextSummarizer interface {
	Summarize(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}

type AutoContextualizer struct {
	Model          TextSummarizer
	MaxSampleRunes int
	Timeout        time.Duration
}

const contextualizerSystemPrompt = "Write one concise factual sentence summarizing what this document or table covers (domain, subject, key columns). Do not invent numbers, prices, or facts not present in the sample. Plain text only."

func (c *AutoContextualizer) Enrich(ctx context.Context, doc Document) Document {
	if strings.TrimSpace(doc.Summary) != "" || strings.TrimSpace(doc.Body) == "" {
		return doc
	}
	if c != nil && c.Model != nil {
		timeout := c.Timeout
		if timeout <= 0 {
			timeout = defaultContextTimeout
		}
		sampleLimit := c.MaxSampleRunes
		if sampleLimit <= 0 {
			sampleLimit = defaultContextSampleRunes
		}
		sample := truncateRunes(doc.Body, sampleLimit)
		userPrompt := "Title: " + strings.TrimSpace(doc.Title) + "\n\nSample:\n" + sample
		cctx, cancel := context.WithTimeout(ctx, timeout)
		raw, err := c.Model.Summarize(cctx, contextualizerSystemPrompt, userPrompt)
		cancel()
		if err == nil {
			cleaned, _ := SanitizeIngestText(raw)
			cleaned = strings.Join(strings.Fields(cleaned), " ")
			if cleaned != "" {
				doc.Summary = truncateRunes(cleaned, maxSummaryRunes)
				return doc
			}
		}
	}
	doc.Summary = structuralFallbackSummary(doc)
	return doc
}

func structuralFallbackSummary(doc Document) string {
	lines := strings.Split(doc.Body, "\n")
	var headings []string
	var cols []string
	for _, raw := range lines {
		l := strings.TrimSpace(raw)
		if l == "" {
			continue
		}
		if m := headingRe.FindStringSubmatch(l); m != nil && len(headings) < 3 {
			h := strings.TrimSpace(m[2])
			if h != "" && !strings.EqualFold(h, strings.TrimSpace(doc.Title)) && !syntheticPartitionHeadingRe.MatchString(h) {
				headings = append(headings, h)
			}
			continue
		}
		if len(cols) == 0 && strings.HasPrefix(l, "|") && !isTableSeparator(l) {
			rowCells := cells(l)
			if len(rowCells) >= 2 {
				for _, cell := range rowCells {
					if cell != "" && utf8.RuneCountInString(cell) <= 40 && len(cols) < 6 {
						cols = append(cols, cell)
					}
				}
			}
		}
	}
	var parts []string
	if len(headings) > 0 {
		parts = append(parts, "Sections: "+strings.Join(headings, ", "))
	}
	if len(cols) > 0 {
		parts = append(parts, "Columns: "+strings.Join(cols, ", "))
	}
	return truncateRunes(strings.Join(parts, " | "), maxFallbackSummaryRunes)
}

func truncateRunes(s string, maxLen int) string {
	if maxLen <= 0 || utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	var b strings.Builder
	count := 0
	for _, r := range s {
		if count >= maxLen {
			break
		}
		b.WriteRune(r)
		count++
	}
	return strings.TrimSpace(b.String())
}
