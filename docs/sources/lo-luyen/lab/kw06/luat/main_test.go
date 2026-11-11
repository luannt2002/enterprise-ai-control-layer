package main

import "testing"

// Luật phải: nhận câu rõ; KHÔNG đoán khi hai ý định cùng khớp hoặc không khớp gì.
func TestPhanLoai(t *testing.T) {
	for cau, want := range map[string]string{
		"Hôm qua máy 03 đổ bao nhiêu lít dầu?":                 soLieu,
		"Quy trình xin vượt định mức dầu thế nào?":             taiLieu,
		"Đội A tuần này đổ bao nhiêu, quy trình duyệt ra sao?": hoiLai, // hai ý định cùng khớp
		"Thời tiết mai thế nào?":                               hoiLai, // không khớp gì
		"Tổng dầu tuần này của đội A?":                         soLieu, // "Tổng" viết hoa vẫn khớp "tổng"
		"Máy 05 hôm qua đổ BAO NHIÊU lít?":                     soLieu, // chữ hoa giữa câu cũng không phân biệt
	} {
		if got := phanLoai(cau); got != want {
			t.Errorf("phanLoai(%q) = %s; muốn %s", cau, got, want)
		}
	}
}

// Hai lối không chắc phải tách được: hoà nhau (2 ý định khớp) và không nhận ra (0 ý định khớp).
func TestHaiLoiKhongChac(t *testing.T) {
	if k := khop("Đội A tuần này đổ bao nhiêu, quy trình duyệt ra sao?"); len(k) != 2 {
		t.Errorf("câu hai ý phải khớp 2 ý định, ra %v", k)
	}
	if k := khop("Thời tiết mai thế nào?"); len(k) != 0 {
		t.Errorf("câu ngoài phạm vi không được khớp ý định nào, ra %v", k)
	}
}

// Tên lối không chắc in ra đúng loại: câu không khớp gì là "không nhận ra", câu hai ý là "hoà" (đáp án ghi tay).
func TestTenLoiKhongChac(t *testing.T) {
	for cau, muon := range map[string]string{"Thời tiết mai thế nào?": "không nhận ra", "Đội A tuần này đổ bao nhiêu, quy trình duyệt ra sao?": "hoà"} {
		if got := loiKhongChac(cau); got != muon {
			t.Errorf("loiKhongChac(%q) = %q; muốn %q", cau, got, muon)
		}
	}
}
