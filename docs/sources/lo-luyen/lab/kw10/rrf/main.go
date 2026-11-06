// Gộp hai danh sách xếp hạng: RRF (theo HẠNG) đấu với cộng thẳng điểm thô (hai thang khác nhau).
// Công thức như EAIS (intelligence/rag/semantic.go:51-52, :174, :179): điểm = Σ 1 / (60 + hạng), hạng tính từ 1.
package main

import (
	"fmt"
	"sort"
)

type ketQua struct {
	id   string
	diem float64
}

const rrfK = 60

// tuKhoa: điểm tổng IDF (thang vài đơn vị). vecto: cosine (thang 0–1). Số minh hoạ.
var (
	tuKhoa = []ketQua{{"QT-01", 7.8}, {"QT-07", 6.1}, {"SO-11", 3.2}, {"QT-02", 2.4}}
	vecto  = []ketQua{{"QT-02", 0.91}, {"QT-01", 0.88}, {"HD-05", 0.85}, {"QT-07", 0.40}}
)

func rrf(ds ...[]ketQua) map[string]float64 {
	out := map[string]float64{}
	for _, d := range ds {
		for r, x := range d {
			out[x.id] += 1 / float64(rrfK+r+1)
		}
	}
	return out
}

func congTho(ds ...[]ketQua) map[string]float64 {
	out := map[string]float64{}
	for _, d := range ds {
		for _, x := range d {
			out[x.id] += x.diem
		}
	}
	return out
}

// xep: điểm giảm dần; hoà thì theo mã để đầu ra tất định.
func xep(m map[string]float64) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if m[ids[i]] != m[ids[j]] {
			return m[ids[i]] > m[ids[j]]
		}
		return ids[i] < ids[j]
	})
	return ids
}

func main() {
	r, c := rrf(tuKhoa, vecto), congTho(tuKhoa, vecto)
	fmt.Println("hạng  RRF (theo hạng)         cộng thẳng điểm thô")
	a, b := xep(r), xep(c)
	for i := range a {
		fmt.Printf("%d.    %-6s %.5f          %-6s %.2f\n", i+1, a[i], r[a[i]], b[i], c[b[i]])
	}
}
