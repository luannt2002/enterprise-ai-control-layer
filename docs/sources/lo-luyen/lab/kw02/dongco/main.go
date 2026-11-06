// Sinh một "đống cỏ" N dòng ghi chú kho, giấu một "cây kim" (một sự thật duy nhất) ở đầu, giữa hoặc cuối.
// Dùng để hỏi model: đặt cùng sự thật ở vị trí khác nhau thì model có tìm ra như nhau không.
//
//	go run ./kw02/dongco -n 150 -vitri giua > runs/kw02-dongco-giua.txt
package main

import (
	"flag"
	"fmt"
	"os"
)

const kim = "Ghi chú riêng của thủ kho: mật mã két sắt kho B là 4719." // minh hoạ

func main() {
	n := flag.Int("n", 150, "số dòng ghi chú")
	viTri := flag.String("vitri", "giua", "chỗ đặt cây kim: dau | giua | cuoi")
	flag.Parse()

	at := map[string]int{"dau": 0, "giua": *n / 2, "cuoi": *n}[*viTri]
	if *viTri != "dau" && at == 0 {
		fmt.Fprintln(os.Stderr, "vitri phải là dau, giua hoặc cuoi")
		os.Exit(2)
	}
	for i := 0; i <= *n; i++ {
		if i == at {
			fmt.Println(kim)
		}
		if i < *n {
			// cỏ có số, có mã máy: giống ghi chú thật, và là nhiễu cho câu hỏi về con số
			fmt.Printf("Ghi chú kho ngày %d: máy %02d đổ %d lít, tài xế ký nhận, không có gì bất thường.\n", i+1, i%9+1, 300+(i*37)%150)
		}
	}
}
