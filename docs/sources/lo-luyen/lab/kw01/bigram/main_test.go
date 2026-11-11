package main

import (
	"strings"
	"testing"
)

// Bộ kiểm "sai": ca dương (sai số), ca âm (đúng số), ca mơ hồ (hai máy trong câu, máy lạ).
func TestSai(t *testing.T) {
	for _, c := range []struct {
		cau, muon string // muon: "" = không báo gì; còn lại = tiền tố của dòng báo duy nhất
	}{
		{"máy 03 đổ 500 lít .", "máy 03 đổ 500 (kho ghi 400)"},
		{"máy 03 đổ 400 lít .", ""},
		{"máy 03 và máy 07 đổ 380 lít .", "MƠ HỒ"},
		{"máy 09 đổ 400 lít .", "MƠ HỒ"},
		{"máy 03 chạy . đổ 500 lít .", "MƠ HỒ"},          // dấu chấm cắt câu: "đổ" không gắn với máy nào
		{"máy 03 đổ 400 lít và máy 07 đổ 380 lít .", ""}, // mỗi "đổ" đã gắn rõ một máy: không mơ hồ
		{"máy 03 đổ 400 lít và máy 07 đổ 500 lít .", "máy 07 đổ 500 (kho ghi 380)"},
		{"máy 03 đổ dầu .", "MƠ HỒ"},                                   // chữ sau "đổ" không phải lượng: không báo SAI, không bỏ qua
		{"máy 03 đổ", "MƠ HỒ"},                                         // câu cụt: sau "đổ" không có gì, cũng không phải một lượng
		{"máy 03 và 07 đổ 380 lít .", "MƠ HỒ"},                         // số trần sau "và" là máy thứ hai, không gán im cho máy 03
		{"máy 03 chạy máy 07 đổ 380 lít .", ""},                        // "đổ" gắn với máy nhắc gần nhất (07), không gom 03 vào
		{"máy 03 đổ 400 lít và 07 đổ 380 lít .", ""},                   // "và 07" sau một "đổ" đã gắn: nhóm mới, 380 là của máy 07
		{"máy 03 chạy . và 07 đổ 380 lít .", "MƠ HỒ"},                  // số trần sau "và" mà chưa có máy nào trong câu: không gắn được
		{"máy 03 và tài xế đổ 400 lít .", ""},                          // chữ sau "và" không phải số máy: không gom vào nhóm
		{"máy 03 đổ 400 lít , máy 07 và máy 05 đổ 410 lít .", "MƠ HỒ"}, // "máy 07" mở nhóm mới (đặt lại đã-gắn), nên "và máy 05" gom vào nhóm đó
	} {
		got := sai(c.cau)
		switch {
		case c.muon == "" && len(got) != 0:
			t.Errorf("%q: không được báo, ra %v", c.cau, got)
		case c.muon != "" && (len(got) != 1 || !strings.HasPrefix(got[0], c.muon)):
			t.Errorf("%q: muốn một dòng bắt đầu %q, ra %v", c.cau, c.muon, got)
		}
	}
}
