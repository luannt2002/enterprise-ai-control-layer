// Bằng chứng mẫu, câu trả lời mẫu, và hàm main (chạy mẫu hay đọc từ tệp + stdin). Luật kiểm nằm ở main.go.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

const bangMau = `[QT-01#3] Lượng dầu một lần đổ không vượt 400 lít với máy đào và 250 lít với xe tải. Vượt mức phải có phó giám đốc duyệt bằng văn bản trước khi đổ.
[SO-0511] Ngày 05/11: máy 03 đổ 380 lít; máy 05 đổ 410 lít, có phiếu duyệt PD-22.`

var cauMau = []string{
	"Theo QT-01, máy đào đổ tối đa 400 lít mỗi lần.",
	"Theo QT-01, máy đào đổ tối đa 450 lít mỗi lần.",
	"Ngày 05/11 máy 05 đổ 0,41k lít, có phiếu PD-22.",
	"Theo QT-17, máy đào được đổ 500 lít.",
	"Máy 03 ngày 05/11 đổ 4 lít.",
	"Máy đào đổ tối đa 250 lít mỗi lần.",
	"Máy đào được đổ vượt 400 lít mà không cần ai duyệt.",
}

func main() {
	tepBang := flag.String("bang", "", "tệp bằng chứng; có thì đọc câu trả lời từ stdin")
	inBang := flag.Bool("inbang", false, "in bằng chứng mẫu rồi thoát")
	flag.Parse()
	if *inBang {
		fmt.Println(bangMau)
		return
	}
	bang, cau := bangMau, cauMau
	if *tepBang != "" {
		b, err := os.ReadFile(*tepBang)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		bang, cau = string(b), nil
		sc := bufio.NewScanner(os.Stdin)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			if t := strings.TrimSpace(sc.Text()); t != "" {
				cau = append(cau, t)
			}
		}
	}
	bat := 0
	for i, c := range cau {
		vp := kiem(bang, c)
		ket := "KHÔNG THẤY VI PHẠM (chưa chắc đúng)"
		if len(vp) > 0 {
			ket, bat = "BẮT", bat+1
		}
		fmt.Printf("%d. %s\n   → %s\n", i+1, c, ket)
		for _, v := range vp {
			fmt.Printf("     - %s\n", v)
		}
	}
	fmt.Printf("\nBắt %d / %d câu.\n", bat, len(cau))
}
