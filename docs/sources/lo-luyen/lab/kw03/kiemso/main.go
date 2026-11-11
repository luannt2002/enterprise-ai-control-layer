// Bộ kiểm "số và mã phải có trong bằng chứng" thu nhỏ, cùng ý với Fidelity của EAIS (reliability/validation/numeric.go).
// Chạy không tham số: kiểm 7 câu trả lời mẫu với bằng chứng mẫu.
// Chạy với -bang <tệp>: bằng chứng lấy từ tệp, câu trả lời đọc từ stdin, mỗi dòng một câu. -inbang in bằng chứng mẫu.
package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	reNgay = regexp.MustCompile(`\b\d{1,2}/\d{1,2}(/\d{2,4})?\b`)
	reTen  = regexp.MustCompile(`(?i)\b(máy|xe)\s+\d+`)             // "máy 03" là TÊN, không phải số liệu
	reMa   = regexp.MustCompile(`\b[A-Z]{2,}-\d+`)                  // mã tài liệu, mã phiếu
	reDieu = regexp.MustCompile(`#\d+`)                             // số mục trong nhãn "[QT-01#3]": không phải lượng
	reSo   = regexp.MustCompile(`\d+(?:[.,]\d+)*(?:\s?[kK])?`)      // 400 · 4.000 · 0,41 · 4k
	reViet = regexp.MustCompile(`^(\d{1,3}(\.\d{3})+|\d+)(,\d+)?$`) // cách viết Việt hợp lệ: nhóm nghìn bằng ".", thập phân bằng ","
)

// chuanSo đưa cách viết số kiểu Việt về một giá trị: "4.000.000" → 4000000, "0,41k" → 410, "4k" → 4000.
// moHo: chỉ MỘT dấu ngăn và đúng 3 chữ số sau nó ("4.000", "4,000") thì kiểu Việt và kiểu Anh đọc ngược
// nhau (nghìn hay thập phân); chưa biết quy ước thì không được tự chọn. Cách viết KHÔNG đúng kiểu Việt ("38.0", "4.5",
// "4,000,000", "1,234.5") cũng là mơ hồ: đọc theo kiểu Việt thì sai số, bỏ qua thì câu lọt kiểm.
func chuanSo(s string) (v float64, ok, moHo bool) {
	s = strings.ReplaceAll(s, " ", "")
	nhan := 1.0
	if strings.HasSuffix(strings.ToLower(s), "k") {
		nhan, s = 1000, s[:len(s)-1]
	}
	if i := strings.IndexAny(s, ".,"); i >= 0 && strings.Count(s, ".")+strings.Count(s, ",") == 1 && len(s)-i-1 == 3 {
		moHo = true
	}
	if !reViet.MatchString(s) {
		return math.NaN(), true, true // NaN: không bằng số nào, kể cả chính nó, nên không lọt vào tập số của bằng chứng thành 0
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

// tachSo trả các số liệu trong câu, theo thứ tự xuất hiện, sau khi che ngày, tên máy, mã và số mục (những thứ đó có chữ số nhưng không phải lượng).
func tachSo(text string) []so {
	che := func(re *regexp.Regexp, s string) string {
		return re.ReplaceAllStringFunc(s, func(m string) string { return strings.Repeat(" ", len(m)) })
	}
	text = che(reDieu, che(reMa, che(reTen, che(reNgay, text))))
	var out []so
	for _, ij := range reSo.FindAllStringIndex(text, -1) {
		m := text[ij[0]:ij[1]]
		// \b của Go chỉ là biên ASCII: "3 kỳ", "400 kể cả" lọt qua \b. Chữ cái (kể cả có dấu) ngay sau "k" thì "k" là chữ, không phải nghìn.
		if r, _ := utf8.DecodeRuneInString(text[ij[1]:]); strings.HasSuffix(strings.ToLower(m), "k") && unicode.IsLetter(r) {
			m = strings.TrimRight(m[:len(m)-1], " ")
		}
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
			vp = append(vp, fmt.Sprintf("số %q mơ hồ (nhóm nghìn hay phần thập phân, hay không đúng cách viết Việt): cần biết quy ước, không tự chọn", x.raw))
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
