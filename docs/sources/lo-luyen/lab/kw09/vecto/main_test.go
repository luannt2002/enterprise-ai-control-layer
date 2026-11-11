package main

import (
	"math"
	"testing"
)

func TestCosine(t *testing.T) {
	a, b, khong := []float64{1, 0}, []float64{0, 1}, []float64{0, 0}
	if got := cosine(a, a); math.Abs(got-1) > 1e-12 {
		t.Errorf("cùng hướng phải là 1, ra %v", got)
	}
	if got := cosine(a, b); got != 0 {
		t.Errorf("vuông góc phải là 0, ra %v", got)
	}
	if got := cosine(a, khong); got != 0 || math.IsNaN(got) {
		t.Errorf("vector 0 phải trả 0, không được NaN; ra %v", got)
	}
}

func TestDongNghiaGanNhau(t *testing.T) {
	if got := cosine(nhung("dầu"), nhung("nhiên liệu")); math.Abs(got-1) > 1e-12 {
		t.Errorf("\"dầu\" và \"nhiên liệu\" cùng khái niệm, cosine phải là 1; ra %v", got)
	}
}

// Vector dài khác 1: cosine chỉ đo HƯỚNG. {3, 4} với {6, 8} cùng hướng ⇒ 1; {3, 4} với {4, 3} ⇒ 24/25 = 0,96 (tính tay).
func TestCosineChiaDoDai(t *testing.T) {
	if got := cosine([]float64{3, 4}, []float64{6, 8}); math.Abs(got-1) > 1e-12 {
		t.Errorf("cùng hướng, khác độ dài, phải là 1; ra %v", got)
	}
	if got := cosine([]float64{3, 4}, []float64{4, 3}); math.Abs(got-0.96) > 1e-12 {
		t.Errorf("muốn 0,96, ra %v", got)
	}
}

// Vector 0 ở vế ĐẦU cũng ra 0, không NaN.
func TestVectoKhongODauVe(t *testing.T) {
	if got := cosine([]float64{0, 0}, []float64{3, 4}); got != 0 || math.IsNaN(got) {
		t.Errorf("cosine(0, v) phải là 0, ra %v", got)
	}
}

// Nhúng cộng vector khái niệm trên đủ 6 chiều: "máy đào" là chiều 1 (đáp án ghi tay theo tuDien).
func TestNhungDuSauChieu(t *testing.T) {
	if v := nhung("máy đào"); len(v) != 6 || v[1] != 1 || v[0] != 0 {
		t.Errorf("muốn [0 1 0 0 0 0], ra %v", v)
	}
}
