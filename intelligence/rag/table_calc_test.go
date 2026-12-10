package rag

import "testing"

func TestCalculateMarkdownTableExactDecimalOperations(t *testing.T) {
	md := `
| Hạng mục | Khu vực | Số lượng | Đơn giá |
| --- | --- | --- | --- |
| A | Bắc | 0.1 | 1.500.000 |
| B | Bắc | 0.2 | 2.500.000 |
| C | Nam | 0.3 | 3.000.000 |
`
	sumRes, err := CalculateMarkdownTable(md, "so luong", TableOpSum, "khu vuc", "bac")
	if err != nil {
		t.Fatalf("SUM error: %v", err)
	}
	if sumRes.Formatted != "0.3" || sumRes.MatchedRows != 2 {
		t.Fatalf("exact decimal SUM failed: got %s (rows=%d), want 0.3 (rows=2)", sumRes.Formatted, sumRes.MatchedRows)
	}

	avgRes, err := CalculateMarkdownTable(md, "don gia", TableOpAvg, "khu vuc", "bac")
	if err != nil {
		t.Fatalf("AVG error: %v", err)
	}
	if avgRes.Formatted != "2000000" {
		t.Fatalf("AVG got %s, want 2000000", avgRes.Formatted)
	}

	medRes, err := CalculateMarkdownTable(md, "don gia", TableOpMedian, "", "")
	if err != nil {
		t.Fatalf("MEDIAN error: %v", err)
	}
	if medRes.Formatted != "2500000" {
		t.Fatalf("MEDIAN got %s, want 2500000", medRes.Formatted)
	}

	cntRes, err := CalculateMarkdownTable(md, "hang muc", TableOpCount, "khu vuc", "nam")
	if err != nil {
		t.Fatalf("COUNT error: %v", err)
	}
	if cntRes.Formatted != "1" {
		t.Fatalf("COUNT got %s, want 1", cntRes.Formatted)
	}
}

func TestCalculateMarkdownTableHandlesErrors(t *testing.T) {
	if _, err := CalculateMarkdownTable("no table here", "col", TableOpSum, "", ""); err == nil {
		t.Fatal("expected error when no table exists")
	}
	md := "| A | B |\n| --- | --- |\n| x | y |\n"
	if _, err := CalculateMarkdownTable(md, "missing", TableOpSum, "", ""); err == nil {
		t.Fatal("expected error for missing column")
	}
	if _, err := CalculateMarkdownTable(md, "B", TableOpSum, "", ""); err == nil {
		t.Fatal("expected error for non-numeric column")
	}
}
