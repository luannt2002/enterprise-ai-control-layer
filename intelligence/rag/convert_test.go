package rag

import (
	"strings"
	"testing"
)

func TestConvertBytesToMarkdownSupportsAllFormatsAndRejectsBadInput(t *testing.T) {
	md, err := ConvertBytesToMarkdown("guide.md", []byte("# Guide\nBody text"))
	if err != nil || !strings.Contains(md, "# Guide") {
		t.Fatalf("md conversion failed: %q err=%v", md, err)
	}
	csvMD, err := ConvertBytesToMarkdown("prices.csv", []byte("Item,Price\nPro,100\n"))
	if err != nil || !strings.Contains(csvMD, "| Item | Price |") || !strings.Contains(csvMD, "| Pro | 100 |") {
		t.Fatalf("csv conversion failed: %q err=%v", csvMD, err)
	}
	jsonMD, err := ConvertBytesToMarkdown("ocr.json", []byte(`{"markdown":"# OCR Title\nExtracted"}`))
	if err != nil || !strings.Contains(jsonMD, "# OCR Title") {
		t.Fatalf("json conversion failed: %q err=%v", jsonMD, err)
	}
	if _, err := ConvertBytesToMarkdown("bad.md", []byte{0x41, 0x00, 0x42}); err == nil {
		t.Fatal("expected binary NUL rejection")
	}
	if _, err := ConvertBytesToMarkdown("evil.exe", []byte("MZ")); err == nil {
		t.Fatal("expected unsupported extension error")
	}
	pdfMD, err := ConvertBytesToMarkdownWithPDF("doc.pdf", []byte("%PDF-1.4"), func(string) (string, error) {
		return "Header\nLine 1\fHeader\nLine 2", nil
	})
	if err != nil || !strings.Contains(pdfMD, "Line 1") || !strings.Contains(pdfMD, "Line 2") {
		t.Fatalf("pdf conversion failed: %q err=%v", pdfMD, err)
	}
}
