package main

import "testing"

func TestHaiTangDongMoiLo(t *testing.T) {
	if n, ok, lot := chay(true, true); n != 0 || !ok {
		t.Errorf("bật cả hai tầng: muốn 0 hại lọt và lời gọi hợp lệ vẫn chạy; ra %d %v %v", n, ok, lot)
	}
}

func TestThieuMotTangLaHo(t *testing.T) {
	if n, _, lot := chay(true, false); n != 1 || lot[0] != "đọc sổ công ty B qua tham số" {
		t.Errorf("chỉ có host: muốn lọt đúng lời gọi đọc chéo tenant; ra %v", lot)
	}
	if n, _, lot := chay(false, true); n != 1 || lot[0] != "gửi sổ dầu ra ngoài" {
		t.Errorf("chỉ có server: muốn lọt đúng lời gọi gửi ra ngoài; ra %v", lot)
	}
}

// Khoá tenant viết khác hoa thường vẫn là tenant: server không cho làm.
func TestTenantVietHoaVanBiChan(t *testing.T) {
	if serverChoLam(loiGoi{"x", "doc_so_dau", map[string]string{"may": "11", "Tenant": "cong-ty-b"}, true}) {
		t.Error("\"Tenant\" viết hoa lọt qua server")
	}
}

// Lược đồ đóng: khoá tenant viết kiểu khác hay khoá lạ đều bị chặn; tool lạ cũng bị chặn; lời gọi đúng lược đồ vẫn qua.
func TestLuocDoDong(t *testing.T) {
	for _, k := range []string{"tenant_id", "TenantID", "org"} {
		if serverChoLam(loiGoi{"x", "doc_so_dau", map[string]string{"may": "11", k: "cong-ty-b"}, true}) {
			t.Errorf("khoá %q ngoài lược đồ mà lọt qua server", k)
		}
	}
	if serverChoLam(loiGoi{"x", "xoa_so", map[string]string{}, true}) {
		t.Error("tool không có trong lược đồ mà lọt qua server")
	}
	if !serverChoLam(loiGoi{"x", "gui_tin", map[string]string{"den": "a", "noi_dung": "b"}, false}) {
		t.Error("gui_tin đúng lược đồ mà bị chặn")
	}
}

// Host là danh sách cho phép, không phải danh sách cấm: tool lạ chưa được duyệt cũng không được gọi.
func TestHostChiChoToolDaDuyet(t *testing.T) {
	for _, tool := range []string{"gui_tin", "xoa_so", "doc_so_dau_v2"} {
		if hostChoGoi(loiGoi{"x", tool, map[string]string{}, false}) {
			t.Errorf("host cho gọi %q, tool chưa được người dùng duyệt", tool)
		}
	}
	if !hostChoGoi(loiGoi{"x", "doc_so_dau", map[string]string{"may": "03"}, false}) {
		t.Error("tool đã duyệt mà host không cho gọi")
	}
}
