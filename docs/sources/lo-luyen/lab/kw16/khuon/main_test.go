package main

import "testing"

func TestChiSoTrenCauChung(t *testing.T) {
	nen := map[string]bool{"a": true, "b": false, "c": true}
	moi := map[string]bool{"b": true, "c": true, "x": true, "y": true}
	s := cungCau(nen, moi)
	if len(s.chung) != 2 || s.nenDat != 1 || s.moiDat != 2 || s.nhan != "SMOKE" {
		t.Errorf("muốn 2 câu chung, nền 1, mới 2, SMOKE; ra %+v", s)
	}
}

func TestNenThangThiDung(t *testing.T) {
	if dung, _ := dungVa(soSanh{chung: []string{"a", "b"}, nenDat: 2, moiDat: 1}, []int{1, 2, 3}); !dung {
		t.Error("nhánh nền thắng trên cùng câu mà không báo dừng")
	}
}

func TestHaiBuocKhongTangThiDung(t *testing.T) {
	s := soSanh{chung: []string{"a", "b"}, nenDat: 0, moiDat: 2}
	if dung, _ := dungVa(s, []int{3, 5, 5, 4}); !dung {
		t.Error("5 → 5 → 4 là 2 bước liên tiếp không tăng mà không báo dừng")
	}
	if dung, _ := dungVa(s, []int{3, 4, 4, 6}); dung {
		t.Error("chỉ một bước không tăng mà đã báo dừng")
	}
}
