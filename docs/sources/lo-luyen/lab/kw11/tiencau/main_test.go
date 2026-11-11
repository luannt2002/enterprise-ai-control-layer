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

// Phương án C tính tay: 600 câu đi luật (0 đồng model), 400 câu × 5 = 2.000; đúng = 600 × 0,99 + 400 × 0,70 = 874.
func TestDuongLuatKhongTonTienModel(t *testing.T) {
	k := tinh(phuongAn{"x", 0.6, 0.99, 5, 0.70})
	if math.Abs(k.tienModel-2000) > 1e-9 {
		t.Errorf("câu đi luật phải 0 đồng model: muốn tiền model 2000, ra %v", k.tienModel)
	}
	if math.Abs(k.dung-874) > 1e-9 {
		t.Errorf("số câu đúng phải dùng tỉ lệ đúng của luật: muốn 874, ra %v", k.dung)
	}
}

// Câu sai của đường LUẬT cũng tốn tiền người. Phương án C tính tay: luật 600 câu × 0,99 = 594 đúng, model 400 × 0,70 = 280 đúng;
// 1000 − 874 = 126 câu sai × 200 đồng = 25.200 đồng tiền người.
func TestTienNguoiGomCauSaiCuaLuat(t *testing.T) {
	k := tinh(phuongAn{"x", 0.6, 0.99, 5, 0.70})
	if math.Abs(k.dung-874) > 1e-9 || math.Abs(k.tienNguoi-25200) > 1e-9 {
		t.Errorf("muốn 874 câu đúng, tiền người 25200; ra %v, %v", k.dung, k.tienNguoi)
	}
}

// Đúng MỘT câu đúng (1.000 câu × 0,001) vẫn tính được: chỉ 0 câu đúng mới không tính. Tính tay: (10.000 + 999 × 200) / 1.
func TestMotCauDungVanTinh(t *testing.T) {
	if got, err := tienMoiCauDung(tinh(phuongAn{"x", 0, 0, 10, 0.001})); err != nil || math.Abs(got-209800) > 1e-6 {
		t.Errorf("muốn 209800, ra %v, %v", got, err)
	}
}
