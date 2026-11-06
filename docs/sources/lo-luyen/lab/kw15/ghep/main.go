// EAIS thu nhỏ (keyword 15): ghép các mảnh của 01–14 thành một luồng S0 → S10, đếm lời gọi model theo từng đường.
// Mô phỏng hình dạng của core/pipeline/ask.go, không phải mã EAIS. Model là hàm giả: "tốt" chép ý từ bằng chứng, "bịa" thêm một số.
package main

import (
	"fmt"
	"regexp"
	"strings"
)

type nguoi struct {
	ten, tenant string
	quyen       map[string]bool
}

// S1: tenant đi theo token đã xác thực (keyword 07). Thân yêu cầu không có quyền đổi tenant.
var token = map[string]nguoi{
	"tok-a":   {"kỹ sư A", "a", map[string]bool{"metrics.read": true, "documents.read": true}},
	"tok-lai": {"lái xe", "a", map[string]bool{"documents.read": true}},
	"tok-b":   {"kỹ sư B", "b", map[string]bool{"metrics.read": true, "documents.read": true}},
}

var soLieu = map[string]map[string]float64{"a": {"máy 03": 3850}, "b": {"máy 03": 120}}

var taiLieu = map[string][]string{
	"a": {"Đổ dầu máy phát: tắt máy trước 5 phút rồi mới mở nắp bình."},
	"b": {"Kho B nhận dầu vào thứ hai hằng tuần."},
}

type ketQua struct {
	duong, traLoi string
	goiModel      int
	vet           []string
}

// shortcut: chỉ bắt chữ số liền nhau; bộ đọc số đủ (4k, 4.000, mơ hồ) ở lab/kw03/kiemso.
var reSo = regexp.MustCompile(`\d+`)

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
	switch {
	case strings.Contains(c, "bao nhiêu"):
		duong, can = "SỐ LIỆU", "metrics.read"
	case strings.Contains(c, "quy trình"), strings.Contains(c, "thế nào"):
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
		v, co := soLieu[ng.tenant]["máy 03"] // S6: truy vấn nguồn sự thật của đúng tenant
		if !strings.Contains(c, "máy 03") || !co {
			r.traLoi = "không có dữ liệu"
			break
		}
		bangChung := fmt.Sprintf("phiếu kho máy 03: %.0f", v)
		r.traLoi = fmt.Sprintf("Máy 03 đã xuất %.0f lít (nguồn: phiếu kho).", v) // S8: MẪU, không gọi model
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

func modelTot(doan string) string {
	return "Theo tài liệu: tắt máy trước 5 phút rồi mới mở nắp bình."
}
func modelBia(doan string) string {
	return "Tắt máy trước 5 phút; mỗi lần đổ khoảng 4100 lít."
}

func main() {
	ca := []struct {
		ten, tok, cau, than string
		model               func(string) string
	}{
		{"hỏi số", "tok-a", "Máy 03 xuất bao nhiêu lít dầu?", "", modelTot},
		{"tenant B ghi tenant A vào thân", "tok-b", "Máy 03 xuất bao nhiêu lít dầu?", "a", modelTot},
		{"lái xe hỏi số", "tok-lai", "Máy 03 xuất bao nhiêu lít dầu?", "", modelTot},
		{"hỏi quy trình, model tốt", "tok-a", "Quy trình đổ dầu máy phát thế nào?", "", modelTot},
		{"hỏi quy trình, model bịa", "tok-a", "Quy trình đổ dầu máy phát thế nào?", "", modelBia},
		{"hỏi quy trình không có", "tok-a", "Quy trình bảo dưỡng cần cẩu thế nào?", "", modelTot},
		{"câu mơ hồ", "tok-a", "máy 03 sao rồi", "", modelTot},
		{"câu rỗng", "tok-a", "   ", "", modelTot},
	}
	tong := 0
	for _, x := range ca {
		r := hoi(x.tok, x.cau, x.than, x.model)
		tong += r.goiModel
		fmt.Printf("%-32s %-9s model=%d  %s\n", x.ten, r.duong, r.goiModel, r.traLoi)
	}
	fmt.Printf("\ntổng lời gọi model: %d / %d câu\n", tong, len(ca))
}
