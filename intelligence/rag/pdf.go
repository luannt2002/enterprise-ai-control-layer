package rag

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Chữ của PDF (pdftotext -layout) gãy dòng theo bề rộng trang chứ không theo câu: đo 26/10 trên 5 PDF công khai, 73–85% dòng kết thúc
// giữa câu (kho .txt: 24%). Mỗi dòng là một đoạn, nên một câu bị cắt thành nhiều đoạn, không đoạn nào đủ ý; số trang, đầu / chân trang
// lặp lại thành đoạn rác. pdfClean làm sạch TRƯỚC khi nạp, và trả MỌI dòng bỏ đi kèm trang + lý do (không dòng nào mất âm thầm):
//   - bỏ dòng số trang: dòng chỉ có số ở đầu (hay cuối) trang mà các số đó đi thành DÃY theo trang — số = thứ tự trang + một độ lệch cố định —
//     ở ≥ pdfPageSeq trang. Một số đứng một mình ở mép trang không đủ: đó có thể là ô bảng tách dòng ("150" lít cuối trang);
//   - bỏ dòng đầu / cuối trang lặp lại NGUYÊN VĂN (so sau khi gộp khoảng trắng) ở ≥ pdfRepeatPages trang, giữ lần đầu (không mất chữ nào). Không
//     coi các chữ số là như nhau: "PHỤ LỤC 1" … "PHỤ LỤC 6" đầu các trang là tiêu đề, không phải đầu trang lặp;
//   - nối dòng gãy giữa câu: dòng trước không kết thúc bằng dấu câu (";" chỉ khi dòng sau mở bằng chữ thường) và dòng sau mở bằng chữ thường
//     hoặc chữ số không phải số mục.
//
// Không nối qua dòng trống, qua tiêu đề (luật tieu_de của nguồn, dòng VIẾT HOA), mục liệt kê ("1.", "a)", "-", "o", "3.1."), hàng bảng ("|")
// hay dòng có cột dàn trang (≥ 3 dấu cách liền giữa chữ — bảng của PDF): nối nhầm thì trộn ô của hai cột thành một câu. Dòng sau mở bằng
// chữ HOA chỉ được nối khi dòng trước chạm lề phải (xem continues).
// shortcut: bề rộng dòng gãy lấy trung vị của cả tệp; PDF nhiều cột / nhiều khổ trang cần bề rộng theo trang — đo lại khi có bộ ca PDF thật.
func pdfClean(text string, headings []*regexp.Regexp) (string, []string) {
	pages := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\f")
	lines := make([][]string, len(pages))
	for i, p := range pages {
		lines[i] = strings.Split(p, "\n")
	}
	drop := map[[2]int]string{} // [trang, dòng] bị bỏ → lý do
	edges := func(i int) (first, last int) {
		first, last = -1, -1
		for j, l := range lines[i] {
			if strings.TrimSpace(l) != "" && drop[[2]int{i, j}] == "" {
				if first < 0 {
					first = j
				}
				last = j
			}
		}
		return first, last
	}
	seq := map[[2]int][][2]int{} // [đầu 0 / cuối 1, số − thứ tự trang] → các dòng [trang, dòng]
	for i := range lines {
		first, last := edges(i)
		for at, j := range []int{first, last} {
			if m := pageNumber.FindStringSubmatch(strings.TrimSpace(lines[i][max(j, 0)])); j >= 0 && m != nil {
				n, _ := strconv.Atoi(m[1])
				seq[[2]int{at, n - i}] = append(seq[[2]int{at, n - i}], [2]int{i, j})
			}
		}
	}
	for _, where := range seq {
		if len(where) >= pdfPageSeq {
			for _, w := range where {
				drop[w] = "số trang"
			}
		}
	}
	// đầu / chân trang lặp: đếm theo vị trí (đầu, cuối) trên các trang, sau khi đã bỏ số trang
	type pos struct {
		top bool
		key string
	}
	at := map[pos][][2]int{}
	for i := range lines {
		first, last := edges(i)
		if first < 0 {
			continue
		}
		top, bottom := pos{true, strings.Join(strings.Fields(lines[i][first]), " ")}, pos{false, strings.Join(strings.Fields(lines[i][last]), " ")}
		at[top] = append(at[top], [2]int{i, first})
		if last != first {
			at[bottom] = append(at[bottom], [2]int{i, last})
		}
	}
	for _, where := range at {
		if len(where) >= pdfRepeatPages {
			for _, w := range where[1:] {
				drop[w] = fmt.Sprintf("dòng lặp ở %d trang (giữ lần đầu, trang %d)", len(where), where[0][0]+1)
			}
		}
	}
	// Bề rộng dòng gãy: trung vị độ dài các dòng (kể cả thụt đầu dòng) — văn xuôi chiếm phần lớn số dòng và chạm lề phải. Dòng dài từ
	// pdfWrap bề rộng đó trở lên là dòng bị gãy vì hết chỗ, không phải dòng kết thúc ý (tiêu đề, dòng cuối đoạn ngắn hơn).
	var widths []int
	for i := range lines {
		for j, l := range lines[i] {
			if strings.TrimSpace(l) != "" && drop[[2]int{i, j}] == "" {
				widths = append(widths, utf8.RuneCountInString(strings.TrimRight(l, " \t")))
			}
		}
	}
	slices.Sort(widths)
	wrap := 0
	if len(widths) > 0 {
		wrap = int(pdfWrap * float64(widths[len(widths)/2]))
	}
	var out, dropped []string
	blank := false            // có dòng trống (trong trang) giữa dòng đã ghi cuối và dòng đang xét
	lastW, lastIndent := 0, 0 // bề rộng, độ thụt của dòng vật lý ghi cuối
	for i := range lines {
		first, last := edges(i)
		for j, l := range lines[i] {
			if why := drop[[2]int{i, j}]; why != "" {
				dropped = append(dropped, fmt.Sprintf("trang %d: %s %q", i+1, why, strings.TrimSpace(l)))
				continue
			}
			t := strings.TrimSpace(l)
			if t == "" {
				if j > first && j < last { // dòng trống đầu / cuối trang là lề, không phải ranh đoạn
					blank = true
				}
				continue
			}
			w, indent := utf8.RuneCountInString(strings.TrimRight(l, " \t")), utf8.RuneCountInString(l)-utf8.RuneCountInString(strings.TrimLeft(l, " \t"))
			// chạm lề phải, và dòng sau không thụt sâu hơn hẳn (ô bảng dàn trang: "Bảng 1. … cách đo" + "              Huyết áp tâm")
			full := lastW >= wrap && indent < lastIndent+pdfIndent
			lastW, lastIndent = w, indent
			if n := len(out); n > 0 && !blank && continues(strings.TrimSpace(out[n-1]), t, full, headings) {
				out[n-1] = strings.TrimRight(out[n-1], " \t") + " " + t
				continue
			}
			if blank {
				out = append(out, "")
			}
			out, blank = append(out, l), false
		}
	}
	return strings.Join(out, "\n") + "\n", dropped
}

// pdfLines là chữ đã làm sạch của pdfClean, không kèm danh sách dòng bỏ (test, công cụ đo).
func pdfLines(text string, headings []*regexp.Regexp) string {
	s, _ := pdfClean(text, headings)
	return s
}

// pdfWrap: tỉ lệ của bề rộng dòng gãy (trung vị) mà từ đó một dòng coi là chạm lề phải. Chọn tay trên 5 PDF được phép, chưa có bộ ca PDF độc
// lập để ghim bằng test (đo 26/10, xem tay từng lần nối đổi khi đổi ngưỡng): 0,75 nối thêm 5 lần so với 0,85 — 4 sai (tiêu đề + mục "I." kế,
// "+ Tại lớp…" + "C. PHƯƠNG THỨC…", 2 ô bảng), 1 đúng; 0,95 bớt 7 lần nối — 5 đúng bị mất ("Đắk" + "Lắk", "TT-" + "BGTVT", "… for" +
// "Beginners", "Thông tư này." ×2), 2 sai được tránh (tiêu đề "I. Danh sách…" + câu thân, một ô bảng). Đoạn cụt giữa câu gần như không đổi.
const pdfWrap = 0.85

// pdfIndent: dòng sau thụt sâu hơn dòng trước từ chừng này ký tự trở lên thì không phải phần tiếp của dòng trước khi mở bằng chữ HOA. Chọn tay:
// trên 5 PDF được phép đầu ra giống hệt với mọi giá trị 1–20 (đo 26/10); ca cần luật là ô đầu bảng thụt +36 ("Bảng 1. …" + "Huyết áp tâm") —
// test ghim việc CÓ luật, không ghim giá trị.
const pdfIndent = 10

// pdfPageSeq: số trang tối thiểu mà các số ở mép trang phải đi thành dãy mới là số trang. Hai là tối thiểu để có "dãy"; một số lẻ ở mép trang
// (ô bảng tách dòng) giữ lại. Văn bản một trang, hay chỉ một trang có số, giữ dòng số (thừa một đoạn, không mất chữ).
const pdfPageSeq = 2

// pdfRepeatPages: số trang tối thiểu để một dòng đầu / cuối trang được coi là đầu / chân trang lặp. Chọn tay, chưa có bộ ca để ghim: trên 5 PDF
// được phép (đo 26/10) chỉ một dòng qua luật — ô đầu bảng "CĐR" lặp ở 5 trang. Lần đầu luôn được giữ nên ngưỡng không làm mất chữ.
const pdfRepeatPages = 3

var (
	pageNumber = regexp.MustCompile(`^(?i:trang\s*)?[-–—]?\s*(\d{1,4})\s*(?:/\s*\d{1,4})?\s*[-–—]?$`)
	layoutGap  = regexp.MustCompile(`\S {3,}\S`)
	numberedHd = regexp.MustCompile(`^\d{1,3}(?:\.\d{1,3})+\.?\s`) // "3.1. Chẩn đoán", "1.2.4 Phân loại"
	pdfBullet  = regexp.MustCompile(`^[o◦▪▫■□●○·]\s`)              // dấu đầu dòng cấp dưới của trình soạn thảo ("o Siêu âm Doppler tim")
)

// continues: dòng next (đã bỏ khoảng trắng hai đầu) là phần tiếp của câu đang dở ở dòng prev. Dòng next mở bằng chữ HOA / dấu mở ngoặc chỉ
// được nối khi dòng vật lý trước chạm lề phải (full), dòng trước không phải tiêu đề và dòng sau không VIẾT HOA cả dòng: "…cấp trên để" +
// "Điều 42 của Nghị định…" là một câu, còn "Điều 1. Phạm vi điều chỉnh" + "Thông tư này…" là tiêu đề rồi thân.
func continues(prev, next string, full bool, headings []*regexp.Regexp) bool {
	last, _ := utf8.DecodeLastRuneInString(prev)
	first, _ := utf8.DecodeRuneInString(next)
	switch {
	case strings.ContainsRune(".:!?…：", last), // prev đã hết câu; ";" chỉ hết một vế — vế sau mở bằng chữ thường vẫn là cùng câu
		last == ';' && !unicode.IsLower(first),
		strings.HasPrefix(prev, "|") || strings.HasPrefix(next, "|"),
		layoutGap.MatchString(prev) || layoutGap.MatchString(next),
		markerRank(next) > 0 || numberedHd.MatchString(next) || pdfBullet.MatchString(next),
		pageNumber.MatchString(prev) || pageNumber.MatchString(next), // dòng chỉ có một số (ô bảng tách dòng, số trang giữ lại) đứng riêng
		upperLine(prev):
		return false
	}
	for _, re := range headings {
		if re.MatchString(next) || re.MatchString(prev) && !unicode.IsLower(first) {
			return false
		}
	}
	return unicode.IsLower(first) || unicode.IsDigit(first) || full && (unicode.IsLetter(first) || first == '(')
}

// upperLine: dòng có chữ mà không có chữ thường — tiêu đề viết HOA ("QUY ĐỊNH CHUNG").
func upperLine(l string) bool {
	return strings.ContainsFunc(l, unicode.IsLetter) && !strings.ContainsFunc(l, unicode.IsLower)
}
