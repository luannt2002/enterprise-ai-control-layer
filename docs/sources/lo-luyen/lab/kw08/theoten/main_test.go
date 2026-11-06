package main

import (
	"strings"
	"testing"
)

func TestTheoTenBatMatVaSkip(t *testing.T) {
	nen := ketQua{"A": "PASS", "B": "PASS"}
	moi := ketQua{"B": "SKIP", "C": "PASS"}
	got := strings.Join(theoTen(nen, moi), "\n")
	for _, can := range []string{"A: MẤT", "B: SKIP", "C: MỚI"} {
		if !strings.Contains(got, can) {
			t.Errorf("thiếu %q trong:\n%s", can, got)
		}
	}
}

func TestGiongNhauThiKhongBao(t *testing.T) {
	k := ketQua{"A": "PASS", "B": "FAIL"}
	if d := theoTen(k, k); len(d) != 0 {
		t.Errorf("hai bản giống nhau mà báo khác: %v", d)
	}
}
