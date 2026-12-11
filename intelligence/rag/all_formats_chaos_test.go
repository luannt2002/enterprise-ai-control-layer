package rag

import (
	"fmt"
	"strings"
	"testing"
)

func TestAllFormatsNonHappyCaseHardening(t *testing.T) {
	t.Run("JSON_BOM_UniformArrayTable_NullSkip_And_DepthDoSGuard", func(t *testing.T) {
		bomTable := "\ufeff" + `[{"sku":"A1","price":500000,"note":null},{"sku":"A2","price":750000,"note":"VIP"}]`
		md, err := ConvertBytesToMarkdown("catalog.json", []byte(bomTable))
		if err != nil {
			t.Fatalf("BOM JSON table failed: %v", err)
		}
		if !strings.Contains(md, "| note | price | sku |") || !strings.Contains(md, "| VIP | 750000 | A2 |") {
			t.Fatalf("expected uniform JSON array rendered as Markdown table:\n%s", md)
		}

		withNull := `{"service":"Check","empty":"","missing":null}`
		flat, err := ParseJSON([]byte(withNull))
		if err != nil || strings.Contains(flat, "<nil>") || strings.Contains(flat, "empty") {
			t.Fatalf("null and empty JSON fields must be skipped: %q err=%v", flat, err)
		}

		deep := strings.Repeat(`{"a":`, 70) + `1` + strings.Repeat(`}`, 70)
		if _, err := ParseJSON([]byte(deep)); err == nil {
			t.Fatalf("expected depth limit error for 70-level nested JSON")
		}
	})

	t.Run("PDF_EnglishPageNumbers_WatermarkStrip_And_EmptyScanFailClosed", func(t *testing.T) {
		var pages []string
		for i := 1; i <= 5; i++ {
			pages = append(pages, fmt.Sprintf("INTERNAL WATERMARK\nPolicy section %d stipulates 15 days notice.\nPage %d of 5", i, i))
		}
		raw := strings.Join(pages, "\f")
		md, err := ConvertBytesToMarkdownWithPDF("policy.pdf", []byte("%PDF-1.4"), func(string) (string, error) {
			return raw, nil
		})
		if err != nil {
			t.Fatalf("PDF convert failed: %v", err)
		}
		if strings.Contains(md, "INTERNAL WATERMARK") || strings.Contains(md, "Page 1 of 5") {
			t.Fatalf("PDF repeating watermark/page numbers must be stripped:\n%s", md)
		}
		if !strings.Contains(md, "Policy section 3 stipulates 15 days notice.") {
			t.Fatalf("PDF body content must survive:\n%s", md)
		}

		if _, err := ConvertBytesToMarkdownWithPDF("scan.pdf", []byte("%PDF-1.4"), func(string) (string, error) {
			return "   \f\n  \f", nil
		}); err == nil {
			t.Fatalf("blank scanned PDF must fail-closed")
		}

		called := false
		if _, err := ConvertBytesToMarkdownWithPDF("fake.pdf", []byte("not-a-real-pdf"), func(string) (string, error) {
			called = true
			return "should not run", nil
		}); err == nil || called {
			t.Fatalf("fake .pdf without %%PDF- magic bytes must be rejected before spawning extractor (called=%v err=%v)", called, err)
		}
	})

	t.Run("HTML_StripsScriptStyleAndPreservesBody", func(t *testing.T) {
		html := "\ufeff<html><head><style>body{color:red}</style><script>alert('xss')</script></head><body><h1>Pricing</h1><p>Standard plan is 490000 VND.</p></body></html>"
		md, err := ConvertBytesToMarkdown("page.html", []byte(html))
		if err != nil {
			t.Fatalf("HTML convert failed: %v", err)
		}
		if strings.Contains(md, "alert") || strings.Contains(md, "color:red") {
			t.Fatalf("script and style blocks must be stripped:\n%s", md)
		}
		if !strings.Contains(md, "490000 VND") {
			t.Fatalf("HTML body text must be preserved:\n%s", md)
		}
	})

	t.Run("MarkdownAndTXT_BOM_CRLF_And_BinaryReject", func(t *testing.T) {
		md, err := ConvertBytesToMarkdown("guide.md", []byte("\ufeff# Guide\r\nLine 1\r\nLine 2"))
		if err != nil || strings.Contains(md, "\ufeff") || strings.Contains(md, "\r") {
			t.Fatalf("BOM and CRLF must be normalized: %q err=%v", md, err)
		}
		if _, err := ConvertBytesToMarkdown("bad.txt", []byte("abc\x00def")); err == nil {
			t.Fatalf("binary NUL bytes in .txt must be rejected")
		}
	})

	t.Run("CSV_Semicolon_TSV_And_RaggedLazyQuotes", func(t *testing.T) {
		semi := "SKU;Product;Price\nSP01;Serum \"Gold\";450000\nSP02;Cream\n"
		mdSemi, err := ConvertBytesToMarkdown("eu_export.csv", []byte(semi))
		if err != nil || !strings.Contains(mdSemi, "| SKU | Product | Price |") || !strings.Contains(mdSemi, "| SP01 | Serum \"Gold\" | 450000 |") {
			t.Fatalf("semicolon CSV with lazy quotes failed:\n%s (err=%v)", mdSemi, err)
		}

		tsv := "Code\tName\tCost\nT1\tTire 15\t1200000\nT2\tTire 16\t1400000\n"
		mdTSV, err := ConvertBytesToMarkdown("erp.tsv", []byte(tsv))
		if err != nil || !strings.Contains(mdTSV, "| Code | Name | Cost |") || !strings.Contains(mdTSV, "| T2 | Tire 16 | 1400000 |") {
			t.Fatalf("TSV auto-detection failed:\n%s (err=%v)", mdTSV, err)
		}
	})

	t.Run("JSONL_And_Base64BlobStripping", func(t *testing.T) {
		jsonl := "{\"id\":\"1\",\"item\":\"Mask\",\"price\":120000}\n{\"id\":\"2\",\"item\":\"Toner\",\"price\":250000}\n"
		md, err := ConvertBytesToMarkdown("stream.jsonl", []byte(jsonl))
		if err != nil || !strings.Contains(md, "| id | item | price |") || !strings.Contains(md, "| 2 | Toner | 250000 |") {
			t.Fatalf("JSONL stream must render as table:\n%s (err=%v)", md, err)
		}

		blob := `{"name":"Invoice","img":"data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJ","raw":"` + strings.Repeat("AbCdEf0123456789", 20) + `"}`
		flat, err := ParseJSON([]byte(blob))
		if err != nil || strings.Contains(flat, "iVBOR") || strings.Contains(flat, "AbCdEf") || !strings.Contains(flat, "Invoice") {
			t.Fatalf("base64 blobs must be stripped while keeping text: %q err=%v", flat, err)
		}
	})

	t.Run("HTML_TableConversion_And_NavFooterStrip", func(t *testing.T) {
		page := `<html><body><nav>Home | Login | Cart</nav><h2>Price Table</h2><table><tr><th>Plan</th><th>Fee</th></tr><tr><td>Pro</td><td>990000</td></tr></table><footer>Copyright 2026</footer></body></html>`
		md, err := ConvertBytesToMarkdown("wiki.htm", []byte(page))
		if err != nil {
			t.Fatalf("HTML table convert failed: %v", err)
		}
		if strings.Contains(md, "Login") || strings.Contains(md, "Copyright") {
			t.Fatalf("nav and footer boilerplate must be stripped:\n%s", md)
		}
		if !strings.Contains(md, "## Price Table") || !strings.Contains(md, "| Plan | Fee |") || !strings.Contains(md, "| Pro | 990000 |") {
			t.Fatalf("HTML headings and table structure must convert to Markdown:\n%s", md)
		}
	})

	t.Run("YAML_And_XML_Support", func(t *testing.T) {
		yml, err := ConvertBytesToMarkdown("pricing.yaml", []byte("\ufeffplan: Pro\r\nprice: 990000"))
		if err != nil || !strings.Contains(yml, "price: 990000") || strings.Contains(yml, "\ufeff") {
			t.Fatalf("YAML convert failed: %q err=%v", yml, err)
		}
		xmlOut, err := ConvertBytesToMarkdown("feed.xml", []byte("<catalog><item>Package A 500000</item></catalog>"))
		if err != nil || !strings.Contains(xmlOut, "Package A 500000") {
			t.Fatalf("XML convert failed: %q err=%v", xmlOut, err)
		}
	})
}
