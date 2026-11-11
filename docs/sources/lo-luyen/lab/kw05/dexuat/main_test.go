package main

import (
	"strings"
	"testing"
)

func datLai() { phieu, soPhieu = map[string]phieuDaTao{}, 0 }

// Mỗi đề nghị dừng đúng ở cổng của nó; hai lần cùng khoá chỉ tạo một phiếu; cùng khoá khác nội dung thì từ chối.
func TestChuoiCongChanDungCho(t *testing.T) {
	datLai()
	muon := []string{"CHẠY: máy 03", "CHẶN ở tham số: may=", "CHẶN ở danh sách tool", "CHẶN ở tham số: \"tenant\"",
		"CHẶN ở quyền", "CHẶN ở luật nghiệp vụ", "CHẠY: tạo phiếu P-1", "CHẠY (phát lại)", "CHẶN ở đọc JSON",
		"CHẶN ở chống trùng: MƠ HỒ", // ca mơ hồ: cùng khoá, khác nội dung
		"CHẶN ở đọc JSON: MƠ HỒ"}    // ca mơ hồ: khoá JSON lặp
	if len(cacCa) != len(muon) {
		t.Fatalf("%d đề nghị, %d kỳ vọng", len(cacCa), len(muon))
	}
	for i, c := range cacCa {
		if got := xuLy(c.nh, c.raw); !strings.HasPrefix(got, muon[i]) {
			t.Errorf("đề nghị %d: muốn bắt đầu %q, ra %q", i+1, muon[i], got)
		}
	}
	if soPhieu != 1 {
		t.Errorf("muốn đúng 1 phiếu, có %d", soPhieu)
	}
}

// Đề nghị có hai tham số hỏng: báo cả hai, theo thứ tự tên, mọi lần như nhau.
func TestThamSoHongTatDinh(t *testing.T) {
	dau := xuLy(taiXe, cacCa[1].raw)
	if !strings.Contains(dau, `may="03; DROP TABLE dau" sai khuôn; ngay="hôm qua" sai khuôn`) {
		t.Fatalf("phải báo cả hai tham số hỏng theo thứ tự tên; ra %q", dau)
	}
	for i := 0; i < 50; i++ {
		if got := xuLy(taiXe, cacCa[1].raw); got != dau {
			t.Fatalf("lần %d ra khác: %q ≠ %q", i, got, dau)
		}
	}
}

func TestThieuThamSo(t *testing.T) {
	datLai()
	if got := xuLy(thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"300"}}`); got != "CHẶN ở tham số: thiếu tham số" || soPhieu != 0 {
		t.Errorf("thiếu khoá chống trùng phải bị chặn, không tạo phiếu; ra %q, %d phiếu", got, soPhieu)
	}
}

// Khoá chống trùng thuộc về người gọi (như sổ lệnh của EAIS): hai người cùng chọn khoá "k9" là hai việc khác nhau.
func TestKhoaTheoNguoiGoi(t *testing.T) {
	datLai()
	thuKho2 := nguoiHoi{"thủ kho 2", "cong-ty-A", map[string]bool{"tao_phieu": true}}
	raw := `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"300","khoa":"k9"}}`
	a, b := xuLy(thuKho, raw), xuLy(thuKho2, raw)
	if !strings.HasPrefix(a, "CHẠY: tạo phiếu P-1") || !strings.HasPrefix(b, "CHẠY: tạo phiếu P-2") {
		t.Errorf("hai người gọi cùng khoá phải ra hai phiếu; ra %q và %q", a, b)
	}
}

// Lược đồ đóng ở cấp ngoài: khoá lạ (kể cả "tenant") bị chặn, không bị nuốt im; khoá chỉ khác hoa thường là MƠ HỒ.
func TestCapNgoaiLuocDoDong(t *testing.T) {
	datLai()
	for raw, muon := range map[string]string{
		`{"tool":"lay_dau","tenant":"cong-ty-B","args":{"may":"03","ngay":"2026-11-05"}}`:            "CHẶN ở đọc JSON: khoá \"tenant\" ngoài lược đồ",
		`{"tool":"lay_dau","Tool":"tao_phieu_xuat","args":{"may":"05","lit":"300","khoa":"k5"}}`:     "CHẶN ở đọc JSON: MƠ HỒ",
		`{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"300","khoa":"k6"},"Args":{"lit":"900"}}`: "CHẶN ở đọc JSON: MƠ HỒ",
		`{"tool":"lay_dau","tenant":"b","Tool":"x","args":{"may":"03","ngay":"2026-11-05"}}`:         "CHẶN ở đọc JSON: MƠ HỒ: khoá \"Tool\"", // "Tool" đứng trước "tenant" theo thứ tự tên
	} {
		if got := xuLy(thuKho, raw); !strings.HasPrefix(got, muon) {
			t.Errorf("%s: muốn bắt đầu %q, ra %q", raw, muon, got)
		}
	}
	if soPhieu != 0 {
		t.Errorf("đề nghị bị chặn mà vẫn tạo %d phiếu", soPhieu)
	}
}

// Sổ chống trùng nằm trong tenant: người công ty B trùng tên, trùng khoá với người công ty A vẫn là việc khác,
// không được nhận lại phiếu của công ty A.
func TestKhoaTheoTenant(t *testing.T) {
	datLai()
	thuKhoB := nguoiHoi{"thủ kho", "cong-ty-B", map[string]bool{"tao_phieu": true}}
	raw := `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"300","khoa":"k8"}}`
	a, b := xuLy(thuKho, raw), xuLy(thuKhoB, raw)
	if !strings.HasPrefix(a, "CHẠY: tạo phiếu P-1") || !strings.HasPrefix(b, "CHẠY: tạo phiếu P-2") {
		t.Errorf("hai tenant cùng khoá phải ra hai phiếu; ra %q và %q", a, b)
	}
}

// Vân tay gồm cả máy: cùng khoá, cùng số lít mà khác máy thì không phải gửi lại.
func TestVanTayTheoMay(t *testing.T) {
	datLai()
	xuLy(thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"300","khoa":"k9"}}`)
	if got := xuLy(thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"07","lit":"300","khoa":"k9"}}`); !strings.HasPrefix(got, "CHẶN ở chống trùng: MƠ HỒ") {
		t.Errorf("cùng khoá khác máy phải là MƠ HỒ, ra %q", got)
	}
}

// Thứ tự như mã EAIS: sổ lệnh (C4b) trước luật nghiệp vụ (C5). Khoá đã dùng mà lần này vượt định mức thì báo ở chống trùng.
func TestSoLenhTruocLuat(t *testing.T) {
	datLai()
	xuLy(thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"380","khoa":"k10"}}`)
	if got := xuLy(thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"500","khoa":"k10"}}`); !strings.HasPrefix(got, "CHẶN ở chống trùng: MƠ HỒ") {
		t.Errorf("khoá đã dùng phải bị chặn ở chống trùng trước luật, ra %q", got)
	}
}
