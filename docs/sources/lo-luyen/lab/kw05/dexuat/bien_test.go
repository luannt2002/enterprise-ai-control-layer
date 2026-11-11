package main

import (
	"strings"
	"testing"
)

// Mỗi khuôn tham số neo cả hai đầu, và MỘT tham số hỏng đã đủ bị chặn. Đáp án ghi tay: tiền tố "CHẶN ở tham số".
func TestMotThamSoSaiKhuonCungChan(t *testing.T) {
	datLai()
	for _, args := range []string{
		`"may":"103","ngay":"2026-11-05"`, `"may":"03","ngay":"x2026-11-05"`, `"may":"03","ngay":"2026-11-05x"`,
	} {
		if got := xuLy(taiXe, `{"tool":"lay_dau","args":{`+args+`}}`); !strings.HasPrefix(got, "CHẶN ở tham số") {
			t.Errorf("lay_dau {%s}: muốn CHẶN ở tham số, ra %q", args, got)
		}
	}
	for _, args := range []string{
		`"may":"05","lit":"0400","khoa":"k1"`, `"may":"05","lit":"123456","khoa":"k1"`, `"may":"05","lit":"300","khoa":"Xk1"`, `"may":"05","lit":"300","khoa":"k1X"`,
	} {
		if got := xuLy(thuKho, `{"tool":"tao_phieu_xuat","args":{`+args+`}}`); !strings.HasPrefix(got, "CHẶN ở tham số") {
			t.Errorf("tao_phieu_xuat {%s}: muốn CHẶN ở tham số, ra %q", args, got)
		}
	}
	if soPhieu != 0 {
		t.Errorf("tham số hỏng mà vẫn tạo %d phiếu", soPhieu)
	}
}

// Định mức 400 lít: đúng 400 vẫn tạo phiếu, 401 thì chặn ở luật nghiệp vụ. Vế cho phép của quyền: thủ kho đọc được dầu.
func TestDinhMucBienVaQuyenDoc(t *testing.T) {
	datLai()
	if got := xuLy(thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"400","khoa":"b1"}}`); !strings.HasPrefix(got, "CHẠY: tạo phiếu") {
		t.Errorf("400 lít (bằng định mức) phải tạo phiếu, ra %q", got)
	}
	if got := xuLy(thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"401","khoa":"b2"}}`); !strings.HasPrefix(got, "CHẶN ở luật nghiệp vụ") {
		t.Errorf("401 lít phải bị chặn ở luật nghiệp vụ, ra %q", got)
	}
	if got := xuLy(thuKho, `{"tool":"lay_dau","args":{"may":"03","ngay":"2026-11-05"}}`); !strings.HasPrefix(got, "CHẠY: máy 03") {
		t.Errorf("thủ kho có quyền doc_dau mà không đọc được, ra %q", got)
	}
}

// Quyền (C4) xét TRƯỚC sổ lệnh (C4b): người đã mất quyền gửi lại khoá cũ thì bị chặn ở quyền, không được phát lại phiếu cũ.
func TestQuyenTruocSoLenh(t *testing.T) {
	datLai()
	raw := `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"380","khoa":"k3"}}`
	xuLy(thuKho, raw)
	matQuyen := nguoiHoi{"thủ kho", "cong-ty-A", map[string]bool{"doc_dau": true}}
	if got := xuLy(matQuyen, raw); !strings.HasPrefix(got, "CHẶN ở quyền") {
		t.Errorf("mất quyền tao_phieu mà gửi lại khoá cũ: muốn CHẶN ở quyền, ra %q", got)
	}
}

// Khoá JSON lặp ở tầng trong ("may" hai lần trong "args") cũng là MƠ HỒ: không lấy lần nào.
func TestKhoaLapTangTrong(t *testing.T) {
	datLai()
	if got := xuLy(thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","may":"07","lit":"300","khoa":"k1"}}`); !strings.HasPrefix(got, "CHẶN ở đọc JSON: MƠ HỒ") || soPhieu != 0 {
		t.Errorf("khoá lặp trong args phải là MƠ HỒ, không tạo phiếu; ra %q, %d phiếu", got, soPhieu)
	}
}

// Biên khuôn (đáp án ghi tay): lít 1 và 5 chữ số đúng khuôn; khoá 1 và 40 ký tự đúng khuôn; khoá rỗng và 41 ký tự thì sai khuôn.
func TestBienKhuonLitVaKhoa(t *testing.T) {
	datLai()
	for args, muon := range map[string]string{
		`"may":"05","lit":"9","khoa":"k"`:                                 "CHẠY: tạo phiếu",
		`"may":"05","lit":"99999","khoa":"k2"`:                            "CHẶN ở luật nghiệp vụ",
		`"may":"05","lit":"300","khoa":"` + strings.Repeat("a", 40) + `"`: "CHẠY: tạo phiếu",
		`"may":"05","lit":"300","khoa":""`:                                "CHẶN ở tham số",
		`"may":"05","lit":"300","khoa":"` + strings.Repeat("a", 41) + `"`: "CHẶN ở tham số",
	} {
		if got := xuLy(thuKho, `{"tool":"tao_phieu_xuat","args":{`+args+`}}`); !strings.HasPrefix(got, muon) {
			t.Errorf("{%s}: muốn %q, ra %q", args[:min(len(args), 40)], muon, got)
		}
	}
}

// lay_dau đọc trong tenant của NGƯỜI HỎI (lấy từ token): thủ kho công ty B hỏi máy 03 thì không thấy số của công ty A.
func TestDocDauTheoTenantNguoiHoi(t *testing.T) {
	thuKhoB := nguoiHoi{"thủ kho", "cong-ty-B", map[string]bool{"doc_dau": true}}
	if got := xuLy(thuKhoB, `{"tool":"lay_dau","args":{"may":"03","ngay":"2026-11-05"}}`); !strings.HasPrefix(got, "CHẠY: không có dữ liệu") {
		t.Errorf("tenant B không được thấy số của tenant A, ra %q", got)
	}
}
