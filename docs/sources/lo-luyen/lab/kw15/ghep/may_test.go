package main

import (
	"strings"
	"testing"
)

// Đọc nguyên mã máy: "máy 031" không phải "máy 03"; câu nhắc hai máy thì hỏi lại, không tự chọn một máy.
func TestMaMayNguyenVaHaiMay(t *testing.T) {
	if r := hoi("tok-a", "Máy 031 xuất bao nhiêu lít dầu?", "", modelCam(t)); r.traLoi != "không có dữ liệu" {
		t.Errorf("máy 031 không có trong sổ mà ra %q", r.traLoi)
	}
	if r := hoi("tok-a", "Máy 03 và máy 05 xuất bao nhiêu lít dầu?", "", modelCam(t)); !strings.Contains(r.traLoi, "nhiều máy") {
		t.Errorf("hai máy phải hỏi lại, ra %q", r.traLoi)
	}
}

// S9 chỉ lấy ĐOẠN TÀI LIỆU làm bằng chứng, không lấy câu hỏi: số người hỏi tự đưa vào ("4100") mà model nhắc lại vẫn bị chặn.
func TestS9KhongLayCauHoiLamBangChung(t *testing.T) {
	r := hoi("tok-a", "Quy trình đổ dầu máy phát 4100 lít thế nào?", "", func(string) string { return "Tắt máy, đổ khoảng 4100 lít." })
	if !strings.HasPrefix(r.traLoi, "S9 chặn") {
		t.Errorf("4100 chỉ có trong câu hỏi, không có trong đoạn: S9 phải chặn; ra %q", r.traLoi)
	}
}
