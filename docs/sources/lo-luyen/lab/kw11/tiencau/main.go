// Tiền trên mỗi câu ĐÚNG ĐÃ KIỂM, không phải tiền mỗi lời gọi.
// Câu sai bị bước kiểm chặn thì chuyển người xử lý, và tiền người cũng là tiền. Mọi giá và tỉ lệ là minh hoạ.
package main

import (
	"errors"
	"fmt"
)

type phuongAn struct {
	ten       string
	phanLuat  float64 // phần câu luật trả lời được, 0 đồng model
	dungLuat  float64 // tỉ lệ đúng của câu đi đường luật
	giaModel  float64 // đồng mỗi câu gọi model (đã gồm token vào + ra)
	dungModel float64 // tỉ lệ đúng của câu đi qua model, sau bước kiểm
}

const (
	soCau    = 1000
	giaNguoi = 200.0 // đồng mỗi câu bị chặn, người đọc lại và trả lời (minh hoạ)
)

type ketQua struct {
	tienModel, tienNguoi, dung float64
}

func tinh(p phuongAn) ketQua {
	luat := soCau * p.phanLuat
	model := soCau - luat
	dung := luat*p.dungLuat + model*p.dungModel
	return ketQua{model * p.giaModel, (soCau - dung) * giaNguoi, dung}
}

// tienMoiCauDung: chưa có câu đúng nào thì không tính được (không trả 0 hay vô cực cho đẹp).
func tienMoiCauDung(k ketQua) (float64, error) {
	if k.dung <= 0 {
		return 0, errors.New("không có câu đúng: chưa đủ dữ liệu để so")
	}
	return (k.tienModel + k.tienNguoi) / k.dung, nil
}

var cacPhuongAn = []phuongAn{
	{"A model lớn cho mọi câu", 0, 0, 100, 0.90},
	{"B model nhỏ cho mọi câu", 0, 0, 5, 0.70},
	{"C luật trước, model nhỏ phần còn lại", 0.6, 0.99, 5, 0.70}, // cùng model nhỏ, cùng tỉ lệ đúng với B
	{"D luật trước, model lớn phần còn lại", 0.6, 0.99, 100, 0.90},
}

func main() {
	fmt.Printf("%d câu, người xử lý câu bị chặn: %.0f đồng/câu (minh hoạ)\n\n", soCau, giaNguoi)
	fmt.Printf("%-38s %10s %10s %8s %14s\n", "phương án", "tiền model", "tiền người", "câu đúng", "đồng/câu đúng")
	for _, p := range cacPhuongAn {
		k := tinh(p)
		t, err := tienMoiCauDung(k)
		if err != nil {
			fmt.Printf("%-38s %v\n", p.ten, err)
			continue
		}
		fmt.Printf("%-38s %10.0f %10.0f %8.0f %14.1f\n", p.ten, k.tienModel, k.tienNguoi, k.dung, t)
	}
}
