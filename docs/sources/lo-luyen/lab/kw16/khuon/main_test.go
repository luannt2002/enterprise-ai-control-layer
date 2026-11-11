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

// Ngưỡng SMOKE đúng 20: 19 câu chung là SMOKE, 20 câu là đủ cỡ.
func TestNguongSmoke20(t *testing.T) {
	cau := func(n int) map[string]bool {
		m := map[string]bool{}
		for _, c := range du(n) {
			m[c] = true
		}
		return m
	}
	if s := cungCau(cau(19), cau(19)); s.nhan != "SMOKE" {
		t.Errorf("19 câu chung phải là SMOKE, ra %q", s.nhan)
	}
	if s := cungCau(cau(20), cau(20)); s.nhan != "đủ cỡ" {
		t.Errorf("20 câu chung phải là đủ cỡ, ra %q", s.nhan)
	}
}

// Hoà trên cùng câu cũng là DỪNG: nhánh mới không hơn thì không có lý do vá tiếp.
func TestHoaThiDung(t *testing.T) {
	if kq, _ := dungVa(soSanh{chung: du(20), nenDat: 12, moiDat: 12, nhan: "đủ cỡ"}, []int{1, 2, 3}); kq != "DỪNG" {
		t.Errorf("hoà 12/20 với 12/20 phải là DỪNG, ra %q", kq)
	}
}

// Hai bước không tăng ngay ở đầu dãy cũng là DỪNG: [5, 5, 4, 6] dừng ở bước 2–3, dù bước sau có tăng.
func TestHaiBuocKhongTangODau(t *testing.T) {
	s := soSanh{chung: du(20), nenDat: 10, moiDat: 12, nhan: "đủ cỡ"}
	if kq, _ := dungVa(s, []int{5, 5, 4, 6}); kq != "DỪNG" {
		t.Errorf("5 → 5 → 4 ở đầu dãy phải DỪNG; ra %q", kq)
	}
}

// "Không tăng" gồm cả đứng yên: 5 → 5 → 5 là hai bước liên tiếp không tăng.
func TestDungYenCungLaKhongTang(t *testing.T) {
	s := soSanh{chung: du(20), nenDat: 10, moiDat: 12, nhan: "đủ cỡ"}
	if kq, _ := dungVa(s, []int{3, 5, 5, 5}); kq != "DỪNG" {
		t.Errorf("5 → 5 → 5 phải DỪNG; ra %q", kq)
	}
}
