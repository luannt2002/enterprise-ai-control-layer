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

// pdfGia trả chữ dựng sẵn theo tên tệp, thay pdftotext: test chỉ kiểm cách bộ đọc tách dòng.
type pdfGia map[string]string

func (p pdfGia) PDFText(path string) (string, error) { return p[filepath.Base(path)], nil }

// I1: nạp THAY toàn bộ dữ liệu của tenant — nguồn đã khai mà mất tệp thì lần nạp phải dừng (lỗi dữ liệu), không thay dữ liệu cũ của
// nguồn bằng rỗng một cách im lặng (đo trên bộ audit: bỏ sensor.csv → rc=0, mất mọi fact cảm biến).
func TestNguonKhaiMaThieuTepThiDung(t *testing.T) {
	dir, sm, rt := napLuocDo(t, luocDoKhac)
	if err := os.Remove(filepath.Join(dir, "xuat.csv")); err != nil {
		t.Fatal(err)
	}
	_, err := ingestion.Ingest(context.Background(), dir, rt, sm, nil)
	if err == nil || contracts.FaultOf(err) != contracts.FaultData || !strings.Contains(err.Error(), "warehouse_slip") || !strings.Contains(err.Error(), "xuat.csv") {
		t.Fatalf("thiếu tệp của nguồn warehouse_slip: lỗi = %v (nhãn %q), muốn lỗi dữ liệu nêu nguồn và tệp", err, contracts.FaultOf(err))
	}
}

// I1 theo TỪNG tệp (soát độc lập, [P2]): nguồn khai N tệp cố định, mất MỘT tệp mà các tệp kia còn thì lần nạp vẫn dừng và nêu đúng tệp mất —
// trước bản sửa này chỉ dừng khi nguồn mất HẾT tệp, nên warehouse_slip (3 tệp) mất 1–2 tệp vẫn nạp im lặng. Tệp pack khai optional thì được vắng.
func TestMatMotTrongNTepThiDung(t *testing.T) {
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

// I1, vế RỖNG: tệp không có cả dòng tiêu đề (CSV 0 byte, trang tính trống) hay PDF không có chữ là tệp hỏng / xuất dở, không phải
// "nguồn không có bản ghi" — dừng. Tệp chỉ có tiêu đề và JSONL 0 byte là nguồn không có bản ghi hợp lệ (tenant def-build của bộ sinh) — nạp.
func TestTepRongCauTrucThiDung(t *testing.T) {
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
		{"glob chưa khớp tệp nào", pdfMap, func(string) {}, nil, false}, // báo cáo ngày: chưa có ngày nào là trạng thái hợp lệ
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

// xlsx ghi một tệp xlsx có đúng một trang tên sheet; header rỗng = trang không có dòng nào.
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

// I4: hàng CSV có ô chữ ngoài các cột của tiêu đề ("4,1" không ngoặc kép thành hai ô) trước đây bị cắt im lặng thành 4 — nay vào cách ly
// kèm lý do. Ô thừa rỗng (dấu phẩy cuối dòng) không phải dữ liệu: hàng vẫn nạp.
func TestHangThuaOVaoCachLy(t *testing.T) {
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

// I4: dòng PDF không theo mẫu "<n>. <chữ>" trước đây bị bỏ im lặng — nay vào cách ly với khoá "L<thứ tự dòng>" (unit_key của hợp đồng 0a,
// §2.4) và nguyên văn dòng. Dòng không rỗng đầu tiên là tiêu đề của báo cáo, trừ khi chính nó là dòng bản ghi.
func TestDongPDFSaiMauVaoCachLy(t *testing.T) {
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
		// dòng đầu là dòng bản ghi: không bị coi là tiêu đề; cùng chữ với dòng 1 ngày 19 nhưng khác ngày nên không phải bản trùng (TR2 của 0a)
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

// outcomes: khoá → "thực thể lượng" với quan sát, "lý do: chi tiết" với cách ly. Một khoá có hai kết cục thì test hỏng ngay.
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

// boSungTepRong ghi tệp hợp lệ không có bản ghi cho các tệp cố định của pack tham chiếu mà fixture chưa dựng: từ I1, nguồn đã khai mà
// không có tệp nào thì lần nạp dừng, nên fixture chỉ dựng vài nguồn phải có mặt đủ tệp của các nguồn còn lại.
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
