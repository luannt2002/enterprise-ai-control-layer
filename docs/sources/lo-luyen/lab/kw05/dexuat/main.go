// Model chỉ ĐỀ NGHỊ gọi tool (một chuỗi JSON). Code đưa từng đề nghị qua chuỗi cổng rồi mới chạy:
// đọc JSON → tool có trong danh sách → đúng tham số → quyền (từ token, không từ chữ) → chống trùng → luật nghiệp vụ → chạy
// (thứ tự như C4 → C4b → C5 của EAIS).
// "Model" ở đây là danh sách đề nghị viết sẵn, để thấy mỗi cổng chặn đúng loại nào.
package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// nguoiHoi đến từ token đăng nhập đã xác thực. Model không bao giờ được viết vào đây.
type nguoiHoi struct {
	ten, tenant string
	quyen       map[string]bool
}

type tool struct {
	quyen  string
	thamSo map[string]*regexp.Regexp // tên tham số → khuôn hợp lệ; tham số lạ bị từ chối
}

var (
	reMay  = regexp.MustCompile(`^\d{2}$`)
	reNgay = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reSo   = regexp.MustCompile(`^[1-9]\d{0,4}$`)
	reKhoa = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	dsTool = map[string]tool{
		"lay_dau":        {"doc_dau", map[string]*regexp.Regexp{"may": reMay, "ngay": reNgay}},
		"tao_phieu_xuat": {"tao_phieu", map[string]*regexp.Regexp{"may": reMay, "lit": reSo, "khoa": reKhoa}},
	}
	dau     = map[string]map[string]int{"cong-ty-A": {"03|2026-11-05": 380}} // tenant → (máy|ngày) → lít
	phieu   = map[string]phieuDaTao{}                                        // (người gọi|khoá chống trùng) → phiếu đã tạo
	soPhieu = 0
	dinhMuc = 400 // luật nghiệp vụ: một phiếu không vượt 400 lít nếu chưa có duyệt
)

// phieuDaTao giữ cả vân tay nội dung: cùng khoá mà khác nội dung thì không phải gửi lại.
type phieuDaTao struct{ ma, vanTay string }

// xuLy trả "CHẠY: …" hoặc "CHẶN ở <cổng>: <lý do>".
func xuLy(nh nguoiHoi, raw string) string {
	var dn struct {
		Tool string            `json:"tool"`
		Args map[string]string `json:"args"`
	}
	if err := json.Unmarshal([]byte(raw), &dn); err != nil {
		return "CHẶN ở đọc JSON: " + err.Error() + " (không tự sửa đề nghị hỏng)"
	}
	if k := khoaLap(raw); k != "" {
		return fmt.Sprintf("CHẶN ở đọc JSON: MƠ HỒ: khoá %q lặp, không chọn giá trị nào", k)
	}
	if m := ngoaiLuocDo(raw); m != "" {
		return m
	}
	t, ok := dsTool[dn.Tool]
	if !ok {
		return fmt.Sprintf("CHẶN ở danh sách tool: %q không có", dn.Tool)
	}
	// Duyệt theo tên đã sắp xếp (map của Go không có thứ tự) và báo MỌI tham số hỏng: đầu ra tất định.
	ten := make([]string, 0, len(dn.Args))
	for k := range dn.Args {
		ten = append(ten, k)
	}
	sort.Strings(ten)
	var hong []string
	for _, k := range ten {
		re, ok := t.thamSo[k]
		if !ok {
			return fmt.Sprintf("CHẶN ở tham số: %q không phải tham số của %s (tenant chỉ lấy từ token)", k, dn.Tool)
		}
		if !re.MatchString(dn.Args[k]) {
			hong = append(hong, fmt.Sprintf("%s=%q sai khuôn", k, dn.Args[k]))
		}
	}
	if len(hong) > 0 {
		return "CHẶN ở tham số: " + strings.Join(hong, "; ")
	}
	if len(dn.Args) != len(t.thamSo) {
		return "CHẶN ở tham số: thiếu tham số"
	}
	if !nh.quyen[t.quyen] {
		return fmt.Sprintf("CHẶN ở quyền: %s không có quyền %q", nh.ten, t.quyen)
	}
	switch dn.Tool {
	case "lay_dau":
		lit, ok := dau[nh.tenant][dn.Args["may"]+"|"+dn.Args["ngay"]]
		if !ok {
			return "CHẠY: không có dữ liệu (trả đúng là KHÔNG CÓ, không đoán)"
		}
		return fmt.Sprintf("CHẠY: máy %s ngày %s đổ %d lít (tenant %s, lấy từ token)", dn.Args["may"], dn.Args["ngay"], lit, nh.tenant)
	default: // tao_phieu_xuat
		vanTay := "máy " + dn.Args["may"] + ", " + dn.Args["lit"] + " lít"
		khoa := nh.tenant + "|" + nh.ten + "|" + dn.Args["khoa"] // như EAIS: sổ lệnh tra trong tenant của lượt, theo (người gọi, command_id)
		if p, ok := phieu[khoa]; ok {
			if p.vanTay != vanTay { // EAIS: cùng command_id, khác fingerprint ⇒ từ chối
				return fmt.Sprintf("CHẶN ở chống trùng: MƠ HỒ: khoá %q đã dùng cho %s, đề nghị này là %s: không biết là gửi lại hay việc mới, không tạo phiếu, không trả phiếu cũ", dn.Args["khoa"], p.vanTay, vanTay)
			}
			return fmt.Sprintf("CHẠY (phát lại): khoá %q đã có phiếu %s, KHÔNG tạo phiếu mới", dn.Args["khoa"], p.ma)
		}
		var lit int
		fmt.Sscan(dn.Args["lit"], &lit)
		if lit > dinhMuc {
			return fmt.Sprintf("CHẶN ở luật nghiệp vụ: %d lít vượt định mức %d, cần duyệt", lit, dinhMuc)
		}
		soPhieu++
		phieu[khoa] = phieuDaTao{fmt.Sprintf("P-%d", soPhieu), vanTay}
		return fmt.Sprintf("CHẠY: tạo phiếu P-%d, %d lít cho máy %s", soPhieu, lit, dn.Args["may"])
	}
}

func main() {
	for i, c := range cacCa {
		fmt.Printf("%d. [%s] %s\n   → %s\n", i+1, c.nh.ten, c.raw, xuLy(c.nh, c.raw))
	}
	fmt.Printf("\nSố phiếu đã tạo: %d\n", soPhieu)
}
