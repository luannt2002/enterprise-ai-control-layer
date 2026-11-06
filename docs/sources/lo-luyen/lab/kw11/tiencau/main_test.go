package main

import (
	"math"
	"testing"
)

// Ca tính tay: 1000 câu, model 10 đồng, đúng 50 % ⇒ tiền model 10.000, 500 câu sai × 200 = 100.000; 110.000 / 500 = 220.
func TestTienMoiCauDungTinhCaTienNguoi(t *testing.T) {
	got, err := tienMoiCauDung(tinh(phuongAn{"x", 0, 0, 10, 0.5}))
	if err != nil || math.Abs(got-220) > 1e-9 {
		t.Errorf("muốn 220 (gồm tiền người), ra %v, %v", got, err)
	}
}

func TestKhongCoCauDungThiKhongTinh(t *testing.T) {
	if _, err := tienMoiCauDung(tinh(phuongAn{"x", 0, 0, 10, 0})); err == nil {
		t.Error("0 câu đúng mà vẫn ra một con số")
	}
}
