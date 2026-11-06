package main

import (
	"strings"
	"testing"
)

func TestPhieuTotDat(t *testing.T) {
	if loi := kiem(mau["phiếu tốt"]); len(loi) != 0 {
		t.Errorf("phiếu tốt bị trả lại: %v", loi)
	}
}

func TestBatTenCongNghe(t *testing.T) {
	loi := strings.Join(kiem(mau["phiếu bắt đầu từ công nghệ"]), "; ")
	if !strings.Contains(loi, `"rag"`) || !strings.Contains(loi, `"agent"`) {
		t.Errorf("phiếu mở đầu bằng RAG, agent phải bị trả lại; ra %q", loi)
	}
}

func TestThieuPhanKhongCanAI(t *testing.T) {
	if !strings.Contains(strings.Join(kiem(mau["phiếu thiếu phần không cần AI"]), "; "), `thiếu mục "Phần không cần AI"`) {
		t.Error("phiếu không nói phần nào không cần AI mà không bị bắt")
	}
}

// Mục có mà ghi "chưa rõ" / "không có": báo MƠ HỒ (hỏi lại khách), không coi là đủ.
func TestMucChuaRoLaMoHo(t *testing.T) {
	if loi := strings.Join(kiem(mau["phiếu bắt đầu từ công nghệ"]), "; "); !strings.Contains(loi, `MƠ HỒ: mục "Sai thì mất gì" ghi "chưa rõ"`) {
		t.Errorf("\"Sai thì mất gì: chưa rõ\" phải bị báo mơ hồ; ra %q", loi)
	}
}
