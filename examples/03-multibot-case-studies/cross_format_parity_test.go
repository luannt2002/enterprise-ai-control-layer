package multibotcases_test

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/xuri/excelize/v2"
)

func buildParityXLSX(t *testing.T) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "Pricing")
	f.SetCellValue("Pricing", "A1", "Service")
	f.SetCellValue("Pricing", "B1", "PriceVND")
	f.SetCellValue("Pricing", "A2", "Facial Care\u200B")
	f.SetCellValue("Pricing", "B2", "899000")
	f.SetCellValue("Pricing", "A3", "Full Body")
	f.SetCellValue("Pricing", "B3", "11999000")
	if _, err := f.NewSheet("HiddenCost"); err == nil {
		f.SetCellValue("HiddenCost", "A1", "InternalCost")
		f.SetCellValue("HiddenCost", "B1", "111111")
		_ = f.SetSheetVisible("HiddenCost", false)
	}
	p := filepath.Join(t.TempDir(), "parity.xlsx")
	if err := f.SaveAs(p); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func buildParityDOCX(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	docXML := `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:pPr><w:pStyle w:val="Title"/></w:pPr><w:r><w:t>Service Catalog</w:t></w:r></w:p><w:tbl><w:tr><w:tc><w:p><w:r><w:t>Service</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>PriceVND</w:t></w:r></w:p></w:tc></w:tr><w:tr><w:tc><w:p><w:r><w:t>Facial Care` + "\u200B" + `</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>899000</w:t></w:r></w:p></w:tc></w:tr><w:tr><w:tc><w:p><w:r><w:t>Full Body</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>11999000</w:t></w:r></w:p></w:tc></w:tr></w:tbl></w:body></w:document>`
	w, _ := zw.Create("word/document.xml")
	_, _ = w.Write([]byte(docXML))
	ftr, _ := zw.Create("word/footer1.xml")
	_, _ = ftr.Write([]byte(`<w:ftr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:p><w:r><w:t>5</w:t></w:r></w:p></w:ftr>`))
	_ = zw.Close()
	return buf.Bytes()
}

func buildParityPPTX(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	sld := `<p:sld xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><p:cSld><p:spTree><p:graphicFrame><a:graphic><a:graphicData><a:tbl><a:tr><a:tc><a:txBody><a:p><a:r><a:t>Service</a:t></a:r></a:p></a:txBody></a:tc><a:tc><a:txBody><a:p><a:r><a:t>PriceVND</a:t></a:r></a:p></a:txBody></a:tc></a:tr><a:tr><a:tc><a:txBody><a:p><a:r><a:t>Facial Care</a:t></a:r></a:p></a:txBody></a:tc><a:tc><a:txBody><a:p><a:r><a:t>899000</a:t></a:r></a:p></a:txBody></a:tc></a:tr><a:tr><a:tc><a:txBody><a:p><a:r><a:t>Full Body</a:t></a:r></a:p></a:txBody></a:tc><a:tc><a:txBody><a:p><a:r><a:t>11999000</a:t></a:r></a:p></a:txBody></a:tc></a:tr></a:tbl></a:graphicData></a:graphic></p:graphicFrame></p:spTree></p:cSld></p:sld>`
	w, _ := zw.Create("ppt/slides/slide1.xml")
	_, _ = w.Write([]byte(sld))
	_ = zw.Close()
	return buf.Bytes()
}

func TestCrossFormatParityAcrossAllTenDocumentTypes(t *testing.T) {
	pdfRaw := strings.Join([]string{
		"CONFIDENTIAL WATERMARK\nFacial Care costs 899000 VND.\nPage 1 of 3",
		"CONFIDENTIAL WATERMARK\nFull Body package costs 11999000 VND.\nPage 2 of 3",
		"CONFIDENTIAL WATERMARK\nStandard warranty applies to all packages.\nPage 3 of 3",
	}, "\f")

	formats := []struct {
		filename string
		data     []byte
	}{
		{"catalog.csv", []byte("\ufeffService;PriceVND;\nFacial Care\u200B;899000;\n;;\nFull Body;11999000;\n")},
		{"catalog.tsv", []byte("Service\tPriceVND\nFacial Care\t899000\nFull Body\t11999000\n")},
		{"catalog.xlsx", buildParityXLSX(t)},
		{"catalog.docx", buildParityDOCX(t)},
		{"catalog.pptx", buildParityPPTX(t)},
		{"catalog.pdf", []byte("%PDF-1.4")},
		{"catalog.json", []byte("\ufeff" + `[{"Service":"Facial Care","PriceVND":899000},{"Service":"Full Body","PriceVND":11999000}]`)},
		{"catalog.jsonl", []byte("{\"Service\":\"Facial Care\",\"PriceVND\":899000}\n{\"Service\":\"Full Body\",\"PriceVND\":11999000}\n")},
		{"catalog.html", []byte("<html><body><nav>Menu</nav><table><tr><th>Service</th><th>PriceVND</th></tr><tr><td>Facial Care</td><td>899000</td></tr><tr><td>Full Body</td><td>11999000</td></tr></table><footer>Footer</footer></body></html>")},
		{"catalog.md", []byte("\ufeff# Service Catalog\r\n________________\r\n| Service | PriceVND |\r\n|---|---|\r\n| Facial Care\u200B | 899000 |\r\n| Full Body | 11999000 |\r\n")},
	}

	parser := &rag.TieredParser{
		LocalPDF: func(string) (string, error) { return pdfRaw, nil },
	}
	ctxer := &rag.AutoContextualizer{}
	pr := contracts.Principal{ID: "u1", TenantID: "t1", Kind: contracts.PrincipalUser, Roles: []string{"user"}}

	for _, tc := range formats {
		t.Run(tc.filename, func(t *testing.T) {
			md, rep, err := parser.Parse(context.Background(), tc.filename, tc.data)
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}
			if rep.Status == rag.IngestRed || rep.TotalChunks == 0 || rep.LowQualityChunks > 0 {
				t.Fatalf("degraded dry-run for %s: %+v", tc.filename, rep)
			}
			if strings.Contains(md, "\u200B") || strings.Contains(md, "\ufeff") || strings.Contains(md, "InternalCost") || strings.Contains(md, "CONFIDENTIAL WATERMARK") {
				t.Fatalf("dirty artifact leaked into markdown for %s:\n%s", tc.filename, md)
			}
			doc := ctxer.Enrich(context.Background(), rag.Document{
				ID: tc.filename, Tenant: "t1", Title: tc.filename, ACL: []string{"user"}, Status: rag.StatusApproved, Body: md,
			})
			ix := rag.NewMemoryIndex("t1", []rag.Document{doc})
			ix.MinScore = 0.1
			ev, err := ix.Retrieve(context.Background(), pr, "Facial Care", 3)
			if err != nil || len(ev) == 0 || !strings.Contains(ev[0].Text, "899000") {
				t.Fatalf("%s: expected exact retrieval of 899000 for Facial Care, got ev=%v err=%v", tc.filename, ev, err)
			}
			t.Logf("[%s] PASS status=%s chunks=%d cov=%.2f top=%q", tc.filename, rep.Status, rep.TotalChunks, rep.Coverage, ev[0].ID)
		})
	}
}
