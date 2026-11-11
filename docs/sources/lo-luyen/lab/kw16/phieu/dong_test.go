package main

import (
	"strings"
	"testing"
)

// Bốn mục ghi tay (không lấy danh sách của mã làm đáp án): bỏ một mục thì ra ĐÚNG một lỗi "thiếu mục".
func TestThieuTungMucDungMotLoi(t *testing.T) {
	for _, m := range []string{"Việc của khách", "Sai thì mất gì", "Phần không cần AI", "Không làm"} {
		var giu []string
		for _, d := range strings.Split(mau["phiếu tốt"], "\n") {
			if !strings.HasPrefix(d, m+":") {
				giu = append(giu, d)
			}
		}
		if loi := kiem(strings.Join(giu, "\n")); len(loi) != 1 || loi[0] != "thiếu mục \""+m+"\"" {
			t.Errorf("bỏ mục %q: muốn đúng một lỗi thiếu mục, ra %q", m, loi)
		}
	}
}

// Mục ghi hai lần mà lần đầu bỏ trống: chỉ báo "ghi hơn một lần", không xét tiếp nội dung của lần nào.
func TestMucHaiLanChiMotLoi(t *testing.T) {
	if loi := kiem(strings.Replace(mau["phiếu tốt"], "Không làm:", "Không làm:\nKhông làm:", 1)); len(loi) != 1 || !strings.Contains(loi[0], "ghi hơn một lần") {
		t.Errorf("muốn đúng một lỗi \"ghi hơn một lần\", ra %q", loi)
	}
}

// Đủ 12 từ của danh sách đóng ở tệp 16 (ghi tay), mỗi từ đều bị bắt.
func TestMoiTenCongNgheDeuBiBat(t *testing.T) {
	for _, w := range strings.Fields("rag agent mcp vector embedding llm jev chatbot prompt rerank kafka redis") {
		p := strings.Replace(mau["phiếu tốt"], "phiếu kho\"", "phiếu kho bằng "+strings.ToUpper(w)+"\"", 1)
		if loi := strings.Join(kiem(p), "; "); !strings.Contains(loi, `"`+w+`"`) {
			t.Errorf("tên công nghệ %q lọt lint: %q", w, loi)
		}
	}
}

// "chưa rõ" / "không có" kèm dấu câu hay viết hoa vẫn là MƠ HỒ, ở MỌI mục (đáp án ghi tay).
func TestChuaRoCoDauCauMoiMuc(t *testing.T) {
	dong := strings.Split(mau["phiếu tốt"], "\n")
	for i, m := range []string{"Việc của khách", "Sai thì mất gì", "Phần không cần AI", "Không làm"} {
		for _, v := range []string{"chưa rõ.", "Chưa rõ!", "không có."} {
			d := append([]string(nil), dong...)
			d[i] = m + ": " + v
			if loi := strings.Join(kiem(strings.Join(d, "\n")), "; "); !strings.Contains(loi, `MƠ HỒ: mục "`+m+`"`) {
				t.Errorf("mục %q ghi %q phải là MƠ HỒ, ra %q", m, v, loi)
			}
		}
	}
}
