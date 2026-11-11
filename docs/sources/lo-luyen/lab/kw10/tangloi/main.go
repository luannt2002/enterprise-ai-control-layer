// Ba tầng lỗi của RAG, đo trên kết quả một lượt chạy đã ghi lại (minh hoạ):
// (1) không tìm thấy · (2) tìm thấy mà không lọt vào ngữ cảnh · (3) có trong ngữ cảnh mà trả lời sai.
// Thêm hai ô cho câu KHÔNG có đáp án: biết im (đúng) và bịa; và im sai cho câu CÓ đáp án.
package main

import (
	"fmt"
	"strings"
)

const (
	n = 5 // số ứng viên truy hồi lấy về
	k = 2 // số đoạn được đưa vào cửa sổ (EAIS dùng 3, keyword 02)
)

type luot struct {
	cau    string
	vang   string   // đoạn đúng; "" = câu không có đáp án trong kho
	dapAn  string   // giá trị đúng; "" khi không có đáp án
	hang   []string // ứng viên theo thứ tự truy hồi trả về
	traLoi string   // câu trả lời của hệ; "" = hệ im
}

func viTri(ds []string, id string) int {
	for i, x := range ds {
		if x == id {
			return i
		}
	}
	return -1
}

// phanLoai: một lượt rơi vào đúng một ô.
func phanLoai(l luot) string {
	switch {
	case l.vang == "" && l.traLoi == "":
		return "BIẾT IM (đúng)"
	case l.vang == "":
		return "BỊA (không có đáp án mà vẫn trả lời)"
	case l.traLoi == "" && viTri(l.hang, l.vang) >= 0 && viTri(l.hang, l.vang) < k:
		return "IM SAI (đoạn đúng đã trong ngữ cảnh)"
	}
	p := viTri(l.hang, l.vang)
	switch {
	case p < 0 || p >= n:
		return "TẦNG 1: không tìm thấy"
	case p >= k:
		return "TẦNG 2: tìm thấy, không lọt vào ngữ cảnh"
	case l.traLoi != l.dapAn && strings.Contains(l.traLoi, l.dapAn): // "4000" chứa "400": khớp chuỗi con sẽ chấm nhầm là đúng
		return "MƠ HỒ: câu trả lời chứa đáp án mà không trùng, cần người chấm"
	case l.traLoi != l.dapAn:
		return "TẦNG 3: có trong ngữ cảnh mà trả lời sai"
	}
	return "ĐÚNG"
}

var bo = []luot{
	{"định mức dầu máy đào", "D1", "400", []string{"D1", "D2", "D3"}, "400"},
	{"định mức nhiên liệu máy lu", "D3", "180", []string{"D1", "D2", "D9", "D4", "D5"}, ""},
	{"xe tải đổ tối đa mấy lít", "D2", "250", []string{"D1", "D4", "D2"}, "400"},
	{"định mức dầu xe tải", "D2", "250", []string{"D2", "D1"}, "400"},
	{"định mức dầu máy bay", "", "", []string{"D5", "D1"}, ""},
	{"bình dầu máy phát điện bao nhiêu lít", "", "", []string{"D6", "D1"}, "300"},
	{"ai duyệt khi vượt định mức", "D4", "phó giám đốc", []string{"D4", "D1"}, ""},
	{"bình nhiên liệu máy ủi", "D6", "300", []string{"D6", "D1"}, "300"},
}

func main() {
	dem, coDapAn, trongN, trongK := map[string]int{}, 0, 0, 0
	for i, l := range bo {
		o := phanLoai(l)
		dem[o]++
		fmt.Printf("%d. %-38q → %s\n", i+1, l.cau, o)
		if l.vang != "" {
			coDapAn++
			if p := viTri(l.hang, l.vang); p >= 0 && p < n {
				trongN++
			}
			if p := viTri(l.hang, l.vang); p >= 0 && p < k {
				trongK++
			}
		}
	}
	fmt.Printf("\nRecall@%d (đoạn đúng có trong ứng viên) : %d/%d\n", n, trongN, coDapAn)
	fmt.Printf("Recall@%d (đoạn đúng vào được ngữ cảnh): %d/%d\n", k, trongK, coDapAn)
}
