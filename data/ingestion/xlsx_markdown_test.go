package ingestion

import (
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
	if !strings.Contains(md, "| Cloud | Tier B | 2500000 |") {
		t.Fatalf("expected Tier B row, got:\n%s", md)
	}
}

func TestRenderXLSXSheetSwitchesToRowCardsForWideSheets(t *testing.T) {
	header := []string{"C1", "C2", "C3", "C4", "C5", "C6", "C7", "C8", "C9"}
	row := []string{"V1", "", "V3", "", "", "", "", "", "V9"}
	md := renderXLSXSheet("WideMatrix", [][]string{header, row})
	if !strings.Contains(md, "### Row 1") || !strings.Contains(md, "- C1: V1") || !strings.Contains(md, "- C9: V9") {
		t.Fatalf("expected row_card rendering for >8 cols:\n%s", md)
	}
	if strings.Contains(md, "- C2:") {
		t.Fatalf("empty cells should be omitted in row_card mode:\n%s", md)
	}
}
