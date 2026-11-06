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
