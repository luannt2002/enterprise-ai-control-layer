package rag

import (
	"slices"
	"strings"
)

type ModalityKind string

const (
	ModalityText    ModalityKind = "text"
	ModalityTable   ModalityKind = "table"
	ModalityFormula ModalityKind = "formula"
	ModalityImage   ModalityKind = "image"
	ModalityChart   ModalityKind = "chart"
	ModalityCode    ModalityKind = "code"
)

type MultimodalBlock struct {
	ID            string
	Modality      ModalityKind
	RawContent    string
	Narration     string
	ContextPrefix string
	ContextBefore string
	ContextAfter  string
}

func (b MultimodalBlock) EmbeddingText() string {
	var parts []string
	if s := strings.TrimSpace(b.ContextPrefix); s != "" {
		parts = append(parts, s)
	}
	if s := strings.TrimSpace(b.ContextBefore); s != "" {
		parts = append(parts, s)
	}
	if s := strings.TrimSpace(b.Narration); s != "" {
		parts = append(parts, s)
	} else if s := strings.TrimSpace(b.RawContent); s != "" {
		parts = append(parts, s)
	}
	if s := strings.TrimSpace(b.ContextAfter); s != "" {
		parts = append(parts, s)
	}
	return strings.Join(parts, "\n")
}

func AttachContextBuffer(blocks []MultimodalBlock, sentenceRadius int) []MultimodalBlock {
	if sentenceRadius <= 0 {
		sentenceRadius = 2
	}
	out := slices.Clone(blocks)
	for i := range out {
		if out[i].Modality == ModalityText {
			continue
		}
		if i > 0 && out[i-1].Modality == ModalityText {
			out[i].ContextBefore = tailSentences(out[i-1].RawContent, sentenceRadius)
		}
		if i+1 < len(out) && out[i+1].Modality == ModalityText {
			out[i].ContextAfter = headSentences(out[i+1].RawContent, sentenceRadius)
		}
	}
	return out
}

func splitSentences(s string) []string {
	var out []string
	var cur strings.Builder
	for _, r := range strings.TrimSpace(s) {
		cur.WriteRune(r)
		if r == '.' || r == '!' || r == '?' || r == '\n' {
			if seg := strings.TrimSpace(cur.String()); seg != "" {
				out = append(out, seg)
			}
			cur.Reset()
		}
	}
	if seg := strings.TrimSpace(cur.String()); seg != "" {
		out = append(out, seg)
	}
	return out
}

func headSentences(s string, n int) string {
	ss := splitSentences(s)
	if len(ss) <= n {
		return strings.Join(ss, " ")
	}
	return strings.Join(ss[:n], " ")
}

func tailSentences(s string, n int) string {
	ss := splitSentences(s)
	if len(ss) <= n {
		return strings.Join(ss, " ")
	}
	return strings.Join(ss[len(ss)-n:], " ")
}
