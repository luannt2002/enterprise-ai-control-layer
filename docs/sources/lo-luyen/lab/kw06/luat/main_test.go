package main

import "testing"

// Luật phải: nhận câu rõ; KHÔNG đoán khi hai ý định cùng khớp hoặc không khớp gì.
func TestPhanLoai(t *testing.T) {
	for cau, want := range map[string]string{
		"Hôm qua máy 03 đổ bao nhiêu lít dầu?":                 soLieu,
		"Quy trình xin vượt định mức dầu thế nào?":             taiLieu,
		"Đội A tuần này đổ bao nhiêu, quy trình duyệt ra sao?": hoiLai, // hai ý định cùng khớp
		"Thời tiết mai thế nào?":                               hoiLai, // không khớp gì
	} {
		if got := phanLoai(cau); got != want {
			t.Errorf("phanLoai(%q) = %s; muốn %s", cau, got, want)
		}
	}
}
