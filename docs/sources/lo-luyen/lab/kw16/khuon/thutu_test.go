package main

import "testing"

// Câu chung là câu có mặt ở CẢ HAI nhánh, kể cả câu nhánh mới làm sai (đáp án đếm tay: 2 câu chung, nền 2, mới 1).
func TestCauChungGomCauMoiSai(t *testing.T) {
	s := cungCau(map[string]bool{"a": true, "b": true}, map[string]bool{"a": false, "b": true})
	if len(s.chung) != 2 || s.nenDat != 2 || s.moiDat != 1 {
		t.Errorf("muốn 2 câu chung, nền 2, mới 1; ra %+v", s)
	}
}

// SMOKE xét TRƯỚC luật dừng: mẫu nhỏ thì máy trả CẦN NGƯỜI XEM, kể cả khi điểm từng bước 3, 5, 5, 4 đã "không tăng".
func TestSmokeXetTruocLuatDung(t *testing.T) {
	if kq, _ := dungVa(soSanh{chung: du(6), nenDat: 2, moiDat: 4, nhan: "SMOKE"}, []int{3, 5, 5, 4}); kq != "CẦN NGƯỜI XEM" {
		t.Errorf("SMOKE phải ra CẦN NGƯỜI XEM, ra %q", kq)
	}
}
