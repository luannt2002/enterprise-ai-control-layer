// Lint phiếu việc ở bước Problem-first (bước Ideas của slide QIT; keyword 16, Q1 "đúng bài toán chưa, có cần AI không"):
// ≤ 10 dòng; đủ 4 mục; KHÔNG tên công nghệ (chọn bài trước, chọn công nghệ sau — phiếu E02 của OmniHub, tệp hiểu 3 §13.2).
package main

import (
	"fmt"
	"strings"
	"unicode"
)

var cacMuc = []string{"Việc của khách", "Sai thì mất gì", "Phần không cần AI", "Không làm"}

// shortcut: danh sách tên công nghệ đóng, so theo từ nguyên; thêm từ khi gặp phiếu lọt.
var tenCongNghe = map[string]bool{"rag": true, "agent": true, "mcp": true, "vector": true, "embedding": true, "llm": true,
	"jev": true, "chatbot": true, "prompt": true, "rerank": true, "kafka": true, "redis": true}

func kiem(phieu string) []string {
	var loi []string
	dong := strings.Split(strings.TrimSpace(phieu), "\n")
	if len(dong) > 10 {
		loi = append(loi, fmt.Sprintf("dài %d dòng (> 10)", len(dong)))
	}
	for _, m := range cacMuc {
		i := strings.Index(phieu, m+":")
		if i < 0 {
			loi = append(loi, "thiếu mục \""+m+"\"")
			continue
		}
		if strings.Count(phieu, m+":") > 1 { // không chọn dòng nào thay người viết (như kw14/brief)
			loi = append(loi, "MƠ HỒ: mục \""+m+"\" ghi hơn một lần")
			continue
		}
		v, _, _ := strings.Cut(phieu[i+len(m)+1:], "\n")
		if v = strings.ToLower(strings.TrimFunc(v, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })); v == "" || v == "chưa rõ" || v == "không có" {
			loi = append(loi, "MƠ HỒ: mục \""+m+"\" ghi \""+v+"\": cần người hỏi lại khách") // không tự điền, không bác thẳng
		}
	}
	for _, w := range strings.FieldsFunc(strings.ToLower(phieu), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if tenCongNghe[w] {
			loi = append(loi, "có tên công nghệ \""+w+"\": chọn bài trước, chọn công nghệ sau")
		}
	}
	return loi
}

var mau = map[string]string{
	"phiếu tốt": "Việc của khách: \"cuối tuần tôi cần biết máy nào đổ dầu lệch so với phiếu kho\"\n" +
		"Sai thì mất gì: trả tiền dầu không có thật; mỗi tuần vài triệu\n" +
		"Phần không cần AI: cộng phiếu kho, so ngưỡng lệch, liệt kê máy\n" +
		"Không làm: dự báo tiêu hao, đọc ảnh đồng hồ",
	"phiếu bắt đầu từ công nghệ": "Việc của khách: dựng RAG và agent cho kho tài liệu\n" +
		"Sai thì mất gì: chưa rõ\nPhần không cần AI: không có\nKhông làm: không có",
	"phiếu thiếu phần không cần AI": "Việc của khách: \"máy nào đổ dầu lệch?\"\nSai thì mất gì: trả tiền dầu thừa\nKhông làm: dự báo",
}

func main() {
	for _, ten := range []string{"phiếu tốt", "phiếu bắt đầu từ công nghệ", "phiếu thiếu phần không cần AI"} {
		if loi := kiem(mau[ten]); len(loi) > 0 {
			fmt.Printf("%-30s → TRẢ LẠI: %s\n", ten, strings.Join(loi, "; "))
			continue
		}
		fmt.Printf("%-30s → ĐẠT\n", ten)
	}
}
