// Bộ kiểm khẳng định "máy X … đổ N" so với sự thật trong kho. Mô hình sinh câu nằm ở main.go.
package main

import (
	"fmt"
	"strings"
)

// that là sự thật trong kho: mỗi máy đổ bao nhiêu lít.
var that = map[string]string{"03": "400", "07": "380", "05": "410"}

// sai tìm khẳng định "máy X … đổ N" trong câu sinh ra mà N khác số kho ghi cho máy X: câu trôi chảy nhưng sai sự thật.
// "đổ" gắn với máy nhắc gần nhất trong câu. Không gán được về đúng một máy có trong kho ("máy 03 và máy 07 đổ…", máy lạ,
// hay câu không nhắc máy nào) thì báo MƠ HỒ.
func sai(text string) []string {
	var out []string
	var may []string                       // máy gần nhất; nhiều máy khi nối bằng "và"
	daGan := false                         // đã có "đổ" gắn với nhóm máy này: "và máy Y" sau đó mở nhóm mới, không nối vào
	w := append(strings.Fields(text), ".") // dấu chấm canh cuối: câu cụt ngay sau "đổ" vẫn bị xét, không bị bỏ qua
	for i, x := range w {
		switch {
		case x == ".":
			may, daGan = nil, false
		case x == "máy" && i+1 < len(w) && i > 0 && w[i-1] == "và" && !daGan:
			may = append(may, w[i+1])
		case i > 0 && w[i-1] == "và" && len(may) > 0 && strings.Trim(x, "0123456789") == "": // "máy 03 và 07": số trần sau "và" cũng là máy
			if daGan { // "… đổ 400 lít và 07 đổ 380": mở nhóm mới, như "và máy Y"
				may, daGan = nil, false
			}
			may = append(may, x)
		case x == "máy" && i+1 < len(w):
			may, daGan = []string{w[i+1]}, false
		case x == "đổ" && i+1 < len(w) && len(may) == 0:
			out = append(out, fmt.Sprintf("MƠ HỒ: đổ %s không gắn với máy nào trong câu", w[i+1]))
		case x == "đổ" && i+1 < len(w):
			m, n := may[len(may)-1], w[i+1]
			ghi, co := that[m]
			daGan = true
			switch {
			case len(may) > 1:
				out = append(out, fmt.Sprintf("MƠ HỒ: đổ %s gắn với cả máy %s, không rõ của máy nào", n, strings.Join(may, ", ")))
			case !co:
				out = append(out, fmt.Sprintf("MƠ HỒ: máy %s không có trong kho, không kiểm được %s", m, n))
			case strings.Trim(n, "0123456789") != "":
				out = append(out, fmt.Sprintf("MƠ HỒ: sau \"đổ\" là %q, không phải một lượng", n))
			case ghi != n:
				out = append(out, fmt.Sprintf("máy %s đổ %s (kho ghi %s)", m, n, ghi))
			}
		}
	}
	return out
}
