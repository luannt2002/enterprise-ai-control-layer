package main

import (
	"strings"
	"testing"
)

// Kiểu của TỪNG tham số đều được kiểm: tuan là số cũng bị báo "phải là chuỗi", như may.
func TestTuanSaiKieu(t *testing.T) {
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"03","tuan":3}}`)); loi == nil || !strings.Contains(loi.Message, "chuỗi") {
		t.Errorf("tuan là số phải bị báo sai kiểu, ra %v", loi)
	}
}

// Không có params: không phải lỗi đọc params, mà là thiếu phiên bản. Params là "1" (JSON hợp lệ mà không phải object): Invalid params.
func TestParamsRongVaParamsMotKyTu(t *testing.T) {
	if _, loi := xuLy(yc("tools/list", "")); loi == nil || !strings.HasPrefix(loi.Message, "UnsupportedProtocolVersionError") {
		t.Errorf("không có params phải báo phiên bản, ra %v", loi)
	}
	if _, loi := xuLy(yc("tools/list", "1")); loi == nil || !strings.HasPrefix(loi.Message, "Invalid params") {
		t.Errorf("params \"1\" phải ra Invalid params, ra %v", loi)
	}
}

// Phiên bản kiểm trên MỌI phương thức, không riêng tools/list; máy một chữ số nào cũng MƠ HỒ, không riêng "3".
func TestPhienBanTrenToolsCallVaMayMotChuSo(t *testing.T) {
	cu := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2024-11-05"}`
	if _, loi := xuLy(yc("tools/call", `{`+cu+`,"name":"doc_so_dau","arguments":{"may":"03","tuan":"nay"}}`)); loi == nil || !strings.HasPrefix(loi.Message, "UnsupportedProtocolVersionError") {
		t.Errorf("tools/call với phiên bản cũ phải bị từ chối, ra %v", loi)
	}
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"7","tuan":"nay"}}`)); loi == nil || !strings.HasPrefix(loi.Message, "MƠ HỒ") {
		t.Errorf("máy \"7\" phải là MƠ HỒ, ra %v", loi)
	}
}

// Tool lạ là MỌI tên khác "doc_so_dau", kể cả tên chỉ thêm hậu tố; khoá tenant đứng sau một khoá lạ thì thông báo vẫn nói rõ là tenant.
func TestToolHauToVaTenantSauKhoaLa(t *testing.T) {
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau_v2","arguments":{"may":"03","tuan":"nay"}}`)); loi == nil || !strings.Contains(loi.Message, "tool không có") {
		t.Errorf("tool doc_so_dau_v2 phải bị từ chối, ra %v", loi)
	}
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"abc":"x","may":"03","tuan":"nay","tenant":"cong-ty-b"}}`)); loi == nil || !strings.HasPrefix(loi.Message, "tham số không được mang tenant") {
		t.Errorf("có khoá tenant thì thông báo phải nói rõ tenant, ra %v", loi)
	}
}

// Lược đồ đóng xét MỌI khoá, kể cả khoá lạ xếp sau "may", "tuan" theo thứ tự chữ.
func TestKhoaLaXepSau(t *testing.T) {
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"03","tuan":"nay","zz":"x"}}`)); loi == nil || loi.Message != "tham số lạ: zz" {
		t.Errorf("khoá zz phải bị báo tham số lạ, ra %v", loi)
	}
}

// Tên tool so nguyên văn: "DOC_SO_DAU", " doc_so_dau" không có trong tools/list nên bị từ chối.
// Phiên bản kiểm TRƯỚC tên phương thức: client cũ gọi phương thức lạ vẫn nhận lỗi phiên bản, không phải -32601.
func TestTenToolNguyenVanVaPhienBanTruoc(t *testing.T) {
	for _, ten := range []string{"DOC_SO_DAU", " doc_so_dau"} {
		if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"`+ten+`","arguments":{"may":"03","tuan":"nay"}}`)); loi == nil || !strings.Contains(loi.Message, "tool không có") {
			t.Errorf("tool %q phải bị từ chối, ra %v", ten, loi)
		}
	}
	if _, loi := xuLy(yc("x/la", `{}`)); loi == nil || !strings.HasPrefix(loi.Message, "UnsupportedProtocolVersionError") {
		t.Errorf("client không ghi phiên bản gọi phương thức lạ: muốn lỗi phiên bản trước, ra %v", loi)
	}
}
