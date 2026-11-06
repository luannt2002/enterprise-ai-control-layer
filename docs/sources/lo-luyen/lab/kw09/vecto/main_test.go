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
