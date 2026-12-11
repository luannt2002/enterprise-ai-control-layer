package rag

import (
	"strings"
	"testing"
)

func TestParseJSONHandlesOCRPagesAndStructuredObjects(t *testing.T) {
	ocr := `{"pages":[{"markdown":"# Page 1\nHello"},{"markdown":"## Page 2\nWorld"}]}`
	md, err := ParseJSON([]byte(ocr))
	if err != nil || !strings.Contains(md, "# Page 1") || !strings.Contains(md, "## Page 2") {
		t.Fatalf("unexpected OCR JSON markdown: %q err=%v", md, err)
	}

	nested := `{"policy":{"code":"POL-10","days":14},"tags":["hr","leave"]}`
	md2, err := ParseJSON([]byte(nested))
	if err != nil || !strings.Contains(md2, "- **policy.code:** POL-10") || !strings.Contains(md2, "- **tags[1]:** hr") {
		t.Fatalf("unexpected flattened JSON markdown:\n%s (err=%v)", md2, err)
	}

	if _, err := ParseJSON([]byte{0x7b, 0x00, 0x7d}); err == nil {
		t.Fatal("expected binary NUL-byte rejection")
	}
}
