// Model giả ("tốt" chép ý từ bằng chứng, "bịa" thêm một số) và 8 ca chạy qua luồng. Luồng S0 → S10 nằm ở main.go.
package main

import "fmt"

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
