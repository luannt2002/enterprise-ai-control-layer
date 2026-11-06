package main

import (
	"fmt"
	"testing"
)

func du(n int) []string { // n câu chung giả, để qua ngưỡng SMOKE
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("c%02d", i)
	}
	return out
}

func TestChiSoTrenCauChung(t *testing.T) {
	nen := map[string]bool{"a": true, "b": false, "c": true}
	moi := map[string]bool{"b": true, "c": true, "x": true, "y": true}
	s := cungCau(nen, moi)
	if len(s.chung) != 2 || s.nenDat != 1 || s.moiDat != 2 || s.nhan != "SMOKE" {
		t.Errorf("muốn 2 câu chung, nền 1, mới 2, SMOKE; ra %+v", s)
	}
}

// Mẫu chung < 20 câu: không tự kết luận, đưa người xem.
func TestSmokeThiCanNguoiXem(t *testing.T) {
	if kq, _ := dungVa(soSanh{chung: du(6), nenDat: 4, moiDat: 3, nhan: "SMOKE"}, nil); kq != "CẦN NGƯỜI XEM" {
		t.Errorf("6 câu chung phải ra CẦN NGƯỜI XEM, ra %q", kq)
	}
}

func TestNenThangThiDung(t *testing.T) {
	if kq, _ := dungVa(soSanh{chung: du(20), nenDat: 12, moiDat: 11, nhan: "đủ cỡ"}, []int{1, 2, 3}); kq != "DỪNG" {
		t.Errorf("nhánh nền thắng trên 20 câu chung mà không báo DỪNG; ra %q", kq)
	}
}

func TestHaiBuocKhongTangThiDung(t *testing.T) {
	s := soSanh{chung: du(20), nenDat: 10, moiDat: 12, nhan: "đủ cỡ"}
	if kq, _ := dungVa(s, []int{3, 5, 5, 4}); kq != "DỪNG" {
		t.Errorf("5 → 5 → 4 là 2 bước liên tiếp không tăng mà không báo DỪNG; ra %q", kq)
	}
	if kq, _ := dungVa(s, []int{3, 4, 4, 6}); kq != "VÁ TIẾP" {
		t.Errorf("chỉ một bước không tăng mà đã dừng; ra %q", kq)
	}
}
