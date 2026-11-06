// Chi phí của "trí nhớ" hội thoại: model không nhớ, nên mỗi lượt phải gửi lại lịch sử, và trả tiền cho TOÀN BỘ token gửi đi.
// So ba cách: gửi lại toàn bộ, cửa sổ trượt (chỉ k lượt gần nhất), tóm tắt (một bản tóm tắt cố định + lượt gần nhất).
// Mọi số token ở đây là số tự đặt (minh hoạ), không phải số đo.
package main

import "fmt"

const (
	system   = 300  // token của chỉ dẫn hệ thống, gửi mỗi lượt (minh hoạ)
	hoi      = 60   // token mỗi câu hỏi (minh hoạ)
	tra      = 200  // token mỗi câu trả lời (minh hoạ)
	tomTat   = 250  // token của bản tóm tắt lịch sử (minh hoạ)
	cuaSo    = 8000 // trần cửa sổ ngữ cảnh của model giả định (minh hoạ)
	chuaRaRa = tra  // phải chừa chỗ cho câu trả lời: cửa sổ tính cả token RA
	soLuot   = 40
	k        = 3 // cửa sổ trượt giữ k lượt gần nhất
)

// input trả số token gửi đi ở lượt n (n bắt đầu từ 1) theo từng cách.
func input(cach string, n int) int {
	truoc := n - 1 // số lượt cũ (mỗi lượt cũ = 1 câu hỏi + 1 câu trả lời)
	switch cach {
	case "toàn bộ":
		return system + truoc*(hoi+tra) + hoi
	case "trượt k=3":
		return system + min(truoc, k)*(hoi+tra) + hoi
	case "tóm tắt":
		if truoc == 0 {
			return system + hoi
		}
		return system + tomTat + (hoi + tra) + hoi // tóm tắt các lượt cũ + nguyên văn lượt ngay trước
	}
	panic(cach)
}

func main() {
	cachs := []string{"toàn bộ", "trượt k=3", "tóm tắt"}
	fmt.Printf("%-6s", "")
	for _, c := range cachs {
		fmt.Printf("%22s", c)
	}
	fmt.Printf("\n%-6s", "lượt")
	for range cachs {
		fmt.Printf("%22s", "vào | cộng dồn")
	}
	fmt.Println()
	tong := map[string]int{}
	tran := map[string]int{}
	for n := 1; n <= soLuot; n++ {
		for _, c := range cachs {
			v := input(c, n)
			tong[c] += v
			if v+chuaRaRa > cuaSo && tran[c] == 0 {
				tran[c] = n
			}
		}
		if n == 1 || n == 2 || n == 5 || n%10 == 0 {
			fmt.Printf("%-6d", n)
			for _, c := range cachs {
				fmt.Printf("%13d | %6d", input(c, n), tong[c])
			}
			fmt.Println()
		}
	}
	fmt.Printf("\nTràn cửa sổ %d token (tính cả %d token chừa cho câu trả lời):\n", cuaSo, chuaRaRa)
	for _, c := range cachs {
		if tran[c] == 0 {
			fmt.Printf("  %-10s không tràn trong %d lượt\n", c, soLuot)
		} else {
			fmt.Printf("  %-10s TRÀN từ lượt %d\n", c, tran[c])
		}
	}
	fmt.Println("\nGiữ được gì sau 40 lượt:")
	fmt.Println("  toàn bộ   : mọi chữ của mọi lượt (tới khi tràn)")
	fmt.Printf("  trượt k=3 : chỉ nguyên văn %d lượt cuối; lượt 1..%d mất hẳn\n", k, soLuot-k)
	fmt.Println("  tóm tắt   : lượt cuối nguyên văn + bản tóm tắt do MODEL viết (có thể rơi số, có thể bịa)")
}
