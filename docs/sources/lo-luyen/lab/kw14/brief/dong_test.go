package main

import (
	"strings"
	"testing"
)

// Brief đúng 15 dòng kèm xuống dòng ở cuối (thói quen của trình soạn thảo) vẫn là 15 dòng.
func TestDongCuoiKhongTinh(t *testing.T) {
	b := strings.TrimSpace(mau["brief tốt"])
	for i := len(strings.Split(b, "\n")); i < 15; i++ {
		b += "\n- ghi chú thêm"
	}
	if loi := strings.Join(kiem(b+"\n"), "; "); strings.Contains(loi, "dài") {
		t.Errorf("15 dòng + xuống dòng cuối bị trả vì độ dài: %q", loi)
	}
}

// Mọi ký hiệu so sánh đều là ngưỡng trượt được, không riêng "≤" và "%".
func TestNguongMoiKyHieu(t *testing.T) {
	goc := "Xong khi: `go test ./core/phieu -run TestGuiLai` xanh và đột biến bỏ khoá chống trùng làm test đỏ"
	for _, x := range []string{"Xong khi: p95 < 200 ms", "Xong khi: lỗi = 0", "Xong khi: tỉ lệ đạt >= 99", "Xong khi: thời gian > 5 phút là trượt", "Xong khi: tỉ lệ ≥ 99", "Xong khi: lỗi ≤ 5", "Xong khi: lỗi <= 3"} {
		if loi := kiem(strings.Replace(mau["brief tốt"], goc, x, 1)); len(loi) != 0 {
			t.Errorf("%q là ngưỡng trượt được, phải đạt; ra %v", x, loi)
		}
	}
}

// Dòng thụt lề cũng là một lần ghi mục: "  Xong khi: …" lần hai là MƠ HỒ.
func TestMucThutLeHaiLan(t *testing.T) {
	if loi := strings.Join(kiem(mau["brief tốt"]+"\n  Xong khi: làm cho chuẩn"), "; "); !strings.Contains(loi, `MƠ HỒ: mục "Xong khi" ghi hơn một lần`) {
		t.Errorf("mục thụt lề ghi lần hai phải là MƠ HỒ, ra %q", loi)
	}
}

// "Xong khi" có số 0 mà không phải ngưỡng ("xong 0 việc") cũng là MƠ HỒ: số nào cũng là số, không riêng 1–9.
func TestXongKhiCoSoKhong(t *testing.T) {
	goc := "Xong khi: `go test ./core/phieu -run TestGuiLai` xanh và đột biến bỏ khoá chống trùng làm test đỏ"
	if loi := strings.Join(kiem(strings.Replace(mau["brief tốt"], goc, "Xong khi: xong 0 việc tồn", 1)), "; "); !strings.Contains(loi, "MƠ HỒ") {
		t.Errorf("\"xong 0 việc tồn\" phải là MƠ HỒ, ra %q", loi)
	}
}
