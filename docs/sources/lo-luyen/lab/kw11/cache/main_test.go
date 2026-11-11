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

// Ca tính tay: tiền tố 2.000, phần đổi 100, 3 lần. Lần 1 ghi: 2.000 × 1,25 + 100 = 2.600; lần 2, 3 đọc: 2.000 × 0,1 + 100 = 300 mỗi lần.
func TestCongDungTungLuot(t *testing.T) {
	if _, b := chiPhi(2000, 100, 3, false); b != 3200 {
		t.Errorf("muốn 3200 (lượt đọc vẫn trả đủ phần đổi), ra %v", b)
	}
}

// Biên ngưỡng: tiền tố đúng 1.024 token thì được cache, 1.023 thì không. Lượt đầu là lượt GHI (1,25×). Tính tay:
// 1.024 × 1,25 + 1.024 × 0,1 = 1.382,4 cho hai lượt; một lượt 2.000 + 100 = 2.000 × 1,25 + 100 = 2.600.
func TestBienNguongVaLuotDauGhi(t *testing.T) {
	if _, b := chiPhi(1024, 0, 2, false); b != 1382.4 {
		t.Errorf("tiền tố 1.024 phải được cache: muốn 1382.4, ra %v", b)
	}
	if a, b := chiPhi(1023, 0, 2, false); a != b {
		t.Errorf("tiền tố 1.023 dưới ngưỡng mà giá giảm: %v → %v", a, b)
	}
	if _, b := chiPhi(2000, 100, 1, false); b != 2600 {
		t.Errorf("một lượt duy nhất là lượt ghi: muốn 2600, ra %v", b)
	}
}
