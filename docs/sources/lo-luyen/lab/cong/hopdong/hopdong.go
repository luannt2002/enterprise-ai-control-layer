// Cổng hợp đồng thí nghiệm: mỗi "#### Thí nghiệm N (kiểu)" ở mục 5.5 của keyword/NN-*.md phải ghi đủ hợp đồng của
// skill hoc-sau-keyword §6. Phần dùng chung cho một nhóm kiểu nằm MỘT chỗ (README.md mục 6.1, khối "**Hợp đồng chung: …**");
// thí nghiệm chỉ ghi phần riêng của nó. Kiểu lạ hay trường ghi hai lần thì báo MƠ HỒ, không đoán.
package hopdong

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Trường mỗi thí nghiệm phải tự ghi, và trường được lấy từ hợp đồng chung của nhóm.
var (
	TruongRieng = []string{"Mục tiêu", "Đoán trước", "Cổng quyết định", "Lưu", "Vế đỏ"}
	TruongChung = []string{"Cố định", "Thay đổi", "Cỡ mẫu", "Chi phí", "Dọn"}
	// Nhóm không tất định: ba trường này đổi theo từng thí nghiệm nên phải ghi riêng.
	riengKhiNgoai = map[string]bool{"Thay đổi": true, "Cỡ mẫu": true, "Chi phí": true}
)

var (
	reTN     = regexp.MustCompile(`^#### Thí nghiệm (\d+) \((.+)\)`)
	reTruong = regexp.MustCompile(`^- \*\*([^*]+?):?\*\*`)
	reChung  = regexp.MustCompile(`^\*\*Hợp đồng chung: (.+?)\*\*`)
	reTran   = regexp.MustCompile(`trần \*\*\d+\*\*`)
	reN      = regexp.MustCompile(`n = (\d+(?:\.\d{3})*)`)
	reLuu    = regexp.MustCompile(`runs/(kw\d\d-tn\d+[-.][\w.-]*\w)`)
)

// Nhom đổi kiểu thí nghiệm thành nhóm hợp đồng.
func Nhom(kieu string) (string, error) {
	switch {
	case strings.Contains(kieu, "subllm"):
		return "subllm", nil
	case kieu == "Go" || kieu == "git" || strings.HasPrefix(kieu, "giấy bút"):
		return "tất định", nil
	case kieu == "Postgres dùng một lần" || kieu == "Claude Code thật" || kieu == "EAIS thật": // EAIS thật: toolchain khác lab
		return kieu, nil // không có hợp đồng chung: tự ghi đủ
	}
	return "", fmt.Errorf("MƠ HỒ: kiểu %q chưa thuộc nhóm hợp đồng nào", kieu)
}

// ThiNghiem là một khối "#### Thí nghiệm" đã tách.
type ThiNghiem struct {
	So     int
	Kieu   string
	Dong   int
	Truong map[string]string
	Lap    []string // trường ghi hơn một lần
	Lenh   string   // nội dung mọi khối ``` trong thí nghiệm
}

// TachTep lấy các thí nghiệm ở mục "### 5.5" của một tệp keyword.
func TachTep(noiDung string) []ThiNghiem {
	var out []ThiNghiem
	var cur *ThiNghiem
	trong55, trongLenh := false, false
	truong := ""
	for i, dong := range strings.Split(noiDung, "\n") {
		if strings.HasPrefix(dong, "### ") {
			trong55 = strings.HasPrefix(dong, "### 5.5")
			cur = nil
			continue
		}
		if !trong55 {
			continue
		}
		if m := reTN.FindStringSubmatch(dong); m != nil {
			n, _ := strconv.Atoi(m[1])
			out = append(out, ThiNghiem{So: n, Kieu: m[2], Dong: i + 1, Truong: map[string]string{}})
			cur, truong = &out[len(out)-1], ""
			continue
		}
		if cur == nil {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(dong), "```") {
			trongLenh = !trongLenh
			continue
		}
		if trongLenh {
			cur.Lenh += dong + "\n"
			continue
		}
		if m := reTruong.FindStringSubmatch(dong); m != nil {
			truong = m[1]
			if _, co := cur.Truong[truong]; co {
				cur.Lap = append(cur.Lap, truong)
			}
			cur.Truong[truong] += dong
			continue
		}
		if truong != "" && strings.HasPrefix(dong, "  ") {
			cur.Truong[truong] += "\n" + dong // dòng con của trường; dòng trống ở giữa không cắt trường (markdown)
		} else if strings.TrimSpace(dong) != "" {
			truong = ""
		}
	}
	return out
}

// DocChung lấy các khối "**Hợp đồng chung: <nhóm>**" và các trường ngay dưới mỗi khối.
func DocChung(noiDung string) map[string]map[string]string {
	out := map[string]map[string]string{}
	nhom := ""
	for _, dong := range strings.Split(noiDung, "\n") {
		if m := reChung.FindStringSubmatch(dong); m != nil {
			nhom = m[1]
			out[nhom] = map[string]string{}
			continue
		}
		if nhom == "" {
			continue
		}
		if m := reTruong.FindStringSubmatch(dong); m != nil {
			out[nhom][m[1]] = dong
		} else if strings.TrimSpace(dong) != "" && !strings.HasPrefix(dong, "  ") {
			nhom = ""
		}
	}
	return out
}

// Kiem trả mọi chỗ thí nghiệm thứ tn của tệp keyword số nn chưa đủ hợp đồng.
func Kiem(nn int, tn ThiNghiem, chung map[string]map[string]string) []string {
	nhom, err := Nhom(tn.Kieu)
	if err != nil {
		return []string{err.Error()}
	}
	var loi []string
	for _, t := range tn.Lap {
		loi = append(loi, fmt.Sprintf("MƠ HỒ: trường %q ghi hơn một lần", t))
	}
	for _, t := range TruongRieng {
		if tn.Truong[t] == "" {
			loi = append(loi, "thiếu "+t)
		}
	}
	lay := func(t string) string {
		if v := tn.Truong[t]; v != "" {
			return v
		}
		if nhom != "tất định" && riengKhiNgoai[t] {
			return ""
		}
		return chung[nhom][t]
	}
	for _, t := range TruongChung {
		if lay(t) == "" {
			loi = append(loi, "thiếu "+t+" (riêng hoặc trong hợp đồng chung nhóm "+nhom+")")
		}
	}
	if c := tn.Truong["Cổng quyết định"]; c != "" && strings.Count(c, "⇒") < 2 {
		loi = append(loi, "Cổng quyết định phải nói ít nhất hai kết cục (hai dấu ⇒)")
	}
	if luu := tn.Truong["Lưu"]; luu != "" {
		muon := fmt.Sprintf("kw%02d-tn%d", nn, tn.So)
		m := reLuu.FindStringSubmatch(luu)
		switch {
		case m == nil && strings.HasPrefix(tn.Kieu, "giấy bút") && strings.Contains(luu, "SO.md"):
		case m == nil:
			loi = append(loi, "Lưu phải là runs/"+muon+".<đuôi> hay runs/"+muon+"-<phần>.<đuôi>")
		case !strings.HasPrefix(m[1], muon+".") && !strings.HasPrefix(m[1], muon+"-"):
			loi = append(loi, fmt.Sprintf("Lưu ghi runs/%s, phải là runs/%s<đuôi>", m[1], muon))
		case !strings.Contains(tn.Lenh+tn.Truong["Làm"], "runs/"+m[1]): // lệnh trong khối ``` hay ngay ở dòng Làm
			loi = append(loi, "lệnh của thí nghiệm không ghi ra runs/"+m[1]+" (thêm | tee)")
		}
	}
	if cp := lay("Chi phí"); cp != "" && nhom != "tất định" && !reTran.MatchString(cp) {
		loi = append(loi, "Chi phí phải có trần **N**")
	}
	if cp := lay("Chi phí"); cp != "" && nhom == "subllm" && !strings.Contains(cp, "khô") {
		loi = append(loi, "Chi phí subllm phải nói cách chạy khô khi chưa có ngân sách")
	}
	if cm := lay("Cỡ mẫu"); cm != "" && !strings.Contains(cm, "SMOKE") && !(nhom == "tất định" && strings.Contains(cm, "tất định")) {
		m := reN.FindStringSubmatch(cm)
		if m == nil {
			loi = append(loi, "Cỡ mẫu phải ghi n = <số>, hoặc gắn SMOKE")
		} else if n, _ := strconv.Atoi(strings.ReplaceAll(m[1], ".", "")); n < 20 {
			loi = append(loi, fmt.Sprintf("Cỡ mẫu n = %d < 20 mà không gắn SMOKE", n))
		}
	}
	return loi
}
