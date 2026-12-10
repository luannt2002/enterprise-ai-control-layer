package rag

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func buildTestWorkbook(t *testing.T, path string) {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()

	f.SetSheetName("Sheet1", "Pricing")
	rows := [][]any{
		{"Category", "Item", "Price"},
		{"Cloud", "Tier A", "1200000"},
		{"", "Tier B", "2500000"},
		{"", "Tier C", "300000"},
	}
	for r, row := range rows {
		for c, val := range row {
			cell, err := excelize.CoordinatesToCellName(c+1, r+1)
			if err != nil {
				t.Fatalf("CoordinatesToCellName: %v", err)
			}
			if err := f.SetCellValue("Pricing", cell, val); err != nil {
				t.Fatalf("SetCellValue: %v", err)
			}
		}
	}
	if err := f.MergeCell("Pricing", "A2", "A4"); err != nil {
		t.Fatalf("MergeCell: %v", err)
	}

	if _, err := f.NewSheet("ScratchPad"); err != nil {
		t.Fatalf("NewSheet: %v", err)
	}
	_ = f.SetCellValue("ScratchPad", "A1", "Internal")
	_ = f.SetCellValue("ScratchPad", "A2", "Noise")

	if err := f.SaveAs(path); err != nil {
		t.Fatalf("SaveAs: %v", err)
	}
}

func buildTestDOCXFile(t *testing.T, path string) {
	t.Helper()
	xmlDoc := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>SOP-001 Escalation</w:t></w:r></w:p>
    <w:p><w:r><w:t>Escalate critical tickets within 15 minutes.</w:t></w:r></w:p>
  </w:body>
</w:document>`
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatalf("zip create: %v", err)
	}
	if _, err := w.Write([]byte(xmlDoc)); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write docx: %v", err)
	}
}

func TestParseXLSXFilePropagatesVerticalMergesAndExcludesSheets(t *testing.T) {
	dir := t.TempDir()
	xlsxPath := filepath.Join(dir, "catalog.xlsx")
	buildTestWorkbook(t, xlsxPath)

	md, err := ParseXLSXFile(xlsxPath, []string{"scratchpad"})
	if err != nil {
		t.Fatalf("ParseXLSXFile: %v", err)
	}
	if strings.Contains(md, "ScratchPad") || strings.Contains(md, "Noise") {
		t.Fatalf("excluded sheet leaked into output:\n%s", md)
	}
	if !strings.Contains(md, "## Pricing") {
		t.Fatalf("missing Pricing heading:\n%s", md)
	}
	if strings.Count(md, "| Cloud |") != 3 {
		t.Fatalf("expected vertical merge 'Cloud' propagated to all 3 rows, got:\n%s", md)
	}

	res, err := CalculateMarkdownTable(md, "Price", TableOpSum, "Category", "Cloud")
	if err != nil {
		t.Fatalf("CalculateMarkdownTable: %v", err)
	}
	if res.MatchedRows != 3 || res.Formatted != "4000000" {
		t.Fatalf("expected sum=4000000 over 3 rows, got %+v", res)
	}
}

func TestCollectFilesSourceSupportsDOCXAndXLSX(t *testing.T) {
	dir := t.TempDir()
	buildTestWorkbook(t, filepath.Join(dir, "rates.xlsx"))
	buildTestDOCXFile(t, filepath.Join(dir, "sop.docx"))

	specs := []SourceSpec{
		{Kind: "files", Path: "*.xlsx", ACL: []string{"analyst"}, ExcludeSheets: []string{"ScratchPad"}},
		{Kind: "files", Path: "*.docx", ACL: []string{"analyst"}},
	}
	docs, err := Collect(context.Background(), specs, FileKinds(nil), "acme", dir)
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(docs) != 2 {
		t.Fatalf("expected 2 docs (xlsx + docx), got %d", len(docs))
	}
	foundXLSX, foundDOCX := false, false
	for _, d := range docs {
		if strings.Contains(d.Body, "| Cloud | Tier B | 2500000 |") {
			foundXLSX = true
		}
		if strings.Contains(d.Body, "Escalate critical tickets within 15 minutes.") {
			foundDOCX = true
		}
	}
	if !foundXLSX || !foundDOCX {
		t.Fatalf("expected both XLSX and DOCX bodies extracted, got xlsx=%v docx=%v", foundXLSX, foundDOCX)
	}
}
