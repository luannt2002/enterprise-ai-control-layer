package ingestion

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/xuri/excelize/v2"
)

func TestPhase1Fix2_ReaderRegistryOCP(t *testing.T) {
	reg := NewReaderRegistry()
	reg.Register("custom_tsv", func(_ context.Context, _ string, _ FileSpec, _ TextExtractor) ([]map[string]string, error) {
		return []map[string]string{{"record_id": "1", "val": "ok"}}, nil
	})
	if !reg.Has("custom_tsv") {
		t.Fatal("expected custom_tsv to be registered")
	}
	rows, err := reg.Read(context.Background(), "ignored.tsv", FileSpec{Format: "custom_tsv"}, nil)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(rows) != 1 || rows[0]["val"] != "ok" {
		t.Fatalf("unexpected rows: %+v", rows)
	}
}

func TestPhase1Fix3_ExcelVerticalMergedCells(t *testing.T) {
	dir := t.TempDir()
	xlsxPath := filepath.Join(dir, "merged.xlsx")

	f := excelize.NewFile()
	sheet := "Sheet1"
	_ = f.SetCellValue(sheet, "A1", "record_id")
	_ = f.SetCellValue(sheet, "B1", "date")
	_ = f.SetCellValue(sheet, "C1", "entity")
	_ = f.SetCellValue(sheet, "D1", "quantity")

	_ = f.SetCellValue(sheet, "A2", "R1")
	_ = f.SetCellValue(sheet, "B2", "2026-10-10")
	_ = f.SetCellValue(sheet, "C2", "EX-01")
	_ = f.SetCellValue(sheet, "D2", "100")

	_ = f.SetCellValue(sheet, "A3", "R2")
	_ = f.SetCellValue(sheet, "D3", "250")
	_ = f.MergeCell(sheet, "B2", "B3")
	_ = f.MergeCell(sheet, "C2", "C3")

	if err := f.SaveAs(xlsxPath); err != nil {
		t.Fatalf("save xlsx: %v", err)
	}
	_ = f.Close()

	rows, err := readXLSX(xlsxPath, sheet, 0)
	if err != nil {
		t.Fatalf("readXLSX: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[1]["date"] != "2026-10-10" || rows[1]["entity"] != "EX-01" {
		t.Fatalf("vertical merge not forward-filled: %+v", rows[1])
	}
}

func TestPhase1Fix5_BoundedFileSizeGuard(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "big.csv")
	if err := os.WriteFile(csvPath, []byte("a,b\n1,2\n3,4\n5,6\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readCSV(csvPath, 8); err == nil {
		t.Fatal("expected error when file exceeds MaxBytes")
	}
}

type stubTextExtractor struct{ text string }

func (s stubTextExtractor) PDFText(_ string) (string, error) { return s.text, nil }

func TestPhase1Fix7_ConfigurablePDFHeaderLinesAndLinePattern(t *testing.T) {
	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "2026-10-10.pdf")
	if err := os.WriteFile(pdfPath, []byte("%PDF-1.4"), 0o600); err != nil {
		t.Fatal(err)
	}
	stub := stubTextExtractor{
		text: "CONG TY ABC\nBAO CAO NGAY 10/10\n#01: may 03 400 L\n#02: may 04 500 L\n",
	}
	rows, err := readPDFLines(context.Background(), pdfPath, FileSpec{
		Format:      "pdf_lines",
		HeaderLines: 2,
		LinePattern: `^\s*#(\d+):\s+(.+?)\s*$`,
	}, stub)
	if err != nil {
		t.Fatalf("readPDFLines: %v", err)
	}
	if len(rows) != 2 || rows[0]["record_id"] != "01" || rows[1]["record_id"] != "02" {
		t.Fatalf("unexpected pdf rows: %+v", rows)
	}
}

func TestPhase1Fix1_MessageClassifierNegationAwareAndDI(t *testing.T) {
	sm := SourceMap{ResendWindowMinutes: 15}
	if got := sm.EffectiveResendWindow(); got != 15*time.Minute {
		t.Fatalf("expected 15m, got %v", got)
	}

	rt, err := tenant.Load("../../tenants/construction/pack")
	if err != nil {
		t.Fatalf("load pack: %v", err)
	}
	cls := NewRuleMessageClassifier([]string{"dự kiến", "kế hoạch"}, []string{"đính chính", "sửa lại"})
	c := &conformer{
		ctx:        context.Background(),
		rt:         rt,
		classifier: cls,
		dedup:      NewDeduplicator(15 * time.Minute),
	}
	day := time.Date(2026, 10, 10, 0, 0, 0, 0, rt.Location)

	if _, _, _, reason, _ := c.freeText("Dự kiến ngày mai cấp máy 03 500 L", "an", day); reason != ReasonPlanMessage {
		t.Fatalf("expected %s, got %q", ReasonPlanMessage, reason)
	}
	if _, _, _, reason, _ := c.freeText("Đính chính máy 03 hôm nay 450 L", "an", day); reason != ReasonCorrectionMessage {
		t.Fatalf("expected %s, got %q", ReasonCorrectionMessage, reason)
	}

	normNeg := rt.Normalizer.Normalize("Hôm nay không phải dự kiến mà đã cấp thật 500 L", normalization.Options{Now: day})
	if got := cls.Classify(normNeg); got.Kind != KindOccurred {
		t.Fatalf("negated plan phrase must be KindOccurred, got %+v", got)
	}
}
