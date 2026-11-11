package rag

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// xepTheoNhan là reranker giả: điểm của đoạn đọc từ nhãn "đ=<số>" trong chữ; đoạn không nhãn 0.05.
type xepTheoNhan struct{}

func (xepTheoNhan) Rerank(_ context.Context, _ string, docs []string) ([]float64, error) {
	out := make([]float64, len(docs))
	for i, d := range docs {
		out[i] = 0.05
		if _, s, ok := strings.Cut(d, "đ="); ok {
			v, err := strconv.ParseFloat(strings.Fields(s)[0], 64)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
	}
	return out, nil
}

// khoSan: sáu tài liệu một-đoạn có điểm xếp lại giảm dần 0.9 → 0.1; A có thêm dòng thứ hai (không nhãn) làm đoạn kề của A#0.
func khoSan() []Document {
	d := func(id, body string) Document {
		return Document{ID: id, Tenant: "t", Version: 1, Status: StatusApproved, EffectiveFrom: "2025-01-01", ACL: []string{"ks"}, Title: "Tài liệu " + id, Body: body}
	}
	return []Document{
		d("A", "Bàn giao bước một đ=0.9\nBàn giao bước hai"),
		d("B", "Bàn giao mục B đ=0.8"), d("C", "Bàn giao mục C đ=0.5"), d("D", "Bàn giao mục D đ=0.3"),
		d("E", "Bàn giao mục E đ=0.2"), d("F", "Bàn giao mục F đ=0.1"),
	}
}

func chiMucSan(t *testing.T, floor, ratio float64) *MemoryIndex {
	t.Helper()
	ix := chiMucLai(t, khoSan(), &nhungGia{khaiNiem: khaiNiemThu})
	ix.Semantic.Reranker, ix.Semantic.MinScore, ix.Semantic.ChunkFloor, ix.Semantic.MinRatio = xepTheoNhan{}, 0.4, floor, ratio
	return ix
}

func laySan(t *testing.T, ix *MemoryIndex, kq contracts.KnowledgeQuery, q string, k int) ([]contracts.Evidence, *contracts.RetrievalReport) {
	t.Helper()
	rep := &contracts.RetrievalReport{}
	kq.Report = rep
	ev, err := ix.Retrieve(contracts.WithKnowledgeQuery(context.Background(), kq), ksLai(""), q, k)
	if err != nil {
		t.Fatal(err)
	}
	return ev, rep
}

func diemOf(ev []contracts.Evidence) string {
	var s []string
	for _, e := range ev {
		s = append(s, e.ID+"="+strconv.FormatFloat(e.Confidence, 'f', 3, 64))
	}
	return strings.Join(s, " ")
}

// 4a, cờ TẮT (pack không khai chunk_floor): ngữ cảnh trả lời y như cũ — đủ k đoạn bất kể điểm (D 0.3, E 0.2 dưới cổng 0.4 vẫn vào), cùng thứ tự,
// cùng điểm, cùng đoạn kề; vết không có dòng sàn. Sàn bật mà lượt là bước DÒ (không cờ Answer) cũng như cũ.
func TestSanTungDoanTatNhuCu(t *testing.T) {
	const cu, cuKe = "A@v1#0=0.900 B@v1#0=0.800 C@v1#0=0.500 D@v1#0=0.300 E@v1#0=0.200", " A@v1#1=0.200"
	for _, c := range []struct {
		ten          string
		floor, ratio float64
		kq           contracts.KnowledgeQuery
		muon         string
	}{
		{"tắt, không KnowledgeQuery", 0, 0, contracts.KnowledgeQuery{}, cu},
		{"tắt, lượt trả lời", 0, 0, contracts.KnowledgeQuery{Answer: true}, cu},
		{"tắt, lượt trả lời + đoạn kề", 0, 0, contracts.KnowledgeQuery{Answer: true, AdjacentChunks: 1}, cu + cuKe},
		{"bật, lượt dò (không Answer)", 0.25, 0.5, contracts.KnowledgeQuery{}, cu},
		{"bật, lượt dò + đoạn kề", 0.25, 0.5, contracts.KnowledgeQuery{AdjacentChunks: 1}, cu + cuKe},
	} {
		ev, rep := laySan(t, chiMucSan(t, c.floor, c.ratio), c.kq, "bàn giao thế nào", 5)
		if got := diemOf(ev); got != c.muon || rep.Floored != "" {
			t.Errorf("%s: muốn %q, vết sàn rỗng; được %q, vết sàn %q", c.ten, c.muon, got, rep.Floored)
		}
	}
}

// 4a, cờ BẬT ở lượt trả lời: đoạn dưới sàn, hay tụt dưới min_ratio × điểm đoạn đầu, không vào ngữ cảnh — k động dừng đúng ở đoạn đầu tiên tụt (điểm
// bằng sàn vẫn nhận); đoạn kề chỉ theo đoạn đã nhận. Vết kể số đoạn bị loại, mã và điểm từng đoạn.
func TestSanTungDoanBat(t *testing.T) {
	for _, c := range []struct {
		ten          string
		floor, ratio float64
		ke           int
		muon         string
		vet          []string
	}{
		{"sàn 0.25", 0.25, 0, 0, "A@v1#0=0.900 B@v1#0=0.800 C@v1#0=0.500 D@v1#0=0.300", []string{"loại 1 đoạn", "E@v1#0 0.200"}},
		{"sàn 0.3 (bằng sàn vẫn nhận)", 0.3, 0, 0, "A@v1#0=0.900 B@v1#0=0.800 C@v1#0=0.500 D@v1#0=0.300", []string{"loại 1 đoạn", "E@v1#0 0.200"}},
		{"sàn 0.25 + tụt 0.5 (0.5 × 0.9 = 0.45)", 0.25, 0.5, 0, "A@v1#0=0.900 B@v1#0=0.800 C@v1#0=0.500",
			[]string{"loại 2 đoạn", "D@v1#0 0.300", "E@v1#0 0.200", "0.50 × điểm đoạn đầu 0.900"}},
		{"sàn 0.25 + đoạn kề", 0.25, 0, 1, "A@v1#0=0.900 B@v1#0=0.800 C@v1#0=0.500 D@v1#0=0.300 A@v1#1=0.300", []string{"loại 1 đoạn", "E@v1#0 0.200"}},
	} {
		ev, rep := laySan(t, chiMucSan(t, c.floor, c.ratio), contracts.KnowledgeQuery{Answer: true, AdjacentChunks: c.ke}, "bàn giao thế nào", 5)
		if got := diemOf(ev); got != c.muon {
			t.Errorf("%s: muốn %q, được %q", c.ten, c.muon, got)
		}
		for _, v := range c.vet {
			if !strings.Contains(rep.Floored, v) {
				t.Errorf("%s: vết sàn phải có %q: %q", c.ten, v, rep.Floored)
			}
		}
		if strings.Contains(rep.Floored, "tụt") != (c.ratio > 0) {
			t.Errorf("%s: vết chỉ nhắc tụt khi min_ratio > 0: %q", c.ten, rep.Floored)
		}
		if strings.Contains(rep.Floored, "F@v1#0") || rep.Beyond != 0 {
			t.Errorf("%s: F (ngoài k đoạn cũ) không phải đoạn bị sàn loại, không đếm vượt; vết %q, vượt %d", c.ten, rep.Floored, rep.Beyond)
		}
	}
}

// Soát vòng 1: (a) đoạn bị sàn loại không quay lại ngữ cảnh qua đoạn kề hay bảng thêm (hàng bảng loại mà nhãn có trong câu hỏi); đoạn KHÔNG bị loại thì
// hai cờ đó vẫn thêm như cũ. (b) Đoạn ngoài k cũ mà cũng dưới sàn / tụt không đếm "vượt" — vết S6 khỏi in "tối đa k đoạn" khi ngữ cảnh ít hơn k.
func TestSanTungDoanDoanThemVaVuot(t *testing.T) {
	bang := Document{ID: "T", Tenant: "t", Version: 1, Status: StatusApproved, EffectiveFrom: "2025-01-01", ACL: []string{"ks"}, Title: "Bảng đo",
		Body: "| Tiêu chí | Giá trị |\n|---|---|\n| Độ nhớt mẫu | 53 đ=0.2 |"}
	ix := chiMucLai(t, append(khoSan(), bang), &nhungGia{khaiNiem: khaiNiemThu})
	ix.Semantic.Reranker, ix.Semantic.MinScore, ix.Semantic.ChunkFloor = xepTheoNhan{}, 0.4, 0.25
	const q, top = "bàn giao và độ nhớt mẫu thế nào", "A@v1#0=0.900 B@v1#0=0.800 C@v1#0=0.500 D@v1#0=0.300"
	kq := contracts.KnowledgeQuery{Answer: true, AdjacentChunks: 1, WholeTables: true, TableSlots: 1}
	// k 8: A#1 (0.05, kề của A#0) và hàng bảng T (0.2, nhãn "Độ nhớt mẫu" có trong câu) nằm trong k cũ, bị sàn loại
	ev, rep := laySan(t, ix, kq, q, 8)
	if got := diemOf(ev); got != top || rep.Added != "" {
		t.Errorf("k 8: đoạn bị loại không được đưa lại; muốn %q, thêm rỗng; được %q, thêm %q", top, got, rep.Added)
	}
	for _, v := range []string{"loại 4 đoạn", "A@v1#1 0.050", "T@v1#2 0.200"} {
		if !strings.Contains(rep.Floored, v) {
			t.Errorf("k 8: vết sàn phải có %q: %q", v, rep.Floored)
		}
	}
	// k 4: top-k đủ trước khi tới đoạn dưới sàn, không đoạn nào bị loại: đoạn kề A#1 và bảng T vẫn được thêm như khi tắt sàn
	ev, rep = laySan(t, ix, kq, q, 4)
	if got := diemOf(ev); got != top+" A@v1#1=0.300 T@v1#0=0.300" || rep.Floored != "" {
		t.Errorf("k 4: muốn top-k + kề A#1 + bảng T, vết sàn rỗng; được %q, vết %q", got, rep.Floored)
	}
	// k 2, tụt 0.95 (0.855): B (0.8 ≥ cổng 0.4) bị loại; C (0.5 ≥ cổng) ngoài k cũng tụt nên không đếm vượt
	ix.Semantic.MinRatio = 0.95
	ev, rep = laySan(t, ix, contracts.KnowledgeQuery{Answer: true}, "bàn giao thế nào", 2)
	if got := diemOf(ev); got != "A@v1#0=0.900" || rep.Beyond != 0 || !strings.Contains(rep.Floored, "B@v1#0 0.800") {
		t.Errorf("k 2 tụt 0.95: muốn A, vượt 0, vết loại B; được %q, vượt %d, vết %q", got, rep.Beyond, rep.Floored)
	}
}
