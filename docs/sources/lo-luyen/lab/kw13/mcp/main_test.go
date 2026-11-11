package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func yc(method, params string) yeuCau {
	return yeuCau{JSONRPC: "2.0", ID: 1, Method: method, Params: json.RawMessage(params)}
}

const meta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}`

func TestPhienBanSaiBiTuChoi(t *testing.T) {
	for _, v := range []string{"2024-11-05", "2026-01-01", "2099-01-01", ""} { // cũ hơn, MỚI hơn, không ghi: đều không phải bản hỗ trợ
		if _, loi := xuLy(yc("tools/list", `{"_meta":{"io.modelcontextprotocol/protocolVersion":"`+v+`"}}`)); loi == nil {
			t.Errorf("phiên bản %q không hỗ trợ mà vẫn trả kết quả", v)
		}
	}
}

func TestThamSoMangTenantBiTuChoi(t *testing.T) {
	_, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"11","tuan":"nay","tenant":"cong-ty-b"}}`))
	if loi == nil || !strings.HasPrefix(loi.Message, "tham số không được mang tenant") {
		t.Errorf("tham số mang tenant phải bị từ chối và nói rõ là tenant, ra %v", loi)
	}
}

// Lược đồ đóng: tham số lạ (không phải tenant) cũng bị từ chối.
func TestThamSoLaBiTuChoi(t *testing.T) {
	_, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"03","tuan":"nay","ghi_chu":"x"}}`))
	if loi == nil || !strings.HasPrefix(loi.Message, "tham số lạ") {
		t.Errorf("tham số lạ phải bị từ chối, ra %v", loi)
	}
}

func TestChiThaySoCuaTenantServer(t *testing.T) {
	t.Setenv("LO_MCP_TENANT", "cong-ty-a")
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"11","tuan":"nay"}}`)); loi == nil {
		t.Error("server của công ty A trả được số máy 11 của công ty B")
	}
	if kq, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"03","tuan":"nay"}}`)); loi != nil || kq == nil {
		t.Errorf("số của chính tenant A phải đọc được: %v", loi)
	}
}

// Lỗi đọc tham số phải ra đúng loại lỗi, không bị nuốt rồi báo sai loại.
func TestThamSoHongBaoDungLoai(t *testing.T) {
	if _, loi := xuLy(yc("tools/list", `[1,2]`)); loi == nil || !strings.HasPrefix(loi.Message, "Invalid params") {
		t.Errorf("params là mảng phải ra Invalid params, ra %v", loi)
	}
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":3,"tuan":"nay"}}`)); loi == nil || !strings.Contains(loi.Message, "chuỗi") {
		t.Errorf("may là số phải bị báo sai kiểu, ra %v", loi)
	}
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"03","tuan":"nay","Tenant":"cong-ty-b"}}`)); loi == nil || !strings.Contains(loi.Message, "tenant") {
		t.Errorf("khoá Tenant viết hoa cũng phải bị từ chối, ra %v", loi)
	}
}

// Ca mơ hồ: máy "3" có thể là "03"; server không tự thêm số 0.
func TestMayMotChuSoLaMoHo(t *testing.T) {
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"3","tuan":"nay"}}`)); loi == nil || !strings.HasPrefix(loi.Message, "MƠ HỒ") {
		t.Errorf("máy \"3\" phải là MƠ HỒ, ra %v", loi)
	}
}

func TestPhuongThucLa(t *testing.T) {
	if _, loi := xuLy(yc("tools/xoa", `{`+meta+`}`)); loi == nil || loi.Code != -32601 {
		t.Errorf("phương thức lạ phải ra -32601, ra %v", loi)
	}
}

// Tên tool phải có trong tools/list; tool lạ báo đúng tên, không chạy nhầm doc_so_dau.
func TestToolLaBiTuChoi(t *testing.T) {
	_, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"xoa_so_dau","arguments":{"may":"03","tuan":"nay"}}`))
	if loi == nil || loi.Message != "tool không có: xoa_so_dau" {
		t.Errorf("tool lạ phải bị từ chối kèm tên, ra %v", loi)
	}
}

// Server cấu hình cho công ty B (khác mặc định A): thấy đúng sổ của B, không thấy sổ của A.
// Đọc đúng giá trị trả về, không chỉ "có kết quả": tuần "truoc" của máy 03 là 1100, không phải 1240 của tuần "nay".
func TestServerTenantBVaGiaTri(t *testing.T) {
	t.Setenv("LO_MCP_TENANT", "cong-ty-b")
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"03","tuan":"nay"}}`)); loi == nil {
		t.Error("server của công ty B trả được số máy 03 của công ty A")
	}
	kq, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"11","tuan":"nay"}}`))
	if b, _ := json.Marshal(kq); loi != nil || !strings.Contains(string(b), `"900 lít"`) {
		t.Errorf("server của B phải trả \"900 lít\" cho máy 11, ra %s, %v", b, loi)
	}
	t.Setenv("LO_MCP_TENANT", "cong-ty-a")
	kq, _ = xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"03","tuan":"truoc"}}`))
	if b, _ := json.Marshal(kq); !strings.Contains(string(b), `"1100 lít"`) {
		t.Errorf("máy 03 tuần trước phải là \"1100 lít\", ra %s", b)
	}
}

// Không đặt LO_MCP_TENANT thì server chạy với tenant mặc định cong-ty-a (đầu ra TN1 dựa vào điều này).
func TestTenantMacDinh(t *testing.T) {
	t.Setenv("LO_MCP_TENANT", "")
	if got := tenantServer(); got != "cong-ty-a" {
		t.Errorf("muốn cong-ty-a, ra %q", got)
	}
}
