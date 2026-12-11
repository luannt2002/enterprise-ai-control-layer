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
	if err != nil || kind2 != GoogleKindDoc || u2 != "https://docs.google.com/document/d/doc999/export?format=docx" {
		t.Fatalf("unexpected doc export: u=%q kind=%q err=%v", u2, kind2, err)
	}
	u3, kind3, err := BuildGoogleExportURL("https://docs.google.com/presentation/d/sld777/edit")
	if err != nil || kind3 != GoogleKindSlide || u3 != "https://docs.google.com/presentation/d/sld777/export/pptx" {
		t.Fatalf("unexpected slide export: u=%q kind=%q err=%v", u3, kind3, err)
	}
	u4, kind4, err := BuildGoogleExportURL("https://drive.google.com/file/d/drv888/view")
	if err != nil || kind4 != GoogleKindDrive || u4 != "https://drive.google.com/uc?export=download&id=drv888" {
		t.Fatalf("unexpected drive export: u=%q kind=%q err=%v", u4, kind4, err)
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
