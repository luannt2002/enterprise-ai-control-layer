// Đóng gói ngữ cảnh theo ngân sách token: chọn đoạn nào đưa cho model khi không nhét được hết.
// Ngân sách = cửa sổ − chỉ dẫn hệ thống − câu hỏi − phần chừa cho câu trả lời. Đoạn điểm cao vào trước; không vừa thì bỏ, ghi lý do.
package main

import (
	"fmt"
	"sort"
	"strings"
)

type doan struct {
	id   string
	diem float64 // điểm liên quan do bước tìm kiếm chấm (minh hoạ)
	text string
}

var kho = []doan{
	{"QT-01#2", 0.92, "Máy đào phải đổ dầu tại trạm của công ty. Mỗi lần đổ phải có phiếu xuất kho và chữ ký tài xế."},
	{"QT-01#3", 0.85, "Lượng dầu một lần đổ không vượt 400 lít với máy đào và 250 lít với xe tải. Vượt mức phải có phó giám đốc duyệt bằng văn bản trước khi đổ."},
	{"QT-02#1", 0.71, "Báo cáo dầu cuối ngày gồm: mã máy, số lít, giờ đổ, người ký. Thủ kho gửi trước 18 giờ."},
	{"QT-07#4", 0.64, "Quy trình bảo dưỡng định kỳ: thay dầu máy (dầu nhớt, không phải dầu diesel) sau mỗi 250 giờ chạy."},
	{"QT-09#1", 0.31, "Nhà ăn mở cửa từ 11 giờ đến 13 giờ. Món chay vào thứ sáu."},
	{"QT-03#5", 0.58, strings.Repeat("Phụ lục bảng định mức tiêu hao theo từng đời máy, chi tiết theo giờ chạy và tải. ", 6)},
}

const (
	cuaSo    = 400 // minh hoạ: cửa sổ rất nhỏ để thấy việc phải chọn
	system   = 90
	cauHoi   = 30
	chuaRa   = 150 // chừa cho câu trả lời
	diemSan  = 0.5 // dưới mức này thì không đưa vào dù còn chỗ: đoạn lạc đề là nhiễu
	byteMoiT = 3   // shortcut: ước token = byte/3; hệ số thật tuỳ tokenizer, đo bằng usage.prompt_tokens rồi sửa
)

func uocToken(s string) int { return (len(s) + byteMoiT - 1) / byteMoiT }

// quyet: một đoạn đã được xét. san = bỏ vì dưới sàn điểm; dung = token đã dùng sau khi xét đoạn này.
type quyet struct {
	d        doan
	t, dung  int
	vao, san bool
}

// chon: đoạn điểm cao xét trước; dưới sàn thì bỏ (xét trước chuyện chỗ), không vừa ngân sách thì bỏ.
func chon(kho []doan, ngan int) []quyet {
	ds := append([]doan(nil), kho...)
	sort.Slice(ds, func(i, j int) bool { return ds[i].diem > ds[j].diem })
	dung := 0
	var out []quyet
	for _, d := range ds {
		q := quyet{d: d, t: uocToken(d.text)}
		switch {
		case d.diem < diemSan:
			q.san = true
		case dung+q.t <= ngan:
			dung += q.t
			q.vao = true
		}
		q.dung = dung
		out = append(out, q)
	}
	return out
}

// nganSach: phần cửa sổ còn cho tài liệu, sau chỉ dẫn hệ thống, câu hỏi và phần chừa cho câu trả lời.
func nganSach() int { return cuaSo - system - cauHoi - chuaRa }

func main() {
	ngan := nganSach()
	fmt.Printf("Ngân sách cho tài liệu: %d − %d − %d − %d = %d token (ước byte/%d)\n\n", cuaSo, system, cauHoi, chuaRa, ngan, byteMoiT)
	var vao []doan
	for _, q := range chon(kho, ngan) {
		switch {
		case q.san:
			fmt.Printf("  BỎ  %-8s điểm %.2f  %3d token  dưới sàn %.2f: lạc đề, đưa vào chỉ thêm nhiễu\n", q.d.id, q.d.diem, q.t, diemSan)
		case !q.vao:
			fmt.Printf("  BỎ  %-8s điểm %.2f  %3d token  không vừa (đã dùng %d/%d)\n", q.d.id, q.d.diem, q.t, q.dung, ngan)
		default:
			vao = append(vao, q.d)
			fmt.Printf("  VÀO %-8s điểm %.2f  %3d token  (đã dùng %d/%d)\n", q.d.id, q.d.diem, q.t, q.dung, ngan)
		}
	}
	fmt.Println("\nNgữ cảnh gửi cho model (mỗi đoạn mang nhãn nguồn, để câu trả lời dẫn được và code kiểm được):")
	fmt.Println("----")
	for _, d := range vao {
		fmt.Printf("[%s] %s\n", d.id, d.text)
	}
	fmt.Println("----")
}
