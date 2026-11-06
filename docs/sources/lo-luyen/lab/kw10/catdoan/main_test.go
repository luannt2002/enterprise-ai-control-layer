package main

import (
	"strings"
	"testing"
)

// Cắt theo mục: dòng "máy đào | 400" phải nằm cùng đoạn với tiêu đề bảng và năm hiệu lực.
func TestCatTheoMucGiuBang(t *testing.T) {
	ds := catTheoMuc(taiLieu)
	if len(ds) != 2 {
		t.Fatalf("muốn 2 đoạn (QT-01, QT-02), ra %d", len(ds))
	}
	for _, can := range []string{"| máy đào | 400 |", "Lít tối đa mỗi lần đổ", "2026"} {
		if !strings.Contains(ds[0], can) {
			t.Errorf("đoạn QT-01 thiếu %q", can)
		}
	}
}
