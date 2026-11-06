package main

import (
	"strings"
	"testing"
)

func TestBriefTotDat(t *testing.T) {
	if loi := kiem(mau["brief tốt"]); len(loi) != 0 {
		t.Errorf("brief tốt bị trả lại: %v", loi)
	}
}

func TestXongKhiPhaiTruotDuoc(t *testing.T) {
	loi := strings.Join(kiem(mau["Xong khi mơ hồ"]), "; ")
	if !strings.Contains(loi, "không trượt được") {
		t.Errorf("\"Xong khi: làm cho chuẩn\" phải bị trả lại, ra %q", loi)
	}
}

func TestThieuMuc(t *testing.T) {
	if !strings.Contains(strings.Join(kiem(mau["thiếu Xong khi"]), "; "), "thiếu mục \"Xong khi\"") {
		t.Error("brief thiếu Xong khi mà không bị bắt")
	}
}

// "Xong khi" có số mà không phải ngưỡng: không cho qua, không bác thẳng, mà báo MƠ HỒ để người xem.
func TestXongKhiCoSoMaKhongPhaiNguongLaMoHo(t *testing.T) {
	b := strings.Replace(mau["brief tốt"], "Xong khi: `go test ./core/phieu -run TestGuiLai` xanh và đột biến bỏ khoá chống trùng làm test đỏ", "Xong khi: xong 2 việc", 1)
	if loi := strings.Join(kiem(b), "; "); !strings.Contains(loi, "MƠ HỒ") {
		t.Errorf("\"xong 2 việc\" phải bị báo mơ hồ; ra %q", loi)
	}
	b = strings.Replace(mau["brief tốt"], "Xong khi: `go test ./core/phieu -run TestGuiLai` xanh và đột biến bỏ khoá chống trùng làm test đỏ", "Xong khi: tỉ lệ trùng phiếu ≤ 0 trên 1000 lần gửi lại", 1)
	if loi := kiem(b); len(loi) != 0 {
		t.Errorf("ngưỡng \"≤ 0\" là trượt được, phải đạt; ra %v", loi)
	}
}
