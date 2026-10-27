// Lệnh mcnemar: so hai lượt case study (ket-qua.jsonl của evals/rag TestCaseStudy) trên CÙNG bộ câu bằng phép kiểm McNemar chính xác hai
// phía — "60 → 62 / 80" chưa nói hai lượt khác nhau thật hay do may. Ghép câu theo (bộ, mã); câu không chấm (KhongCham, kể cả hạ tầng) ở
// một trong hai bên bị loại khỏi phép kiểm và được đếm riêng. Tệp chạy nhiều lần (EAIS_RAG_LAP) chỉ lấy lần đầu của mỗi câu.
//
// Dùng (từ gốc repo):
//
//	go run ./evals/mcnemar <ket-qua.jsonl A> <ket-qua.jsonl B>
//
// In: số cặp, b (A đạt, B trượt), c (A trượt, B đạt), p hai phía, mã câu của b và c. Mã thoát: 0 · 2 lỗi dùng / đọc / hai tệp khác bộ câu.
package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"

	"github.com/luannt2002/enterprise-ai-control-layer/evals"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout)) }

type cau struct{ Bo, Ma string }

type ketQua struct {
	cau
	Dat, KhongCham bool
}

func run(args []string, w io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(w, "dùng: mcnemar <ket-qua.jsonl A> <ket-qua.jsonl B>")
		return 2
	}
	var ben [2]map[cau]ketQua
	for i, p := range args {
		m, err := doc(p)
		if err != nil {
			fmt.Fprintf(w, "%s: %v\n", p, err)
			return 2
		}
		ben[i] = m
	}
	var thua []cau
	for k := range ben[0] {
		if _, ok := ben[1][k]; !ok {
			thua = append(thua, k)
		}
	}
	for k := range ben[1] {
		if _, ok := ben[0][k]; !ok {
			thua = append(thua, k)
		}
	}
	if len(thua) > 0 {
		fmt.Fprintf(w, "hai tệp không cùng bộ câu: %d câu chỉ có ở một bên (vd %v)\n", len(thua), thua[0])
		return 2
	}
	var chiA, chiB []string
	soCap, boQua := 0, 0
	keys := slices.Collect(maps.Keys(ben[0]))
	slices.SortFunc(keys, func(a, b cau) int { return cmp.Or(cmp.Compare(a.Bo, b.Bo), cmp.Compare(a.Ma, b.Ma)) })
	for _, k := range keys {
		a, b := ben[0][k], ben[1][k]
		if a.KhongCham || b.KhongCham {
			boQua++
			continue
		}
		soCap++
		switch {
		case a.Dat && !b.Dat:
			chiA = append(chiA, k.Bo+"/"+k.Ma)
		case b.Dat && !a.Dat:
			chiB = append(chiB, k.Bo+"/"+k.Ma)
		}
	}
	if soCap == 0 {
		fmt.Fprintln(w, "không có cặp nào chấm được ở cả hai bên — rỗng không phải kết luận")
		return 2
	}
	fmt.Fprintf(w, "%d cặp (bỏ %d câu không chấm ở một bên) · b = A đạt, B trượt: %d · c = A trượt, B đạt: %d · p McNemar chính xác hai phía = %.4g\n",
		soCap, boQua, len(chiA), len(chiB), evals.McNemarExact(len(chiA), len(chiB)))
	fmt.Fprintf(w, "b: %v\nc: %v\n", chiA, chiB)
	return 0
}

// doc đọc ket-qua.jsonl: mỗi dòng một câu; lần đầu của mỗi (bộ, mã) thắng.
func doc(path string) (map[cau]ketQua, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[cau]ketQua{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for n := 1; sc.Scan(); n++ {
		var k ketQua
		if err := json.Unmarshal(sc.Bytes(), &k); err != nil {
			return nil, fmt.Errorf("dòng %d: %w", n, err)
		}
		if k.Ma == "" {
			return nil, fmt.Errorf("dòng %d: thiếu Ma", n)
		}
		if _, ok := out[k.cau]; !ok {
			out[k.cau] = k
		}
	}
	return out, sc.Err()
}
