package main

import (
	"strings"
	"testing"
)

// Bảng chân trị: mỗi ô có một lượt.
func TestPhanLoai(t *testing.T) {
	for _, c := range []struct {
		l    luot
		muon string
	}{
		{luot{vang: "A", dapAn: "1", hang: []string{"A"}, traLoi: "1"}, "ĐÚNG"},
		{luot{vang: "A", dapAn: "1", hang: []string{"B", "C"}, traLoi: "9"}, "TẦNG 1"},
		{luot{vang: "A", dapAn: "1", hang: []string{"B", "C", "A"}, traLoi: "9"}, "TẦNG 2"},
		{luot{vang: "A", dapAn: "1", hang: []string{"A", "B"}, traLoi: "9"}, "TẦNG 3"},
		{luot{vang: "", hang: []string{"B"}, traLoi: ""}, "BIẾT IM"},
		{luot{vang: "", hang: []string{"B"}, traLoi: "9"}, "BỊA"},
		{luot{vang: "A", dapAn: "1", hang: []string{"A"}, traLoi: ""}, "IM SAI"},
	} {
		if got := phanLoai(c.l); !strings.HasPrefix(got, c.muon) {
			t.Errorf("phanLoai(%+v) = %q; muốn bắt đầu bằng %q", c.l, got, c.muon)
		}
	}
}
