package main

import (
	"strings"
	"testing"
)

// Câu hỏi số liệu không nói máy nào: hỏi lại (như EAIS thiếu khe), không trả "không có dữ liệu".
func TestThieuMayThiHoiLai(t *testing.T) {
	if r := hoi("tok-a", "Kho xuất bao nhiêu lít dầu?", "", modelCam(t)); !strings.Contains(r.traLoi, "máy nào") {
		t.Errorf("thiếu máy phải hỏi lại, ra %q", r.traLoi)
	}
}
