package main

import (
	"strings"
	"testing"
)

func TestBriefTotDat(t *testing.T) {
	if loi := kiem(mau["brief tốt"]); len(loi) != 0 {
		t.Errorf("brief tốt bị trả lại: %v", loi)
	}
}

func TestXongKhiPhaiTruotDuoc(t *testing.T) {
	loi := strings.Join(kiem(mau["Xong khi mơ hồ"]), "; ")
	if !strings.Contains(loi, "không trượt được") {
		t.Errorf("\"Xong khi: làm cho chuẩn\" phải bị trả lại, ra %q", loi)
	}
}

func TestThieuMuc(t *testing.T) {
	if !strings.Contains(strings.Join(kiem(mau["thiếu Xong khi"]), "; "), "thiếu mục \"Xong khi\"") {
		t.Error("brief thiếu Xong khi mà không bị bắt")
	}
}

// Luật độ dài: thêm dòng vào brief tốt cho tới 16 dòng thì bị trả lại; đúng 15 dòng thì không bị trả vì độ dài.
func TestQuaDai(t *testing.T) {
	goc := strings.TrimSpace(mau["brief tốt"])
	them := func(n int) string {
		b := goc
		for i := len(strings.Split(goc, "\n")); i < n; i++ {
			b += "\n- ghi chú thêm"
		}
		return b
	}
	if loi := strings.Join(kiem(them(16)), "; "); !strings.Contains(loi, "dài 16 dòng") {
		t.Errorf("brief 16 dòng phải bị trả vì quá dài, ra %q", loi)
	}
	if loi := strings.Join(kiem(them(15)), "; "); strings.Contains(loi, "dài") {
		t.Errorf("brief 15 dòng không được bị trả vì độ dài, ra %q", loi)
	}
}

// "Xong khi" có số mà không phải ngưỡng: không cho qua, không bác thẳng, mà báo MƠ HỒ để người xem.
func TestXongKhiCoSoMaKhongPhaiNguongLaMoHo(t *testing.T) {
	b := strings.Replace(mau["brief tốt"], "Xong khi: `go test ./core/phieu -run TestGuiLai` xanh và đột biến bỏ khoá chống trùng làm test đỏ", "Xong khi: xong 2 việc", 1)
	if loi := strings.Join(kiem(b), "; "); !strings.Contains(loi, "MƠ HỒ") {
		t.Errorf("\"xong 2 việc\" phải bị báo mơ hồ; ra %q", loi)
	}
	b = strings.Replace(mau["brief tốt"], "Xong khi: `go test ./core/phieu -run TestGuiLai` xanh và đột biến bỏ khoá chống trùng làm test đỏ", "Xong khi: tỉ lệ trùng phiếu ≤ 0 trên 1000 lần gửi lại", 1)
	if loi := kiem(b); len(loi) != 0 {
		t.Errorf("ngưỡng \"≤ 0\" là trượt được, phải đạt; ra %v", loi)
	}
}

// Ca mơ hồ: hai dòng "Xong khi" thì báo MƠ HỒ, dù thứ tự hai dòng thế nào.
func TestHaiDongXongKhiLaMoHo(t *testing.T) {
	goc := strings.TrimSpace(mau["brief tốt"])
	for _, b := range []string{goc + "\nXong khi: làm cho chuẩn", "Xong khi: làm cho chuẩn\n" + goc} {
		if loi := strings.Join(kiem(b), "; "); !strings.Contains(loi, "MƠ HỒ: mục \"Xong khi\"") {
			t.Errorf("hai dòng Xong khi phải là MƠ HỒ, ra %q", loi)
		}
	}
}

// Luật "đủ 6 mục" giữ từng mục: bỏ một dòng mục nào khỏi brief tốt thì lỗi nêu đúng tên mục đó.
func TestThieuTungMuc(t *testing.T) {
	goc := strings.Split(strings.TrimSpace(mau["brief tốt"]), "\n")
	for _, m := range []string{"Bối cảnh", "Mục tiêu", "Xong khi", "Bằng chứng", "Đã biết", "Ràng buộc"} {
		var con []string
		for _, d := range goc {
			if !strings.HasPrefix(d, m+":") {
				con = append(con, d)
			}
		}
		if len(con) != len(goc)-1 {
			t.Fatalf("brief tốt phải có đúng một dòng %q", m)
		}
		if loi := strings.Join(kiem(strings.Join(con, "\n")), "; "); !strings.Contains(loi, "thiếu mục \""+m+"\"") {
			t.Errorf("bỏ mục %q mà không bị bắt, ra %q", m, loi)
		}
	}
}

// Ngưỡng dạng phần trăm cũng là trượt được: "Xong khi: tỉ lệ trùng dưới 1 %" phải đạt, không bị báo mơ hồ.
func TestNguongPhanTram(t *testing.T) {
	b := strings.Replace(mau["brief tốt"], "Xong khi: `go test ./core/phieu -run TestGuiLai` xanh và đột biến bỏ khoá chống trùng làm test đỏ", "Xong khi: tỉ lệ trùng phiếu dưới 1 % trên 1000 lần gửi lại", 1)
	if loi := kiem(b); len(loi) != 0 {
		t.Errorf("ngưỡng phần trăm là trượt được, phải đạt; ra %v", loi)
	}
}

// Mục nào ghi hai lần cũng là MƠ HỒ, không riêng "Xong khi".
func TestMucNaoHaiLanCungMoHo(t *testing.T) {
	b := strings.TrimSpace(mau["brief tốt"]) + "\nBối cảnh: ghi lại lần hai"
	if loi := strings.Join(kiem(b), "; "); !strings.Contains(loi, `MƠ HỒ: mục "Bối cảnh"`) {
		t.Errorf("hai dòng Bối cảnh phải là MƠ HỒ, ra %q", loi)
	}
}
