package ingestion

import (
	"os"
	"path/filepath"
	"testing"
)

func FuzzParseStructuredFormatsNoPanic(f *testing.F) {
	f.Add(uint8(0), []byte("not-a-zip"))
	f.Add(uint8(1), []byte{0x50, 0x4b, 0x03, 0x04, 0x00})
	f.Add(uint8(2), []byte("corrupt-xlsx-bytes"))
	f.Add(uint8(3), []byte("%PDF-1.4\n%%EOF"))
	f.Add(uint8(3), []byte("plain text pretending to be pdf"))

	exts := []string{".docx", ".pptx", ".xlsx", ".pdf"}
	f.Fuzz(func(t *testing.T, kind uint8, raw []byte) {
		if len(raw) > 32768 {
			return
		}
		ext := exts[int(kind)%len(exts)]
		p := filepath.Join(t.TempDir(), "input"+ext)
		if err := os.WriteFile(p, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		switch ext {
		case ".docx":
			_, _ = ParseDOCXFile(p)
		case ".pptx":
			_, _ = ParsePPTXFile(p)
		case ".xlsx":
			_, _ = ParseXLSXFile(p, nil)
		case ".pdf":
			var r PdfToText
			_, _ = r.PDFText(p)
		}
	})
}
