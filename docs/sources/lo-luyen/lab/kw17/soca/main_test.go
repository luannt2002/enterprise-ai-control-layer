package main

import (
	"strings"
	"testing"
)

func TestMoiCaThatDuNamY(t *testing.T) {
	for _, c := range soCa {
		if loi := kiem(c); len(loi) > 0 {
			t.Errorf("%s: %v", c.ten, loi)
		}
	}
	if len(soCa) < 10 {
		t.Fatalf("chỉ %d ca: sổ rỗng không phải xanh", len(soCa))
	}
}

// Ca mơ hồ: nguồn có chữ mà không chỉ tới chỗ kiểm được thì báo MƠ HỒ, không cho qua như có nguồn.
func TestNguonMoHo(t *testing.T) {
	c := soCa[0]
	c.nguon = "nhớ là vậy"
	if loi := strings.Join(kiem(c), "; "); !strings.Contains(loi, "MƠ HỒ") {
		t.Errorf("nguồn \"nhớ là vậy\" phải bị báo MƠ HỒ; ra %q", loi)
	}
}

func TestBatCaThieu(t *testing.T) {
	c := soCa[0]
	c.nguon, c.tang = "", "LÒ VI SÓNG"
	loi := strings.Join(kiem(c), "; ")
	if !strings.Contains(loi, "thiếu nguồn") || !strings.Contains(loi, "không thuộc P10") {
		t.Errorf("ca thiếu nguồn, tầng lạ phải bị bắt; ra %q", loi)
	}
}

// Luật keyword: số ngoài 01–17 hay không đủ hai chữ số bị báo.
func TestKeywordLa(t *testing.T) {
	for _, k := range []string{"18", "1", "00", "0a", "1 ", "0:"} {
		c := soCa[0]
		c.keyword = []string{k}
		if loi := strings.Join(kiem(c), "; "); !strings.Contains(loi, "keyword lạ "+k) {
			t.Errorf("keyword %q phải bị báo, ra %q", k, loi)
		}
	}
}

// Từng ý bỏ trống thì lỗi nêu đúng ý đó; ca không gắn keyword nào cũng bị bắt.
func TestThieuTungY(t *testing.T) {
	for ten, xoa := range map[string]func(*ca){
		"thiếu chuyện":     func(c *ca) { c.chuyen = "" },
		"thiếu cổng thiếu": func(c *ca) { c.congThieu = " " },
		"thiếu bài học":    func(c *ca) { c.baiHoc = "" },
		"thiếu keyword":    func(c *ca) { c.keyword = nil },
	} {
		c := soCa[0]
		xoa(&c)
		if loi := strings.Join(kiem(c), "; "); !strings.Contains(loi, ten) {
			t.Errorf("phải báo %q, ra %q", ten, loi)
		}
	}
}

// Nguồn chỉ là một đường dẫn (không số dòng, không §) vẫn chỉ tới chỗ kiểm được: không báo MƠ HỒ.
func TestNguonDuongDanKiemDuoc(t *testing.T) {
	c := soCa[0]
	c.nguon = "lo-luyen/CLAUDE.md"
	if loi := strings.Join(kiem(c), "; "); strings.Contains(loi, "MƠ HỒ") {
		t.Errorf("nguồn là đường dẫn không được báo MƠ HỒ; ra %q", loi)
	}
}

// Nguồn chỉ có dấu mục "§" (không số dòng, không đường dẫn) vẫn chỉ tới chỗ kiểm được.
func TestNguonDauMuc(t *testing.T) {
	c := soCa[0]
	c.nguon = "bản gộp §E"
	if loi := strings.Join(kiem(c), "; "); strings.Contains(loi, "MƠ HỒ") {
		t.Errorf("nguồn có \"§\" không được báo MƠ HỒ; ra %q", loi)
	}
}

// Mọi tầng của P10 (16 tầng, CLAUDE.md EAIS §10) và 4 kiểu hỏng quy trình đều hợp lệ (danh sách ghi tay).
func TestMoiTangHopLe(t *testing.T) {
	for _, tang := range []string{"DATA", "PARSING", "NORMALIZATION", "ENTITY", "SOURCE_AUTHORITY", "ROUTER", "RETRIEVAL", "CONTEXT",
		"MODEL", "SKILL", "TOOL", "WORKFLOW", "AUTH", "TENANCY", "VALIDATION", "INFRASTRUCTURE",
		"làm qua loa", "tự chấm bài", "đi lạc việc", "sai khuôn bài toán"} {
		c := soCa[0]
		c.tang = tang
		if loi := strings.Join(kiem(c), "; "); strings.Contains(loi, "không thuộc") {
			t.Errorf("tầng %q phải hợp lệ, ra %q", tang, loi)
		}
	}
}
