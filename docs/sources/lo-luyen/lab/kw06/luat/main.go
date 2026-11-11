// Router bằng luật thu nhỏ, cùng ý với S4 + S5 của EAIS (intelligence/intent, intelligence/router):
// luật từ khoá chọn ý định; hai ý định cùng khớp hoặc không khớp gì thì KHÔNG đoán mà hỏi lại.
package main

import (
	"fmt"
	"strings"
)

const (
	soLieu  = "SO_LIEU"  // hỏi con số phát sinh: đi sổ giao dịch
	taiLieu = "TAI_LIEU" // hỏi quy định, quy trình: đi tài liệu
	ngoai   = "NGOAI"    // ngoài phạm vi kho dầu
	hoiLai  = "HOI_LAI"  // luật không chắc: hỏi lại người hỏi
)

// luat: mỗi ý định một danh sách từ khoá. Cố ý đơn giản, như bản luật đầu tiên của một hệ thật.
var luat = []struct {
	yDinh string
	tu    []string
}{
	{soLieu, []string{"bao nhiêu", "tổng"}},
	{taiLieu, []string{"quy trình", "quy định", "định mức", "ai duyệt"}},
}

// khop trả các ý định có từ khoá xuất hiện trong câu.
func khop(cau string) []string {
	c := strings.ToLower(cau)
	var out []string
	for _, l := range luat {
		for _, t := range l.tu {
			if strings.Contains(c, t) {
				out = append(out, l.yDinh)
				break
			}
		}
	}
	return out
}

// phanLoai trả ý định, hoặc HOI_LAI khi không khớp gì hay khớp từ hai ý định trở lên.
// Hai lối không chắc khác nhau: hoà nhau thì EAIS cũng hỏi lại; không nhận ra thì lab hỏi lại, còn pack construction
// của EAIS từ chối (unmatched_route: REJECT). main in riêng hai lối.
func phanLoai(cau string) string {
	if k := khop(cau); len(k) == 1 {
		return k[0]
	}
	return hoiLai
}

// loiKhongChac gọi tên lối không chắc của một câu HOI_LAI: 0 ý định khớp là "không nhận ra", từ 2 trở lên là "hoà".
func loiKhongChac(cau string) string {
	if len(khop(cau)) == 0 {
		return "không nhận ra"
	}
	return "hoà"
}

// bo: câu hỏi và đáp án do người gán. "HAI_Y" là câu hỏi hai ý.
var bo = []struct{ cau, dapAn string }{
	{"Hôm qua máy 03 đổ bao nhiêu lít dầu?", soLieu},
	{"Tổng dầu tuần này của đội A?", soLieu},
	{"Quy trình xin vượt định mức dầu thế nào?", taiLieu},
	{"Ai duyệt khi đổ quá 400 lít?", taiLieu},
	{"Hôm qua kho xuất mấy lít dầu?", soLieu},
	{"Cho xin số dầu đội báo hôm qua", soLieu},
	{"Định mức dầu máy đào là bao nhiêu?", taiLieu},
	{"Máy 03 có cần bảo dưỡng không?", ngoai},
	{"Thời tiết mai thế nào?", ngoai},
	{"Tổng quan về kho B", ngoai},
	{"Đội A tuần này đổ bao nhiêu, quy trình duyệt ra sao?", "HAI_Y"},
	{"máy 05 đổ bao nhiêu lit hôm 05/11", soLieu},
}

func main() {
	dung, sai, khongChac := 0, 0, 0
	for i, x := range bo {
		ra := phanLoai(x.cau)
		ket := "ĐÚNG"
		switch {
		case ra == hoiLai:
			ket, khongChac = "KHÔNG CHẮC ("+loiKhongChac(x.cau)+") → hỏi lại", khongChac+1
		case ra == x.dapAn:
			dung++
		default:
			ket, sai = "SAI (tự tin mà sai)", sai+1
		}
		fmt.Printf("%2d. %-52s luật: %-8s đáp án: %-8s %s\n", i+1, x.cau, ra, x.dapAn, ket)
	}
	fmt.Printf("\nĐúng %d · Sai tự tin %d · Không chắc (hỏi lại) %d · Tổng %d\n", dung, sai, khongChac, len(bo))
}
