package ingestion_test

import (
	"context"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
)

// I2, TR2 vế (b) của hợp đồng 0a: một bản ghi xuất ở hai tệp của cùng loại nguồn (cùng ngày, cùng mã nguồn, cùng chữ — đường dẫn tệp không
// tính) chỉ tính một lần; đo trên bộ audit: R-004 ở warehouse.csv và warehouse.json thành 7.700 L. Cùng mã nguồn mà khác chữ thì KHÔNG gộp
// (§5.3, không gộp oan theo giá trị; Q-0A-16 hướng (1) là nợ có chủ ý của 0a).
func TestBanGhiXuatOHaiTepChiTinhMotLan(t *testing.T) {
	dir, sm, rt := napLuocDo(t, strings.Replace(luocDoKhac, "files: [{path: xuat.csv, format: csv}]",
		"files: [{path: xuat.csv, format: csv}, {path: xuat.json, format: json}]", 1))
	write(t, dir, "xuat.csv", "record_id,ma,ngay,luong\nR-1,SO-1,2026-10-19,120\nR-3,SO-2,2026-10-19,50\n")
	write(t, dir, "xuat.json", `[{"record_id":"R-1","ma":"SO-1","ngay":"2026-10-19","luong":"120"},
 {"record_id":"R-3","ma":"SO-2","ngay":"2026-10-19","luong":"60"},
 {"record_id":"R-4","ma":"SO-1","ngay":"2026-10-19","luong":"120"}]`)
	res, err := ingestion.Ingest(context.Background(), dir, rt, sm, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := outcomes(res)
	want := map[string]string{
		"xuat.csv#R-1":  "DH-1 120",
		"xuat.json#R-1": ingestion.ReasonDuplicate + ": cùng loại nguồn, ngày, mã nguồn và nội dung với xuat.csv#R-1 (bản ghi xuất ở hai tệp, chỉ tính một lần)",
		"xuat.csv#R-3":  "DH-2 50",
		"xuat.json#R-3": "DH-2 60",  // cùng mã, khác lượng: không gộp
		"xuat.json#R-4": "DH-1 120", // cùng lượng, khác mã nguồn: hai lần cấp
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: kết cục %q, muốn %q", k, got[k], w)
		}
	}
}

// I3, TR3 của hợp đồng 0a (W = 60 phút, bất kể người gửi; Q-0A-5): tin cùng thực thể, ngày, lượng, đơn vị mà tin đứng ngay trước nó trong
// nhóm (xếp theo giờ gửi, KỂ CẢ tin đã bị giữ) gửi cách ≤ W là nghi gửi lại — cách ly possible_duplicate, không cộng. Đo trên bộ audit: tin
// "lu 02 khoảng 1k2" gửi lại sau 5 phút thành 2.400 L. Cùng lượng cách nhau hơn W ("2k sáng", "2k chiều") vẫn là hai lần cấp.
func TestTinGuiLaiTrongCuaSoKhongCong(t *testing.T) {
	dir, sm, rt := napLuocDo(t, luocDoKhac)
	write(t, dir, "tin.jsonl", strings.Join([]string{
		`{"record_id":"T-0","sent_at":"2026-10-19T08:05:00+07:00","sender":"Minh","text":"đơn đá 300 lít"}`, // đứng trước T-1 cả trong tệp lẫn theo khoá
		`{"record_id":"T-1","sent_at":"2026-10-19T08:00:00+07:00","sender":"Lan","text":"đơn đá 300 lít"}`,
		`{"record_id":"T-5","sent_at":"2026-10-19T08:01:00+07:00","sender":"Lan","text":"đơn đá 200 lít"}`,
		`{"record_id":"T-6","sent_at":"2026-10-19T08:02:00+07:00","sender":"Lan","text":"đơn cát 300 lít"}`,
		`{"record_id":"T-3","sent_at":"2026-10-19T09:30:00+07:00","sender":"Minh","text":"đơn đá 300 lít"}`, // 85 phút sau T-0
		`{"record_id":"T-4","sent_at":"2026-10-19T10:30:00+07:00","sender":"Minh","text":"đơn đá 300 lít"}`, // đúng 60 phút sau T-3
		`{"record_id":"T-7","sent_at":"2026-10-19T10:31:00+07:00","sender":"Lan","text":"đơn đá 300 lít"}`,  // 1 phút sau T-4 (đã bị giữ)
		`{"record_id":"T-8","sent_at":"2026-10-20T08:01:00+07:00","sender":"Lan","text":"đơn đá 300 lít"}`,  // ngày khác
	}, "\n")+"\n")
	res, err := ingestion.Ingest(context.Background(), dir, rt, sm, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := outcomes(res)
	held := func(prev string) string {
		return ingestion.ReasonPossibleDuplicate + ": nghi gửi lại tin.jsonl#" + prev
	}
	want := map[string]string{
		"tin.jsonl#T-1": "DH-2 300", "tin.jsonl#T-0": held("T-1"), "tin.jsonl#T-5": "DH-2 200", "tin.jsonl#T-6": "DH-1 300",
		"tin.jsonl#T-3": "DH-2 300", "tin.jsonl#T-4": held("T-3"), "tin.jsonl#T-7": held("T-4"), "tin.jsonl#T-8": "DH-2 300",
	}
	for k, w := range want {
		if !strings.HasPrefix(got[k], w) {
			t.Errorf("%s: kết cục %q, muốn bắt đầu bằng %q", k, got[k], w)
		}
	}
}
