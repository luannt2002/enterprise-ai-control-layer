package rag

import (
	"strings"
	"testing"
)

func TestAttachContextBufferAndEmbeddingText(t *testing.T) {
	blocks := []MultimodalBlock{
		{ID: "b1", Modality: ModalityText, RawContent: "Intro sentence. Below is the 2026 pricing chart."},
		{ID: "b2", Modality: ModalityChart, RawContent: "<img>", Narration: "Enterprise tier grows 18% YoY.", ContextPrefix: "Doc: Annual Report 2026"},
		{ID: "b3", Modality: ModalityText, RawContent: "All prices exclude VAT. Contact sales for volume."},
	}
	buffered := AttachContextBuffer(blocks, 1)
	emb := buffered[1].EmbeddingText()
	if !strings.Contains(emb, "Doc: Annual Report 2026") || !strings.Contains(emb, "2026 pricing chart.") || !strings.Contains(emb, "Enterprise tier grows 18% YoY.") || !strings.Contains(emb, "All prices exclude VAT.") {
		t.Fatalf("unexpected contextual embedding text:\n%s", emb)
	}
	if buffered[1].RawContent != "<img>" {
		t.Fatal("raw content must remain untouched for answer LLM")
	}
}
