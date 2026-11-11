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
		{luot{vang: "A", dapAn: "1", hang: []string{"B"}, traLoi: ""}, "TẦNG 1"}, // im vì không tìm thấy: không phải IM SAI
		{luot{vang: "A", dapAn: "400", hang: []string{"A"}, traLoi: "4000"}, "MƠ HỒ"},
		{luot{vang: "A", dapAn: "400", hang: []string{"A"}, traLoi: "1400"}, "MƠ HỒ"},                      // đáp án nằm giữa, không ở đầu chuỗi                      // ca mơ hồ: không tự xếp ĐÚNG hay TẦNG 3
		{luot{vang: "A", dapAn: "1", hang: []string{"B", "C", "A"}, traLoi: ""}, "TẦNG 2"},                 // im, nhưng đoạn đúng ở hạng k+1: không phải IM SAI
		{luot{vang: "A", dapAn: "1", hang: []string{"B", "C", "D", "E", "F", "A"}, traLoi: "9"}, "TẦNG 1"}, // hạng n+1: ngoài ứng viên
		{luot{vang: "A", dapAn: "1", hang: []string{"B", "C", "D", "E", "A"}, traLoi: "9"}, "TẦNG 2"},      // đúng hạng n: còn trong ứng viên, ngoài k
		{luot{vang: "A", dapAn: "1", hang: []string{"B", "A"}, traLoi: ""}, "IM SAI"},                      // hạng k: vẫn trong ngữ cảnh
		{luot{vang: "A", dapAn: "1", hang: []string{"B", "A"}, traLoi: "9"}, "TẦNG 3"},                     // hạng k: trong ngữ cảnh mà trả sai
	} {
		if got := phanLoai(c.l); !strings.HasPrefix(got, c.muon) {
			t.Errorf("phanLoai(%+v) = %q; muốn bắt đầu bằng %q", c.l, got, c.muon)
		}
	}
}
