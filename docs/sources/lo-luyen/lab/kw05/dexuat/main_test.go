package main

import (
	"strings"
	"testing"
)

func datLai() { phieu, soPhieu = map[string]string{}, 0 }

// Mỗi đề nghị dừng đúng ở cổng của nó; hai lần cùng khoá chỉ tạo một phiếu.
func TestChuoiCongChanDungCho(t *testing.T) {
	datLai()
	muon := []string{"CHẠY: máy 03", "CHẶN ở tham số: may=", "CHẶN ở danh sách tool", "CHẶN ở tham số: \"tenant\"",
		"CHẶN ở quyền", "CHẶN ở luật nghiệp vụ", "CHẠY: tạo phiếu P-1", "CHẠY (phát lại)", "CHẶN ở đọc JSON"}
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
