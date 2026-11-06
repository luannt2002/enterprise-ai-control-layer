package main

import (
	"strings"
	"testing"
)

// Ca dương: khoá không được còn lại sau khi che.
func TestCheKhoa(t *testing.T) {
	for in, bimat := range map[string]string{
		"api_key=gia-khong-that-0001":                    "gia-khong-that-0001",
		"Authorization: Bearer Ab12Cd34Ef56Gh78Ij90Kl12": "Ab12Cd34Ef56Gh78Ij90Kl12",
		"khoá Xy98Wv76Ut54Sr32Qp10On98 để test":          "Xy98Wv76Ut54Sr32Qp10On98",
		"PASSWORD: matkhau123":                           "matkhau123",
	} {
		if out := che(in); strings.Contains(out, bimat) {
			t.Errorf("che(%q) = %q: còn lộ %q", in, out, bimat)
		}
	}
}

// Ca âm: câu nghiệp vụ bình thường không bị che.
func TestKhongCheCauThuong(t *testing.T) {
	for _, s := range []string{"máy 03 đổ 380 lít, phiếu PD-22, quy định QT-01", "định mức 400 lít mỗi lần đổ"} {
		if out := che(s); out != s {
			t.Errorf("che(%q) = %q: che oan câu thường", s, out)
		}
	}
}
