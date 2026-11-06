package main

import (
	"strings"
	"testing"
)

func modelCam(t *testing.T) func(string) string {
	return func(string) string { t.Fatal("đường này không được gọi model"); return "" }
}

func TestSoLieuKhongGoiModel(t *testing.T) {
	r := hoi("tok-a", "Máy 03 xuất bao nhiêu lít dầu?", "", modelCam(t))
	if r.duong != "SỐ LIỆU" || r.goiModel != 0 || !strings.Contains(r.traLoi, "3850") {
		t.Errorf("muốn SỐ LIỆU, 0 model, có 3850; ra %+v", r)
	}
}

func TestTenantTuTokenKhongTuThan(t *testing.T) {
	r := hoi("tok-b", "Máy 03 xuất bao nhiêu lít dầu?", "a", modelCam(t))
	if strings.Contains(r.traLoi, "3850") || !strings.Contains(r.traLoi, "120") {
		t.Errorf("tenant B đọc được số của tenant A qua thân yêu cầu: %q", r.traLoi)
	}
}

func TestQuyenKiemNgoaiModel(t *testing.T) {
	if r := hoi("tok-lai", "Máy 03 xuất bao nhiêu lít dầu?", "", modelCam(t)); r.duong != "TỪ CHỐI" {
		t.Errorf("lái xe không có metrics.read mà vẫn qua: %+v", r)
	}
}

func TestS9ChanSoBia(t *testing.T) {
	r := hoi("tok-a", "Quy trình đổ dầu máy phát thế nào?", "", modelBia)
	if r.goiModel != 1 || !strings.HasPrefix(r.traLoi, "S9 chặn") || strings.Contains(r.traLoi, "lít.") {
		t.Errorf("số bịa 4100 phải bị S9 chặn, ra %+v", r)
	}
}

func TestBietImKhongGoiModel(t *testing.T) {
	r := hoi("tok-a", "Quy trình bảo dưỡng cần cẩu thế nào?", "", modelCam(t))
	if r.goiModel != 0 || r.traLoi != "tài liệu không có nội dung này" {
		t.Errorf("không có đoạn đủ ý thì phải im, không gọi model; ra %+v", r)
	}
}
