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

// Thang điểm lấn thật: một đoạn có điểm từ khoá rất cao nhưng chỉ ở MỘT danh sách. Cộng thô thì nó đứng đầu;
// RRF chỉ nhìn hạng nên đoạn có mặt ở cả hai danh sách đứng đầu.
func TestRRFKhongBiDiemLonLan(t *testing.T) {
	a := []ketQua{{"A", 9.0}, {"B", 1.0}}
	b := []ketQua{{"B", 0.9}, {"C", 0.85}}
	if x := xep(congTho(a, b)); x[0] != "A" {
		t.Fatalf("ca dựng sai: cộng thô phải cho A đứng đầu, ra %v", x)
	}
	if x := xep(rrf(a, b)); x[0] != "B" {
		t.Errorf("RRF phải cho B (có ở cả hai danh sách) đứng đầu, ra %v", x)
	}
}
