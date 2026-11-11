// EAIS thu nhỏ (keyword 15): ghép các mảnh của 01–14 thành một luồng S0 → S10, đếm lời gọi model theo từng đường.
// Mô phỏng hình dạng của core/pipeline/ask.go, không phải mã EAIS. Model là hàm giả: "tốt" chép ý từ bằng chứng, "bịa" thêm một số.
package main

import (
	"fmt"
	"regexp"
	"strings"
)

type ketQua struct {
	duong, traLoi string
	goiModel      int
	vet           []string
}

// shortcut: chỉ bắt chữ số liền nhau; bộ đọc số đủ (4k, 4.000, mơ hồ) ở lab/kw03/kiemso.
var reSo = regexp.MustCompile(`\d+`)

var reMay = regexp.MustCompile(`máy (\d+)`)

// S9: mọi số trong câu trả lời phải có trong bằng chứng (keyword 03, 08).
func soNgoaiBangChung(traLoi, bangChung string) []string {
	co := map[string]bool{}
	for _, s := range reSo.FindAllString(bangChung, -1) {
		co[s] = true
	}
	var ngoai []string
	for _, s := range reSo.FindAllString(traLoi, -1) {
		if !co[s] {
			ngoai = append(ngoai, s)
		}
	}
	return ngoai
}

func hoi(tok, cau, tenantTrongThan string, model func(string) string) ketQua {
	r := ketQua{}
	buoc := func(s string) { r.vet = append(r.vet, s) }
	if strings.TrimSpace(cau) == "" || len([]rune(cau)) > 500 { // S0
		buoc("S0 từ chối đầu vào")
		return ketQua{duong: "TỪ CHỐI", traLoi: "câu hỏi rỗng hoặc quá dài", vet: r.vet}
	}
	ng, ok := token[tok] // S1
	if !ok {
		buoc("S1 token lạ")
		return ketQua{duong: "TỪ CHỐI", traLoi: "chưa xác thực", vet: r.vet}
	}
	buoc("S1 tenant=" + ng.tenant + " (thân ghi " + tenantTrongThan + ", bỏ qua)")
	c := strings.ToLower(strings.TrimSpace(cau)) // S2
	duong, can := "HỎI LẠI", ""                  // S4: luật, không model (keyword 06)
	soLieuQ := strings.Contains(c, "bao nhiêu")
	triThucQ := strings.Contains(c, "quy trình") || strings.Contains(c, "thế nào")
	switch {
	case soLieuQ && triThucQ: // hai ý định hoà nhau: hỏi lại, không chọn đại (như EAIS)
	case soLieuQ:
		duong, can = "SỐ LIỆU", "metrics.read"
	case triThucQ:
		duong, can = "TRI THỨC", "documents.read"
	}
	buoc("S4 " + duong)
	if can != "" && !ng.quyen[can] { // S5: quyền kiểm ngoài model
		buoc("S5 thiếu quyền " + can)
		return ketQua{duong: "TỪ CHỐI", traLoi: ng.ten + " không có quyền " + can, vet: r.vet}
	}
	r.duong = duong
	switch duong {
	case "HỎI LẠI":
		r.traLoi = "anh muốn hỏi số liệu, hay hỏi quy trình?"
	case "SỐ LIỆU":
		ms, may := reMay.FindAllStringSubmatch(c, -1), "" // nguyên mã máy, không so chuỗi con: "máy 031" không phải "máy 03"
		if len(ms) > 1 {
			r.traLoi = "câu nhắc nhiều máy: anh hỏi máy nào?" // không tự chọn một máy
			break
		} else if len(ms) == 0 {
			r.traLoi = "câu chưa nói máy nào: anh hỏi máy nào?" // như EAIS: thiếu khe thì hỏi lại, không trả "không có dữ liệu"
			break
		}
		may = ms[0][1]
		v, co := soLieu[ng.tenant]["máy "+may] // S6: truy vấn nguồn sự thật của đúng tenant
		if !co {
			r.traLoi = "không có dữ liệu"
			break
		}
		bangChung := fmt.Sprintf("phiếu kho máy %s: %.0f", may, v)
		r.traLoi = fmt.Sprintf("Máy %s đã xuất %.0f lít (nguồn: phiếu kho).", may, v) // S8: MẪU, không gọi model
		buoc("S8 mẫu")
		if n := soNgoaiBangChung(r.traLoi, bangChung); len(n) > 0 { // S9
			r.traLoi = "S9 chặn: số " + strings.Join(n, ", ") + " không có trong bằng chứng"
		}
	case "TRI THỨC":
		var doan string // S6: chỉ tìm trong tài liệu của tenant này, lọc TRƯỚC khi chấm (keyword 10)
		for _, d := range taiLieu[ng.tenant] {
			if strings.Contains(strings.ToLower(d), "đổ dầu") && strings.Contains(c, "đổ dầu") {
				doan = d
			}
		}
		if doan == "" {
			buoc("S6 không có đoạn đủ ý")
			r.traLoi = "tài liệu không có nội dung này" // biết im, không gọi model
			break
		}
		r.goiModel++ // S8: model viết câu = ĐỀ XUẤT (keyword 01)
		de := model(doan)
		buoc("S8 model")
		if n := soNgoaiBangChung(de, doan); len(n) > 0 { // S9: kiểm đề xuất trước khi giao
			buoc("S9 chặn")
			r.traLoi = "S9 chặn: số " + strings.Join(n, ", ") + " không có trong bằng chứng"
			break
		}
		r.traLoi = de + " [trích: " + doan + "]"
	}
	buoc("S10 giao")
	return r
}
