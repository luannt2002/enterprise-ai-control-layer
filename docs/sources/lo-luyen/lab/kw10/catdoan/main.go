// Cắt đoạn theo độ dài cố định đấu với cắt theo mục (giữ nguyên bảng cùng tiêu đề).
// Cắt sai thì đoạn trúng tìm kiếm thiếu tiêu đề bảng và năm hiệu lực; không bước nào sau đó cứu được.
package main

import (
	"fmt"
	"strings"
)

const taiLieu = `# QT-01 Định mức dầu, hiệu lực từ 01/01/2026
Áp dụng cho mọi công trường của công ty.
| Loại máy | Lít tối đa mỗi lần đổ |
| máy đào | 400 |
| xe tải | 250 |
Vượt mức phải có phó giám đốc duyệt bằng văn bản.
# QT-02 Quy trình xin vượt định mức
Đội trưởng gửi phiếu, nêu lý do và số lít cần thêm.
Phó giám đốc duyệt trong 24 giờ.`

// catCoDinh: mỗi đoạn n ký tự, không nhìn cấu trúc.
func catCoDinh(s string, n int) []string {
	r := []rune(s)
	var out []string
	for i := 0; i < len(r); i += n {
		out = append(out, string(r[i:min(i+n, len(r))]))
	}
	return out
}

// catTheoMuc: cắt ngay trước mỗi dòng tiêu đề "# ", nên bảng đi cùng tiêu đề và năm hiệu lực của nó.
func catTheoMuc(s string) []string {
	var out []string
	var cur []string
	for _, dong := range strings.Split(s, "\n") {
		if strings.HasPrefix(dong, "# ") && len(cur) > 0 {
			out = append(out, strings.Join(cur, "\n"))
			cur = nil
		}
		cur = append(cur, dong)
	}
	return append(out, strings.Join(cur, "\n"))
}

// moHoMuc: không có dòng "# " nào, hay có dòng "#" thiếu dấu cách, thì không cắt theo mục được: báo MƠ HỒ để người xem,
// không tự đoán chỗ cắt (rơi về cắt cố định là âm thầm làm mất bảng).
func moHoMuc(s string) string {
	co := false
	for _, dong := range strings.Split(s, "\n") {
		switch {
		case strings.HasPrefix(dong, "# "):
			co = true
		case strings.HasPrefix(dong, "#"):
			return fmt.Sprintf("MƠ HỒ: dòng %q giống tiêu đề mà thiếu dấu cách", dong)
		}
	}
	if !co {
		return "MƠ HỒ: không có tiêu đề \"# \" nào, không cắt theo mục được"
	}
	return ""
}

func diem(doan string, tu []string) int {
	d, n := strings.ToLower(doan), 0
	for _, t := range tu {
		if strings.Contains(d, t) {
			n++
		}
	}
	return n
}

// can: những gì một câu trả lời đúng VÀ dẫn được nguồn cần thấy trong cùng một đoạn.
var can = []string{"máy đào | 400", "lít tối đa mỗi lần", "2026", "qt-01"}

func main() {
	if m := moHoMuc(taiLieu); m != "" {
		fmt.Println(m)
		return
	}
	tu := strings.Fields("máy đào được đổ tối đa bao nhiêu lít mỗi lần")
	for _, c := range []struct {
		ten string
		ds  []string
	}{{"cắt cố định 80 ký tự", catCoDinh(taiLieu, 80)}, {"cắt theo mục", catTheoMuc(taiLieu)}} {
		best := 0
		for i, d := range c.ds {
			if diem(d, tu) > diem(c.ds[best], tu) {
				best = i
			}
		}
		d := strings.ToLower(c.ds[best])
		fmt.Printf("%s: %d đoạn · đoạn điểm cao nhất (#%d):\n  %q\n  có đủ: ", c.ten, len(c.ds), best+1, c.ds[best])
		for _, x := range can {
			fmt.Printf("[%s %v] ", x, strings.Contains(d, x))
		}
		fmt.Println()
	}
}
