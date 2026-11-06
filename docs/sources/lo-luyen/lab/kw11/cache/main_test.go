package main

import "testing"

func TestDuoiNguongKhongGiam(t *testing.T) {
	if a, b := chiPhi(900, 200, 10, false); a != b {
		t.Errorf("tiền tố dưới ngưỡng mà giá giảm (%v → %v): cache không xảy ra thì không được tính giảm", a, b)
	}
}

func TestSuaDauMoiLanDatHonKhongCache(t *testing.T) {
	if a, b := chiPhi(3000, 200, 10, true); b <= a {
		t.Errorf("sửa phần đầu mỗi lượt phải đắt hơn không cache (ghi lại mỗi lần 1,25×): %v so với %v", b, a)
	}
}

func TestHaiLanDaRe(t *testing.T) {
	if a, b := chiPhi(3000, 200, 2, false); b >= a {
		t.Errorf("hai lần cùng tiền tố phải rẻ hơn: %v so với %v", b, a)
	}
}
