package ingestion

import (
	"strings"
	"testing"
)

func TestPickXLSXHeaderRowSkipsMergedTitleBanner(t *testing.T) {
	rows := [][]string{
		{"PRICE LIST 2026", "PRICE LIST 2026", "PRICE LIST 2026"},
		{"Code", "Name", "Price"},
		{"P01", "Widget", "100000"},
	}
	if idx := pickXLSXHeaderRow(rows); idx != 1 {
		t.Fatalf("expected header row 1, got %d", idx)
	}
	md := renderXLSXSheet("Catalog", rows)
	if strings.Contains(md, "PRICE LIST 2026") || !strings.Contains(md, "| Code | Name | Price |") {
		t.Fatalf("expected merged title skipped and real header rendered, got:\n%s", md)
	}
}
