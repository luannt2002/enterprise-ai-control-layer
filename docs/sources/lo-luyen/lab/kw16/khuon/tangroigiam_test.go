package main

import "testing"

// Tăng rồi giảm một lần (5, 6, 5) mới là MỘT bước không tăng: chưa đủ hai bước liên tiếp nên VÁ TIẾP.
func TestTangRoiGiamChuaDung(t *testing.T) {
	if kq, _ := dungVa(soSanh{chung: du(20), nenDat: 10, moiDat: 12, nhan: "đủ cỡ"}, []int{5, 6, 5}); kq != "VÁ TIẾP" {
		t.Errorf("5, 6, 5 chỉ một bước không tăng: muốn VÁ TIẾP, ra %q", kq)
	}
}
