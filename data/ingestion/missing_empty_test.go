package ingestion_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/xuri/excelize/v2"
)

type pdfGia map[string]string

func (p pdfGia) PDFText(path string) (string, error) { return p[filepath.Base(path)], nil }

func TestDeclaredSourceMissingFileStopsIngest(t *testing.T) {
	dir, sm, rt := napLuocDo(t, luocDoKhac)
	if err := os.Remove(filepath.Join(dir, "xuat.csv")); err != nil {
		t.Fatal(err)
	}
	_, err := ingestion.Ingest(context.Background(), dir, rt, sm, nil)
	if err == nil || contracts.FaultOf(err) != contracts.FaultData || !strings.Contains(err.Error(), "warehouse_slip") || !strings.Contains(err.Error(), "xuat.csv") {
		t.Fatalf("thiếu tệp của nguồn warehouse_slip: lỗi = %v (nhãn %q), muốn lỗi dữ liệu nêu nguồn và tệp", err, contracts.FaultOf(err))
	}
}

func TestMissingRequiredInputFileStopsIngest(t *testing.T) {
	ba := strings.Replace(luocDoKhac, "files: [{path: xuat.csv, format: csv}]",
		"files: [{path: xuat.csv, format: csv}, {path: xuat.json, format: json}, {path: xuat2.csv, format: csv}]", 1)
	for _, c := range []struct {
		name, sources, missing string
		stop                   bool
	}{
		{"mất tệp giữa", ba, "xuat.json", true},
		{"mất tệp cuối", ba, "xuat2.csv", true},
		{"tệp optional vắng", strings.Replace(ba, "{path: xuat.json, format: json}", "{path: xuat.json, format: json, optional: true}", 1), "xuat.json", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, sm, rt := napLuocDo(t, c.sources)
			write(t, dir, "xuat.json", "[]")
			write(t, dir, "xuat2.csv", "record_id,ma,ngay,luong\n")
			if err := os.Remove(filepath.Join(dir, c.missing)); err != nil {
				t.Fatal(err)
			}
			_, err := ingestion.Ingest(context.Background(), dir, rt, sm, nil)
			if c.stop && (err == nil || contracts.FaultOf(err) != contracts.FaultData || !strings.Contains(err.Error(), "thiếu tệp "+c.missing+" ")) {
				t.Fatalf("mất %s: lỗi = %v (nhãn %q), muốn dừng với lỗi dữ liệu nêu đúng tệp", c.missing, err, contracts.FaultOf(err))
			}
			if !c.stop && err != nil {
				t.Fatalf("mất %s (optional): lỗi = %v, muốn nạp được", c.missing, err)
			}
		})
	}
}

func TestEmptyStructuredFileStopsIngest(t *testing.T) {
	const xlsxMap = `entities_file: danh-muc.json
entity_lists: [{list: orders, type: order}]
sources:
  - {type: warehouse_slip, metric: issued_fuel, files: [{path: xuat.xlsx, format: xlsx, sheet: S}], fields: {record_id: record_id, entity: ma, date: ngay, quantity: luong}, default_unit: L, entity_namespace: kho}
`
	const pdfMap = `entities_file: danh-muc.json
entity_lists: [{list: orders, type: order}]
free_text_entity: {type: order, label: đơn hàng}
sources:
  - {type: site_report_form, metric: reported_fuel, files: [{path: "bc/*.pdf", format: pdf_lines}], default_unit: L, free_text: true}
`
	for _, c := range []struct {
		name, sources string
		prep          func(dir string)
		x             pdfGia
		stop          bool
	}{
		{"csv 0 byte", luocDoKhac, func(dir string) { write(t, dir, "xuat.csv", "") }, nil, true},
		{"csv chỉ tiêu đề", luocDoKhac, func(dir string) { write(t, dir, "xuat.csv", "record_id,ma,ngay,luong\n") }, nil, false},
		{"jsonl 0 byte", luocDoKhac, func(dir string) { write(t, dir, "tin.jsonl", "") }, nil, false},
		{"trang tính trống", xlsxMap, func(dir string) { xlsx(t, dir, "xuat.xlsx", "S") }, nil, true},
		{"trang tính chỉ tiêu đề", xlsxMap, func(dir string) { xlsx(t, dir, "xuat.xlsx", "S", "record_id", "ma", "ngay", "luong") }, nil, false},
		{"PDF không có chữ", pdfMap, func(dir string) { write(t, dir, "bc/2026-10-19.pdf", "%PDF") }, pdfGia{"2026-10-19.pdf": "\f\n"}, true},
		{"glob chưa khớp tệp nào", pdfMap, func(string) {}, nil, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, sm, rt := napLuocDo(t, c.sources)
			c.prep(dir)
			_, err := ingestion.Ingest(context.Background(), dir, rt, sm, c.x)
			if c.stop && (err == nil || contracts.FaultOf(err) != contracts.FaultData) {
				t.Fatalf("lỗi = %v (nhãn %q), muốn dừng với lỗi dữ liệu", err, contracts.FaultOf(err))
			}
			if !c.stop && err != nil {
				t.Fatalf("lỗi = %v, muốn nạp được", err)
			}
		})
	}
}

func xlsx(t *testing.T, dir, name, sheet string, header ...any) {
	t.Helper()
	f := excelize.NewFile()
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		t.Fatal(err)
	}
	if len(header) > 0 {
		if err := f.SetSheetRow(sheet, "A1", &header); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.SaveAs(filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
}

func TestRowWithExtraCellsQuarantined(t *testing.T) {
	dir, sm, rt := napLuocDo(t, luocDoKhac)
	write(t, dir, "xuat.csv", "record_id,ma,ngay,luong\nR-1,SO-1,2026-10-19,4,1\nR-2,SO-1,2026-10-19,5,,\n")
	res, err := ingestion.Ingest(context.Background(), dir, rt, sm, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := outcomes(res)
	if q := got["xuat.csv#R-1"]; !strings.HasPrefix(q, ingestion.ReasonUnparseable+": ") || !strings.Contains(q, `"1"`) {
		t.Errorf("R-1 \"4,1\": kết cục %q, muốn cách ly unparseable nêu ô thừa \"1\"", q)
	}
	if got["xuat.csv#R-2"] != "DH-1 5" {
		t.Errorf("R-2 có ô thừa rỗng: kết cục %q, muốn quan sát DH-1 5", got["xuat.csv#R-2"])
	}
}

func TestMalformedPDFLineQuarantined(t *testing.T) {
	dir, sm, rt := napLuocDo(t, `entities_file: danh-muc.json
entity_lists: [{list: orders, type: order}]
free_text_entity: {type: order, label: đơn hàng}
sources:
  - {type: site_report_form, metric: reported_fuel, files: [{path: "bc/*.pdf", format: pdf_lines}], default_unit: L, free_text: true}
`)
	write(t, dir, "bc/2026-10-19.pdf", "%PDF")
	write(t, dir, "bc/2026-10-20.pdf", "%PDF")
	x := pdfGia{
		"2026-10-19.pdf": "Báo cáo ngày 19/10/2026\n1. đơn đá 300 lít\nđơn cát thêm 50 lít\n\n3) đơn đá 20 lít\n2. đơn cát 10 lít\n\f",
		"2026-10-20.pdf": "1. đơn đá 300 lít\n",
	}
	res, err := ingestion.Ingest(context.Background(), dir, rt, sm, x)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"bc/2026-10-19.pdf#1":  "DH-2 300",
		"bc/2026-10-19.pdf#2":  "DH-1 10",
		"bc/2026-10-19.pdf#L3": ingestion.ReasonUnparseable + `: dòng "đơn cát thêm 50 lít" không theo mẫu "<n>. <chữ>" của báo cáo ngày`,
		"bc/2026-10-19.pdf#L5": ingestion.ReasonUnparseable + `: dòng "3) đơn đá 20 lít" không theo mẫu "<n>. <chữ>" của báo cáo ngày`,

		"bc/2026-10-20.pdf#1": "DH-2 300",
	}
	got := outcomes(res)
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: kết cục %q, muốn %q", k, got[k], w)
		}
	}
	if len(got) != len(want) {
		t.Errorf("kết cục = %v, muốn đúng %d khoá (tiêu đề không là bản ghi)", got, len(want))
	}
}

func outcomes(res ingestion.Result) map[string]string {
	out := map[string]string{}
	for _, o := range res.Observations {
		out[o.Key] += o.Entity + " " + o.Value.Number
	}
	for _, q := range res.Quarantined {
		out[q.Key] += q.Reason + ": " + q.Detail
	}
	return out
}

func boSungTepRong(t *testing.T, dir string) {
	t.Helper()
	for name, body := range map[string]string{"warehouse.json": "[]", "erp.json": "[]", "sensor.csv": "record_id\n", "invoices.csv": "record_id\n", "messages.jsonl": ""} {
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			write(t, dir, name, body)
		}
	}
	for name, sheet := range map[string]string{"warehouse.xlsx": "PhieuXuat", "excel_summary.xlsx": "TongHop"} {
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			xlsx(t, dir, name, sheet, "record_id")
		}
	}
}
