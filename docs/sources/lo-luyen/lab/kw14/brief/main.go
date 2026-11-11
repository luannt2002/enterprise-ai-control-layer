// Lint cho một brief giao việc cho agent: biến luật "nhắc trong review" thành MÁY kiểm (LT: lt/03:96).
// Luật: ≤ 15 dòng; đủ 6 mục (khuôn brief của tệp hiểu 3 §13.2); "Xong khi" phải là phép thử TRƯỢT được:
// có một lệnh trong `…`, hoặc có một ngưỡng (so sánh với số, hay phần trăm). Có số mà không rõ là ngưỡng → MƠ HỒ.
package main

import (
	"fmt"
	"regexp"
	"strings"
)

var cacMuc = []string{"Bối cảnh", "Mục tiêu", "Xong khi", "Bằng chứng", "Đã biết", "Ràng buộc"}

var (
	reLenh   = regexp.MustCompile("`[^`]+`")
	reSo     = regexp.MustCompile(`\d`)
	reNguong = regexp.MustCompile(`(≥|≤|>=|<=|<|>|=)\s*\d|\d\s*%`) // ngưỡng: so sánh với một số, hoặc phần trăm
	// shortcut: một số kèm "%" là được coi là ngưỡng ("100% ổn" vẫn qua); muốn chặt hơn thì đòi chỉ số đo được kèm phép so
)

func kiem(brief string) []string {
	var loi []string
	dong := strings.Split(strings.TrimSpace(brief), "\n")
	if len(dong) > 15 {
		loi = append(loi, fmt.Sprintf("dài %d dòng (> 15)", len(dong)))
	}
	noi, lan := map[string]string{}, map[string]int{}
	for _, d := range dong {
		for _, m := range cacMuc {
			if strings.HasPrefix(strings.TrimSpace(d), m+":") {
				if lan[m]++; lan[m] == 2 { // không chọn dòng nào thay người viết
					loi = append(loi, "MƠ HỒ: mục \""+m+"\" ghi hơn một lần")
				}
				noi[m] = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(d), m+":"))
			}
		}
	}
	for _, m := range cacMuc {
		if _, co := noi[m]; !co {
			loi = append(loi, "thiếu mục \""+m+"\"")
		}
	}
	if x, co := noi["Xong khi"]; co && !reLenh.MatchString(x) && !reNguong.MatchString(x) {
		if reSo.MatchString(x) { // có số nhưng không rõ là ngưỡng ("xong 2 việc"): không tự quyết, đưa người xem
			loi = append(loi, "MƠ HỒ: \"Xong khi\" có số nhưng không có lệnh `…` hay ngưỡng (≥, ≤, <, >, =, %): cần người xem")
		} else {
			loi = append(loi, "\"Xong khi\" không trượt được: không có lệnh `…` và không có ngưỡng số")
		}
	}
	return loi
}

var mau = map[string]string{
	"brief tốt": "Bối cảnh: bot báo dầu trả trùng phiếu khi mạng chập chờn\nMục tiêu: mỗi yêu cầu chỉ tạo đúng 1 phiếu\n" +
		"Xong khi: `go test ./core/phieu -run TestGuiLai` xanh và đột biến bỏ khoá chống trùng làm test đỏ\n" +
		"Bằng chứng: đầu ra lệnh trên + số phiếu đọc lại từ database\nĐã biết: lỗi ở core/phieu/ghi.go\nRàng buộc: không đổi schema",
	"thiếu Xong khi": "Bối cảnh: bot báo dầu trả trùng phiếu\nMục tiêu: hết trùng\nBằng chứng: log\nĐã biết: core/phieu\nRàng buộc: không đổi schema",
	"Xong khi mơ hồ": "Bối cảnh: bot báo dầu trả trùng phiếu\nMục tiêu: hết trùng\nXong khi: làm cho chuẩn, chạy ổn\n" +
		"Bằng chứng: log\nĐã biết: core/phieu\nRàng buộc: không đổi schema",
}

func main() {
	for _, ten := range []string{"brief tốt", "thiếu Xong khi", "Xong khi mơ hồ"} {
		loi := kiem(mau[ten])
		if len(loi) == 0 {
			fmt.Printf("%-16s → ĐẠT\n", ten)
			continue
		}
		fmt.Printf("%-16s → TRẢ LẠI: %s\n", ten, strings.Join(loi, "; "))
	}
}
