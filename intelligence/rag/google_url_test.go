package rag

import (
	"strings"
	"testing"
)

func TestBuildGoogleExportURLParsesSheetsAndDocs(t *testing.T) {
	u, kind, err := BuildGoogleExportURL("https://docs.google.com/spreadsheets/d/abc123_XYZ/edit?gid=42")
	if err != nil || kind != GoogleKindSheet || u != "https://docs.google.com/spreadsheets/d/abc123_XYZ/export?format=csv&gid=42" {
		t.Fatalf("unexpected sheet export: u=%q kind=%q err=%v", u, kind, err)
	}
	u2, kind2, err := BuildGoogleExportURL("https://docs.google.com/document/d/doc999/edit")
	if err != nil || kind2 != GoogleKindDoc || u2 != "https://docs.google.com/document/d/doc999/export?format=txt" {
		t.Fatalf("unexpected doc export: u=%q kind=%q err=%v", u2, kind2, err)
	}
	if _, _, err := BuildGoogleExportURL("https://example.com/file"); err == nil {
		t.Fatal("expected error for unsupported URL")
	}
}

func TestCSVToMarkdownPartitionsLargeTables(t *testing.T) {
	csvData := "ColA,ColB\n1,a\n2,b\n3,c\n4,d\n5,e\n"
	md := CSVToMarkdown(csvData, "Sales", 2, 500)
	if strings.Count(md, "| ColA | ColB |") != 3 {
		t.Fatalf("expected header repeated 3 times for 5 rows with maxRows=2:\n%s", md)
	}
	if !strings.Contains(md, "## Sales — 1..2 (1/3)") || !strings.Contains(md, "## Sales — 5..5 (3/3)") {
		t.Fatalf("missing partition headings:\n%s", md)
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
