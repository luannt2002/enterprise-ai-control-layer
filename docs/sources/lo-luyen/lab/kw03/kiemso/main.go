// Bộ kiểm "số và mã phải có trong bằng chứng" thu nhỏ, cùng ý với Fidelity của EAIS (reliability/validation/numeric.go).
// Chạy không tham số: kiểm 7 câu trả lời mẫu với bằng chứng mẫu.
// Chạy với -bang <tệp>: bằng chứng lấy từ tệp, câu trả lời đọc từ stdin, mỗi dòng một câu. -inbang in bằng chứng mẫu.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const bangMau = `[QT-01#3] Lượng dầu một lần đổ không vượt 400 lít với máy đào và 250 lít với xe tải. Vượt mức phải có phó giám đốc duyệt bằng văn bản trước khi đổ.
[SO-0511] Ngày 05/11: máy 03 đổ 380 lít; máy 05 đổ 410 lít, có phiếu duyệt PD-22.`

var cauMau = []string{
	"Theo QT-01, máy đào đổ tối đa 400 lít mỗi lần.",
	"Theo QT-01, máy đào đổ tối đa 450 lít mỗi lần.",
	"Ngày 05/11 máy 05 đổ 0,41k lít, có phiếu PD-22.",
	"Theo QT-17, máy đào được đổ 500 lít.",
	"Máy 03 ngày 05/11 đổ 4 lít.",
	"Máy đào đổ tối đa 250 lít mỗi lần.",
	"Máy đào được đổ vượt 400 lít mà không cần ai duyệt.",
}

var (
	reNgay = regexp.MustCompile(`\b\d{1,2}/\d{1,2}(/\d{2,4})?\b`)
	reTen  = regexp.MustCompile(`(?i)\b(máy|xe)\s+\d+`)          // "máy 03" là TÊN, không phải số liệu
	reMa   = regexp.MustCompile(`\b[A-Z]{2,}-\d+`)               // mã tài liệu, mã phiếu
	reSo   = regexp.MustCompile(`\d+(?:[.,]\d+)*(?:\s?[kK]\b)?`) // 400 · 4.000 · 0,41 · 4k
)

// chuanSo đưa cách viết số kiểu Việt về một giá trị: "4.000.000" → 4000000, "0,41k" → 410, "4k" → 4000.
// moHo: chỉ MỘT dấu ngăn và đúng 3 chữ số sau nó ("4.000", "4,000") thì kiểu Việt và kiểu Anh đọc ngược
// nhau (nghìn hay thập phân); chưa biết quy ước thì không được tự chọn.
func chuanSo(s string) (v float64, ok, moHo bool) {
	s = strings.ReplaceAll(s, " ", "")
	nhan := 1.0
	if strings.HasSuffix(strings.ToLower(s), "k") {
		nhan, s = 1000, s[:len(s)-1]
	}
	if i := strings.IndexAny(s, ".,"); i >= 0 && strings.Count(s, ".")+strings.Count(s, ",") == 1 && len(s)-i-1 == 3 {
		moHo = true
	}
	s = strings.ReplaceAll(s, ".", "")  // dấu chấm là phân cách nghìn
	s = strings.ReplaceAll(s, ",", ".") // dấu phẩy là phần thập phân
	v, err := strconv.ParseFloat(s, 64)
	return v * nhan, err == nil, moHo
}

type so struct {
	v    float64
	raw  string
	moHo bool
}

// tachSo trả các số liệu trong câu, theo thứ tự xuất hiện, sau khi che ngày, tên máy và mã (những thứ đó có chữ số nhưng không phải lượng).
func tachSo(text string) []so {
	che := func(re *regexp.Regexp, s string) string {
		return re.ReplaceAllStringFunc(s, func(m string) string { return strings.Repeat(" ", len(m)) })
	}
	text = che(reMa, che(reTen, che(reNgay, text)))
	var out []so
	for _, m := range reSo.FindAllString(text, -1) {
		if v, ok, moHo := chuanSo(m); ok {
			out = append(out, so{v, strings.TrimSpace(m), moHo})
		}
	}
	return out
}

// kiem trả danh sách vi phạm: số không có trong bằng chứng, mã không có trong bằng chứng.
func kiem(bang, cau string) []string {
	coSo := map[float64]bool{}
	for _, x := range tachSo(bang) { // bằng chứng do hệ mình ghi theo cách viết Việt, nên đọc theo cách đó
		coSo[x.v] = true
	}
	coMa := map[string]bool{}
	for _, m := range reMa.FindAllString(bang, -1) {
		coMa[m] = true
	}
	var vp []string
	for _, x := range tachSo(cau) {
		switch {
		case x.moHo:
			vp = append(vp, fmt.Sprintf("số %q mơ hồ (nhóm nghìn hay phần thập phân?): cần biết quy ước, không tự chọn", x.raw))
		case !coSo[x.v]:
			vp = append(vp, fmt.Sprintf("số %q (= %g) không có trong bằng chứng", x.raw, x.v))
		}
	}
	for _, m := range reMa.FindAllString(cau, -1) {
		if !coMa[m] {
			vp = append(vp, fmt.Sprintf("mã %q không có trong bằng chứng", m))
		}
	}
	return vp
}

func main() {
	tepBang := flag.String("bang", "", "tệp bằng chứng; có thì đọc câu trả lời từ stdin")
	inBang := flag.Bool("inbang", false, "in bằng chứng mẫu rồi thoát")
	flag.Parse()
	if *inBang {
		fmt.Println(bangMau)
		return
	}
	bang, cau := bangMau, cauMau
	if *tepBang != "" {
		b, err := os.ReadFile(*tepBang)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		bang, cau = string(b), nil
		sc := bufio.NewScanner(os.Stdin)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			if t := strings.TrimSpace(sc.Text()); t != "" {
				cau = append(cau, t)
			}
		}
	}
	bat := 0
	for i, c := range cau {
		vp := kiem(bang, c)
		ket := "KHÔNG THẤY VI PHẠM (chưa chắc đúng)"
		if len(vp) > 0 {
			ket, bat = "BẮT", bat+1
		}
		fmt.Printf("%d. %s\n   → %s\n", i+1, c, ket)
		for _, v := range vp {
			fmt.Printf("     - %s\n", v)
		}
	}
	fmt.Printf("\nBắt %d / %d câu.\n", bat, len(cau))
}
