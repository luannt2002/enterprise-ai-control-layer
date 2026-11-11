package main

import (
	"strings"
	"testing"
)

// Keyword đúng HAI chữ số trong 01–17: "123", "x01", "011" bị báo; biên "01", "17" thì qua.
func TestKeywordNeoHaiDau(t *testing.T) {
	for k, muonBao := range map[string]bool{"123": true, "x01": true, "011": true, "01": false, "17": false} {
		c := soCa[0]
		c.keyword = []string{k}
		if bao := strings.Contains(strings.Join(kiem(c), "; "), "keyword lạ "+k); bao != muonBao {
			t.Errorf("keyword %q: muốn báo=%v, ra %v", k, muonBao, bao)
		}
	}
}

// Nguồn chỉ có dấu cách là THIẾU nguồn: đúng một lỗi, không báo thêm MƠ HỒ về một nguồn rỗng.
func TestNguonChiDauCach(t *testing.T) {
	c := soCa[0]
	c.nguon = "   "
	if loi := kiem(c); len(loi) != 1 || loi[0] != "thiếu nguồn" {
		t.Errorf("muốn đúng [thiếu nguồn], ra %q", loi)
	}
}

// Kiểm MỌI keyword của ca, không riêng keyword đầu: ["08", "99"] phải báo "99".
func TestMoiKeywordDeuDuocKiem(t *testing.T) {
	c := soCa[0]
	c.keyword = []string{"08", "99"}
	if loi := strings.Join(kiem(c), "; "); !strings.Contains(loi, "keyword lạ 99") {
		t.Errorf("keyword thứ hai lạ phải bị báo, ra %q", loi)
	}
}

// Nguồn có MỘT chữ số ("TN2", "dòng 5") đã chỉ tới chỗ kiểm được: không báo MƠ HỒ.
func TestNguonMotChuSo(t *testing.T) {
	for _, n := range []string{"keyword 17 TN2", "sổ luật dòng 5"} {
		c := soCa[0]
		c.nguon = n
		if loi := strings.Join(kiem(c), "; "); strings.Contains(loi, "MƠ HỒ") {
			t.Errorf("nguồn %q bị báo MƠ HỒ oan: %q", n, loi)
		}
	}
}
