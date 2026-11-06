// Tokenizer BPE đồ chơi, làm việc trên byte: học các phép gộp từ một kho chữ, rồi cắt câu thành token.
// Mục đích: thấy số token của một câu tuỳ vào KHO MÀ TOKENIZER ĐÃ HỌC, không tuỳ ngôn ngữ.
package main

import (
	"fmt"
	"strings"
)

const khoAnh = `the warehouse issued diesel to machine 03 yesterday. how much diesel did the machine use?
the driver reported the fuel used by each machine. please check the report for machine 03 and machine 07.
the warehouse keeps the fuel report every day.`

const khoViet = `hôm qua kho xuất dầu cho máy 03. máy dùng bao nhiêu dầu?
tài xế báo cáo lượng dầu mỗi máy đã dùng. kiểm tra báo cáo cho máy 03 và máy 07.
kho giữ báo cáo dầu mỗi ngày.`

type pair struct{ a, b string }

// words tách kho thành từ và đếm. Từ đứng sau dấu cách mang dấu cách ở đầu, giống tokenizer thật.
func words(s string) map[string]int {
	out := map[string]int{}
	for i, w := range strings.Fields(s) {
		if i > 0 {
			w = " " + w
		}
		out[w]++
	}
	return out
}

// bytesOf: điểm xuất phát của BPE theo byte là mỗi byte một mảnh, nên chữ nào cũng mã hoá được.
func bytesOf(w string) []string {
	out := make([]string, len(w))
	for i := 0; i < len(w); i++ {
		out[i] = w[i : i+1]
	}
	return out
}

// apply gộp mọi chỗ hai mảnh a, b đứng liền nhau thành một mảnh.
func apply(p []string, m pair) []string {
	var out []string
	for i := 0; i < len(p); i++ {
		if i+1 < len(p) && p[i] == m.a && p[i+1] == m.b {
			out = append(out, m.a+m.b)
			i++
			continue
		}
		out = append(out, p[i])
	}
	return out
}

// train học tối đa n phép gộp: mỗi vòng tìm cặp mảnh đứng cạnh nhau hay gặp nhất trong kho, gộp nó lại.
func train(corpus string, n int) []pair {
	freq := words(corpus)
	split := map[string][]string{}
	for w := range freq {
		split[w] = bytesOf(w)
	}
	var merges []pair
	for len(merges) < n {
		count := map[pair]int{}
		for w, f := range freq {
			p := split[w]
			for i := 0; i+1 < len(p); i++ {
				count[pair{p[i], p[i+1]}] += f
			}
		}
		best, bestN := pair{}, 0
		for p, c := range count {
			// hoà điểm thì chọn theo thứ tự chữ, để lần chạy nào cũng ra cùng kết quả
			if c > bestN || (c == bestN && (p.a < best.a || (p.a == best.a && p.b < best.b))) {
				best, bestN = p, c
			}
		}
		if bestN < 2 {
			break
		}
		merges = append(merges, best)
		for w := range split {
			split[w] = apply(split[w], best)
		}
	}
	return merges
}

// encode cắt câu thành token: tách từ, mỗi từ bắt đầu từ byte, áp lần lượt các phép gộp đã học.
func encode(text string, merges []pair) []string {
	var out []string
	for i, w := range strings.Fields(text) {
		if i > 0 {
			w = " " + w
		}
		p := bytesOf(w)
		for _, m := range merges {
			p = apply(p, m)
		}
		out = append(out, p...)
	}
	return out
}

func main() {
	const soGop = 120
	tokenizers := []struct {
		ten    string
		merges []pair
	}{
		{"học kho 90% tiếng Anh", train(strings.Repeat(khoAnh+"\n", 9)+khoViet, soGop)},
		{"học kho 90% tiếng Việt", train(strings.Repeat(khoViet+"\n", 9)+khoAnh, soGop)},
	}
	cau := []string{
		"how much diesel did machine 07 use yesterday?",
		"hôm qua máy 07 dùng bao nhiêu dầu?",
	}
	for _, c := range cau {
		fmt.Printf("\ncâu: %q  (%d ký tự, %d byte UTF-8)\n", c, len([]rune(c)), len(c))
		for _, t := range tokenizers {
			tok := encode(c, t.merges)
			fmt.Printf("  tokenizer %-24s → %2d token: %q\n", t.ten, len(tok), tok)
		}
	}
}
