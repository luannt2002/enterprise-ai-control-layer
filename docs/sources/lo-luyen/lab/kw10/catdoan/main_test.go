package main

import (
	"strings"
	"testing"
)

// Cắt theo mục: dòng "máy đào | 400" phải nằm cùng đoạn với tiêu đề bảng và năm hiệu lực.
func TestCatTheoMucGiuBang(t *testing.T) {
	ds := catTheoMuc(taiLieu)
	if len(ds) != 2 {
		t.Fatalf("muốn 2 đoạn (QT-01, QT-02), ra %d", len(ds))
	}
	for _, can := range []string{"| máy đào | 400 |", "Lít tối đa mỗi lần đổ", "2026"} {
		if !strings.Contains(ds[0], can) {
			t.Errorf("đoạn QT-01 thiếu %q", can)
		}
	}
}

// Ca âm: cắt cố định 80 ký tự thì không đoạn nào giữ đủ dòng bảng, tiêu đề cột, năm và mã văn bản.
func TestCatCoDinhMatNguCanh(t *testing.T) {
	for _, d := range catCoDinh(taiLieu, 80) {
		du := true
		for _, x := range can {
			du = du && strings.Contains(strings.ToLower(d), x)
		}
		if du {
			t.Errorf("đoạn cắt cố định giữ đủ ngữ cảnh, bài không còn cho thấy gì: %q", d)
		}
	}
}

// Ca mơ hồ: tài liệu không có tiêu đề "# ", hay tiêu đề thiếu dấu cách, thì báo MƠ HỒ; tài liệu mẫu thì không.
func TestMucMoHo(t *testing.T) {
	for _, s := range []string{"Áp dụng cho mọi công trường.\n| máy đào | 400 |", "#QT-01 Định mức dầu\n| máy đào | 400 |"} {
		if m := moHoMuc(s); !strings.HasPrefix(m, "MƠ HỒ") {
			t.Errorf("%q phải là MƠ HỒ, ra %q", s, m)
		}
	}
	if m := moHoMuc(taiLieu); m != "" {
		t.Errorf("tài liệu mẫu có tiêu đề chuẩn, ra %q", m)
	}
	// có tiêu đề chuẩn mà xen một dòng "#QT-02": chỉ nhánh "thiếu dấu cách" bắt được
	if m := moHoMuc("# QT-01 Định mức dầu\n| máy đào | 400 |\n#QT-02 Quy trình"); !strings.Contains(m, "thiếu dấu cách") {
		t.Errorf("dòng \"#QT-02\" phải bị báo thiếu dấu cách, ra %q", m)
	}
}

// Cắt trước MỌI dòng tiêu đề, kể cả khi mục trước chỉ có đúng dòng tiêu đề của nó. Đáp án ghi tay.
func TestCatCaMucChiCoTieuDe(t *testing.T) {
	if ds := catTheoMuc("# A\n# B\nb"); len(ds) != 2 || ds[0] != "# A" || ds[1] != "# B\nb" {
		t.Errorf("muốn [\"# A\" \"# B\\nb\"], ra %q", ds)
	}
}
