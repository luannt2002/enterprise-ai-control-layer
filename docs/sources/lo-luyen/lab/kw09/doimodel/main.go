// Đổi model nhúng = đổi KHÔNG GIAN vector. Vector của hai không gian không so được với nhau, nên đổi model phải nhúng lại cả kho.
// Cùng ý với EAIS: Embedder.Name() là không gian (intelligence/rag/semantic.go:21-27); khoá vector gồm không gian
// (db/migrations/0008_vector_tai_lieu.sql:1-5). Hai "model" ở đây là phép chiếu ngẫu nhiên có seed (minh hoạ).
package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"strings"
)

type vecto struct {
	khongGian string // model + số chiều
	v         []float64
}

type model struct {
	ten   string
	seed  uint64
	chieu int
}

func (m model) khongGian() string { return fmt.Sprintf("%s/%d", m.ten, m.chieu) }

// nhung: mỗi từ có một vector giả ngẫu nhiên, sinh từ (seed của model, băm của từ); câu = tổng các vector từ.
func (m model) nhung(cau string) vecto {
	v := make([]float64, m.chieu)
	for _, w := range strings.Fields(strings.ToLower(cau)) {
		h := fnv.New64a()
		h.Write([]byte(w))
		r := rand.New(rand.NewPCG(m.seed, h.Sum64()))
		for i := range v {
			v[i] += r.NormFloat64()
		}
	}
	return vecto{m.khongGian(), v}
}

func cosine(a, b []float64) float64 {
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / math.Sqrt(na*nb)
}

// soSanh: chỉ so hai vector cùng không gian; khác thì báo lỗi thay vì trả một con số vô nghĩa.
func soSanh(a, b vecto) (float64, error) {
	if a.khongGian == "" || b.khongGian == "" { // như CHECK (space <> '') của EAIS: không ghi không gian thì không so
		return 0, fmt.Errorf("MƠ HỒ: vector không ghi không gian, không biết có so được không")
	}
	if a.khongGian != b.khongGian || len(a.v) != len(b.v) {
		return 0, fmt.Errorf("khác không gian (%s ≠ %s): phải nhúng lại bằng cùng một model", a.khongGian, b.khongGian)
	}
	return cosine(a.v, b.v), nil
}

func main() {
	cu, moi := model{"model-cu", 1, 16}, model{"model-moi", 2, 16}
	doan, hoi := "định mức dầu máy đào là 400 lít", "định mức dầu máy đào bao nhiêu"
	s1, _ := soSanh(cu.nhung(doan), cu.nhung(hoi))
	s2, _ := soSanh(moi.nhung(doan), moi.nhung(hoi))
	fmt.Printf("cùng model cũ : câu hỏi ~ đoạn = %.3f\n", s1)
	fmt.Printf("cùng model mới: câu hỏi ~ đoạn = %.3f\n", s2)
	a, b := cu.nhung(doan), moi.nhung(doan)
	fmt.Printf("CÙNG một đoạn, hai model, so thẳng mảng số: %.3f  ← con số vô nghĩa\n", cosine(a.v, b.v))
	if _, err := soSanh(moi.nhung(hoi), cu.nhung(doan)); err != nil {
		fmt.Println("so có kiểm không gian:", err)
	}
}
