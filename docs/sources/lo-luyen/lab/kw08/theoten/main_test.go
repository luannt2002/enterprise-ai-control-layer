package main

import (
	"strings"
	"testing"
)

func TestTheoTenBatMatVaSkip(t *testing.T) {
	nen := ketQua{"A": "PASS", "B": "PASS"}
	moi := ketQua{"B": "SKIP", "C": "PASS"}
	got := strings.Join(theoTen(nen, moi), "\n")
	if d := theoTen(ketQua{"A": "SKIP"}, ketQua{"A": "SKIP"}); len(d) != 1 || d[0] != "A: SKIP (không phải xanh)" {
		t.Errorf("SKIP ở cả hai bản vẫn không phải xanh, phải báo; ra %v", d)
	}
	for _, can := range []string{"A: MẤT", "B: SKIP", "C: MỚI"} {
		if !strings.Contains(got, can) {
			t.Errorf("thiếu %q trong:\n%s", can, got)
		}
	}
}

// Ca mơ hồ: trạng thái rỗng (log cụt) hay lạ thì báo MƠ HỒ, kể cả khi hai bản "giống nhau".
func TestTrangThaiLaLaMoHo(t *testing.T) {
	for _, moi := range []ketQua{{"A": ""}, {"A": "ERROR"}} {
		if d := strings.Join(theoTen(ketQua{"A": "PASS"}, moi), "\n"); !strings.Contains(d, "A: MƠ HỒ") {
			t.Errorf("trạng thái %q phải là MƠ HỒ, ra %q", moi["A"], d)
		}
	}
	if d := strings.Join(theoTen(ketQua{"A": ""}, ketQua{"A": ""}), "\n"); !strings.Contains(d, "A: MƠ HỒ") {
		t.Errorf("hai bản cùng rỗng không được coi là giống nhau, ra %q", d)
	}
}

func TestGiongNhauThiKhongBao(t *testing.T) {
	k := ketQua{"A": "PASS", "B": "FAIL"}
	if d := theoTen(k, k); len(d) != 0 {
		t.Errorf("hai bản giống nhau mà báo khác: %v", d)
	}
}

// Xanh thành đỏ là thứ cổng sinh ra để bắt: phải báo đúng một dòng "A: PASS → FAIL".
func TestXanhThanhDoBiBao(t *testing.T) {
	if d := theoTen(ketQua{"A": "PASS"}, ketQua{"A": "FAIL"}); len(d) != 1 || d[0] != "A: PASS → FAIL" {
		t.Errorf("muốn [A: PASS → FAIL], ra %v", d)
	}
}

// Trạng thái lạ ở phía bản NỀN cũng là MƠ HỒ: "ERROR → PASS" không được đọc thành một lần sửa xanh.
func TestTrangThaiLaPhiaNenLaMoHo(t *testing.T) {
	if d := strings.Join(theoTen(ketQua{"A": "ERROR"}, ketQua{"A": "PASS"}), "\n"); !strings.Contains(d, "A: MƠ HỒ") {
		t.Errorf("bản nền \"ERROR\" phải là MƠ HỒ, ra %q", d)
	}
}
