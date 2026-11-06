package main

import (
	"math"
	"testing"
)

func TestRRFHangMot(t *testing.T) {
	got := rrf([]ketQua{{"A", 99}})["A"]
	if math.Abs(got-1.0/61) > 1e-15 {
		t.Errorf("hạng 1 phải được 1/(60+1) = %.6f, ra %.6f", 1.0/61, got)
	}
}

// Đoạn đứng đầu danh sách vector nhưng thứ 4 bên từ khoá phải lên trên đoạn chỉ có ở một danh sách.
func TestRRFKhongBiThangDiemLan(t *testing.T) {
	x := xep(rrf(tuKhoa, vecto))
	pos := map[string]int{}
	for i, id := range x {
		pos[id] = i
	}
	if pos["QT-02"] > pos["SO-11"] || pos["QT-02"] > pos["HD-05"] {
		t.Errorf("QT-02 có mặt ở cả hai danh sách mà xếp sau đoạn chỉ có ở một danh sách: %v", x)
	}
}
