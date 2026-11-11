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
	if loi := strings.Join(kiem(mau["phiếu bắt đầu từ công nghệ"]), "; "); !strings.Contains(loi, `MƠ HỒ: mục "Phần không cần AI" ghi "không có"`) {
		t.Errorf("\"Phần không cần AI: không có\" phải bị báo mơ hồ; ra %q", loi)
	}
}

// Luật độ dài: phiếu 11 dòng bị trả lại; phiếu tốt (≤ 10 dòng) thì không bị trả vì độ dài.
func TestQuaDai(t *testing.T) {
	goc := strings.TrimSpace(mau["phiếu tốt"])
	b := goc
	for i := len(strings.Split(goc, "\n")); i < 11; i++ {
		b += "\nGhi chú thêm."
	}
	if loi := strings.Join(kiem(b), "; "); !strings.Contains(loi, "dài 11 dòng") {
		t.Errorf("phiếu 11 dòng phải bị trả vì quá dài, ra %q", loi)
	}
	if loi := strings.Join(kiem(goc), "; "); strings.Contains(loi, "dài") {
		t.Errorf("phiếu tốt không được bị trả vì độ dài, ra %q", loi)
	}
}

// Mục ghi hai lần (một dòng có nội dung, một dòng "chưa rõ") là MƠ HỒ, không lặng lẽ lấy dòng đầu.
func TestMucHaiLanLaMoHo(t *testing.T) {
	b := strings.TrimSpace(mau["phiếu tốt"]) + "\nSai thì mất gì: chưa rõ"
	if loi := strings.Join(kiem(b), "; "); !strings.Contains(loi, `MƠ HỒ: mục "Sai thì mất gì" ghi hơn một lần`) {
		t.Errorf("mục ghi hai lần phải là MƠ HỒ, ra %q", loi)
	}
}

// Biên độ dài: đúng 10 dòng không bị trả vì độ dài; mục bỏ trống là MƠ HỒ.
func TestBienMuoiDongVaMucTrong(t *testing.T) {
	goc := strings.TrimSpace(mau["phiếu tốt"])
	b := goc
	for i := len(strings.Split(goc, "\n")); i < 10; i++ {
		b += "\nGhi chú thêm."
	}
	if loi := strings.Join(kiem(b), "; "); strings.Contains(loi, "dài") {
		t.Errorf("phiếu đúng 10 dòng không được bị trả vì độ dài, ra %q", loi)
	}
	trong := strings.Replace(goc, "Sai thì mất gì: trả tiền dầu không có thật; mỗi tuần vài triệu", "Sai thì mất gì:", 1)
	if loi := strings.Join(kiem(trong), "; "); !strings.Contains(loi, `MƠ HỒ: mục "Sai thì mất gì" ghi ""`) {
		t.Errorf("mục bỏ trống phải là MƠ HỒ, ra %q", loi)
	}
}

// "Chưa rõ" viết hoa vẫn là MƠ HỒ; tên công nghệ dính dấu câu ("(RAG),") vẫn bị bắt.
func TestHoaThuongVaDauCau(t *testing.T) {
	b := strings.Replace(mau["phiếu tốt"], "Sai thì mất gì: trả tiền dầu không có thật; mỗi tuần vài triệu", "Sai thì mất gì: Chưa rõ", 1)
	if loi := strings.Join(kiem(b), "; "); !strings.Contains(loi, `MƠ HỒ: mục "Sai thì mất gì"`) {
		t.Errorf("\"Chưa rõ\" viết hoa phải là MƠ HỒ, ra %q", loi)
	}
	b = strings.Replace(mau["phiếu tốt"], "Không làm: dự báo tiêu hao, đọc ảnh đồng hồ", "Không làm: dựng (RAG), dự báo", 1)
	if loi := strings.Join(kiem(b), "; "); !strings.Contains(loi, `"rag"`) {
		t.Errorf("\"(RAG),\" phải bị bắt là tên công nghệ, ra %q", loi)
	}
}

// Dòng trống ở cuối không tính là dòng; mục nào ghi hai lần cũng là MƠ HỒ, không riêng "Sai thì mất gì".
func TestDongCuoiVaMucKhacHaiLan(t *testing.T) {
	goc := strings.TrimSpace(mau["phiếu tốt"])
	b := goc
	for i := len(strings.Split(goc, "\n")); i < 10; i++ {
		b += "\nGhi chú thêm."
	}
	if loi := strings.Join(kiem(b+"\n"), "; "); strings.Contains(loi, "dài") {
		t.Errorf("phiếu 10 dòng có xuống dòng ở cuối không được bị trả vì độ dài, ra %q", loi)
	}
	if loi := strings.Join(kiem(goc+"\nKhông làm: báo cáo tuần"), "; "); !strings.Contains(loi, `MƠ HỒ: mục "Không làm" ghi hơn một lần`) {
		t.Errorf("hai dòng Không làm phải là MƠ HỒ, ra %q", loi)
	}
}
