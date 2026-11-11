package main

// Kiểm số sau sinh (đường tệp / hội thoại không đi qua S9 của EAIS): số CÓ ĐƠN VỊ trong câu trả lời mà không có trong ngữ cảnh đã đưa model (chữ tệp,
// đoạn kho, câu hỏi, tin trước, lịch sử) thì liệt kê ở một dòng cuối. Không chặn, không sửa câu: số đọc từ ảnh hay số tính ra cũng rơi vào đây — dòng
// cuối chỉ nói "chưa đối chiếu được", người đọc tự xem lại.

import (
	"regexp"
	"strconv"
	"strings"
)

// unitNumber: số (khoảng "1–3") + đơn vị đo hay gặp trong tài liệu kỹ thuật. Đơn vị chữ cái phải đứng hết từ (không ăn "5 gói" thành "5 g").
var unitNumber = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)(?:\s*[-–—]\s*(\d+(?:[.,]\d+)?))?\s*(%|°\s?c|[μµ]m|um|mpa[.·]?s|cps?|ku|mn/m|gu|nm|mm|phút|giây)(?:[^\p{L}\p{N}]|$)`)

var anyNumber = regexp.MustCompile(`\d+(?:[.,]\d+)*`)

const maxUnverifiedListed = 12

// numForms: các dạng chuẩn của một số viết theo kiểu Việt ("47,1", "1.234") lẫn kiểu Anh ("47.1", "1,234").
func numForms(s string) []string {
	var out []string
	for _, c := range []string{strings.ReplaceAll(s, ",", "."), strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")} {
		if f, err := strconv.ParseFloat(c, 64); err == nil {
			out = append(out, strconv.FormatFloat(f, 'f', -1, 64))
		}
	}
	return out
}

// unverifiedNumbers: các cụm "số + đơn vị" trong answer có số không xuất hiện ở đâu trong haystack, theo thứ tự, không trùng.
func unverifiedNumbers(answer string, haystack ...string) []string {
	known := map[string]bool{}
	for _, h := range haystack {
		for _, n := range anyNumber.FindAllString(h, -1) {
			for _, f := range numForms(n) {
				known[f] = true
			}
		}
	}
	ok := func(n string) bool {
		if n == "" {
			return true
		}
		for _, f := range numForms(n) {
			if known[f] {
				return true
			}
		}
		return false
	}
	var out []string
	for _, m := range unitNumber.FindAllStringSubmatch(answer, -1) {
		if ok(m[1]) && ok(m[2]) {
			continue
		}
		s := strings.TrimRight(strings.TrimSpace(m[0]), " ,.;:)]")
		if !contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// unverifiedNote: dòng cuối nối vào câu trả lời; rỗng khi không có số nào. withImages: lượt có ảnh — rỗng: số đọc từ ẢNH không đối chiếu được
// bằng chữ, gắn dòng cho khách là báo động giả (đo 02/11, tin 1046: 17 số đều nằm trong ảnh TDS / công thức); vẫn ghi nhật ký lượt (Unverified).
func unverifiedNote(nums []string, withImages bool) string {
	if len(nums) == 0 || withImages {
		return ""
	}
	more := ""
	if len(nums) > maxUnverifiedListed {
		more = " …"
		nums = nums[:maxUnverifiedListed]
	}
	return "Số chưa đối chiếu được với chữ của tệp / tài liệu đã nạp: " + strings.Join(nums, "; ") + more
}
