package rag

import (
	"context"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
)

// Quy trình viết thành nhiều dòng văn xuôi: mỗi dòng một đoạn, mục sau cùng tài liệu là mục khác.
const quyTrinhBody = "## 2.4.1 Sơn bóng\n" +
	"Quy trình thực hiện:\n" +
	"Cân nhựa vào cốc, khuấy 700 vòng.\n" +
	"Tiếp theo cho chất thấm ướt và chất chỉnh pH, khuấy 1000 vòng trong 10 phút.\n" +
	"Cuối cùng cho phần còn lại, khuấy 700 vòng trong 5 phút để ổn định.\n" +
	"## 2.4.2 Sơn mờ\n" +
	"Cân nhựa vào cốc rồi cho bột mờ.\n"

func idsOf(ev []contracts.Evidence) string {
	var s []string
	for _, e := range ev {
		s = append(s, e.ID)
	}
	return strings.Join(s, " ")
}

func layVoi(t *testing.T, ix *MemoryIndex, q string, k int, kq contracts.KnowledgeQuery) ([]contracts.Evidence, *contracts.RetrievalReport) {
	t.Helper()
	rep := &contracts.RetrievalReport{}
	kq.Report = rep
	ev, err := ix.Retrieve(contracts.WithKnowledgeQuery(context.Background(), kq), principal("a", "r"), q, k)
	if err != nil {
		t.Fatal(err)
	}
	return ev, rep
}

// B7 (cs100 CS054): đoạn trúng là dòng giữa của quy trình — cờ adjacent_chunks thêm dòng liền trước / sau CÙNG mục, đứng SAU đoạn trúng (ev[0] vẫn
// là đoạn trúng — soát vòng 2, CS037), điểm không vượt đoạn trúng; không vượt sang mục khác. Cờ tắt: như cũ, một đoạn.
func TestExtendDoanKe(t *testing.T) {
	ix := NewMemoryIndex("a", []Document{{ID: "C2", Tenant: "a", Title: "Thực nghiệm", ACL: []string{"r"}, Body: quyTrinhBody}})
	q := "chất thấm ướt chất chỉnh pH khuấy 1000 vòng"
	ev, _ := layVoi(t, ix, q, 1, contracts.KnowledgeQuery{})
	if idsOf(ev) != "C2#3" {
		t.Fatalf("cờ tắt: muốn đúng đoạn trúng C2#3, được %s", idsOf(ev))
	}
	ev, rep := layVoi(t, ix, q, 1, contracts.KnowledgeQuery{AdjacentChunks: 1})
	if idsOf(ev) != "C2#3 C2#2 C2#4" {
		t.Fatalf("adjacent_chunks 1: muốn C2#3 C2#2 C2#4 (gốc, rồi kề trước, kề sau), được %s", idsOf(ev))
	}
	if ev[1].Confidence > ev[0].Confidence || ev[2].Confidence > ev[0].Confidence {
		t.Errorf("đoạn kề không được điểm cao hơn đoạn trúng: %+v", ev)
	}
	if !strings.Contains(rep.Added, "C2#2: đoạn kề trước C2#3") || !strings.Contains(rep.Added, "C2#4: đoạn kề sau C2#3") {
		t.Errorf("vết phải kể đoạn kề: %q", rep.Added)
	}
	// dòng cuối của mục 2.4.1: kề sau là mục 2.4.2 — không lấy
	ev, _ = layVoi(t, ix, "phần còn lại ổn định 5 phút", 1, contracts.KnowledgeQuery{AdjacentChunks: 1})
	if strings.Contains(idsOf(ev), "C2#6") {
		t.Errorf("không được vượt sang mục khác: %s", idsOf(ev))
	}
}

// ev[0] là đoạn trúng với cờ adjacent_chunks ở CẢ đường lai (đường production) và với k > 1: đoạn kề của hạng 1 không chen trước hạng 2. Dự phòng
// Extractive (chạy khi bản nháp model sai khuôn / model lỗi) trích ev[0]: phải ra đúng dòng trúng, không phải dòng liền trên (soát vòng 2, CS037).
func TestExtendDoanKeGiuHang(t *testing.T) {
	docs := []Document{
		{ID: "C2", Tenant: "a", Title: "Thực nghiệm", ACL: []string{"r"}, Body: quyTrinhBody},
		{ID: "C3", Tenant: "a", Title: "Ghi chú", ACL: []string{"r"}, Body: "Chất thấm ướt bảo quản nơi khô.\nDòng khác."},
	}
	q := "chất thấm ướt chất chỉnh pH khuấy 1000 vòng"
	ix := NewMemoryIndex("a", docs)
	lai := NewMemoryIndex("a", docs)
	e := &nhungGia{khaiNiem: [][]string{{"thấm ướt"}, {"1000 vòng"}}}
	vs, err := e.Embed(context.Background(), lai.EmbedTexts(), false)
	if err != nil {
		t.Fatal(err)
	}
	lai.Semantic = &Semantic{Embedder: e, Vectors: map[string][]float32{}}
	for i, s := range lai.EmbedTexts() {
		lai.Semantic.Vectors[EmbedKey(s)] = vs[i]
	}
	for _, c := range []struct {
		ten string
		ix  *MemoryIndex
	}{{"từ khoá", ix}, {"lai", lai}} {
		goc, _ := layVoi(t, c.ix, q, 2, contracts.KnowledgeQuery{})
		ev, rep := layVoi(t, c.ix, q, 2, contracts.KnowledgeQuery{AdjacentChunks: 1})
		if !strings.HasPrefix(rep.Path, c.ten) {
			t.Fatalf("muốn chạy đường %s, được %q", c.ten, rep.Path)
		}
		if len(goc) != 2 || len(ev) < 3 || idsOf(ev[:2]) != idsOf(goc) || ev[0].ID != "C2#3" {
			t.Fatalf("%s: top-k phải giữ nguyên hạng khi bật cờ, ev[0] = đoạn trúng C2#3; cờ tắt %s, cờ bật %s", c.ten, idsOf(goc), idsOf(ev))
		}
		for _, e := range ev[2:] {
			if e.Confidence > ev[1].Confidence {
				t.Errorf("%s: đoạn kề %s điểm %.3f cao hơn đoạn hạng cuối top-k (%.3f) — xếp lại theo điểm sẽ đẩy nó lên trước", c.ten, e.ID, e.Confidence, ev[1].Confidence)
			}
		}
		d, err := (&models.Extractive{}).Generate(context.Background(), models.Request{Question: q, Evidence: ev})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(d.Text, "khuấy 1000 vòng") || strings.Contains(d.Text, "khuấy 700 vòng") || d.Claims[0].EvidenceIDs[0] != "C2#3" {
			t.Errorf("%s: Extractive phải trích đoạn trúng C2#3, được %q %+v", c.ten, d.Text, d.Claims)
		}
	}
}

// B3 (đề 13 câu, câu 12): đoạn văn dài lấn hết top-k, bảng kết quả đo không vào ngữ cảnh. table_slots thêm bảng có hàng mang ĐÚNG chỉ tiêu câu hỏi
// nêu ("độ nhớt"), mở thành cả bảng; câu chỉ chạm chữ đầu của tên chỉ tiêu ("thời gian từng bước" ≠ "Thời gian ráo mặt") không kéo bảng; cờ tắt như cũ.
func TestExtendThemBang(t *testing.T) {
	docs := []Document{
		{ID: "C1", Tenant: "a", Title: "Tổng quan", ACL: []string{"r"},
			Body: "Kết quả đo độ nhớt của các mẫu sơn cho thấy chênh lệch lớn, ưu điểm và nhược điểm của độ nhớt thấp là dễ dàn trải.\nDòng khác."},
		{ID: "B311", Tenant: "a", Title: "Bảng 3.11. So sánh mẫu thí nghiệm với mẫu NC", ACL: []string{"r"},
			Body: "| Tiêu chí | Mẫu thí nghiệm | Mẫu NC |\n|---|---|---|\n| Độ nhớt tại 25℃ (KU) | 53 | 78 |\n| Thời gian ráo mặt (phút) | 25 | 10 |"},
	}
	ix := NewMemoryIndex("a", docs)
	q := "Kết quả đo độ nhớt của 2 mẫu, có chênh lệch, cho thấy ưu điểm và nhược điểm nào"
	ev, _ := layVoi(t, ix, q, 1, contracts.KnowledgeQuery{WholeTables: true})
	if idsOf(ev) != "C1#0" {
		t.Fatalf("cờ tắt: muốn chỉ C1#0, được %s", idsOf(ev))
	}
	ev, rep := layVoi(t, ix, q, 1, contracts.KnowledgeQuery{WholeTables: true, TableSlots: 2})
	if len(ev) != 2 || ev[1].ID != "B311#0" || !strings.Contains(ev[1].Text, "| Độ nhớt tại 25℃ (KU) | 53 | 78 |") ||
		!strings.Contains(ev[1].Text, "Thời gian ráo mặt") {
		t.Fatalf("table_slots: muốn thêm CẢ bảng B311 sau C1#0, được %s %+v", idsOf(ev), ev)
	}
	if !strings.Contains(rep.Added, "hàng «Độ nhớt tại 25℃ (KU)» khớp chỉ tiêu") {
		t.Errorf("vết phải kể bảng thêm và vì sao: %q", rep.Added)
	}
	_, rep = layVoi(t, ix, "kể các bước pha, thời gian từng bước", 1, contracts.KnowledgeQuery{WholeTables: true, TableSlots: 2})
	if strings.Contains(rep.Added, "thêm bảng") {
		t.Errorf("câu không nêu chỉ tiêu của bảng mà vẫn thêm bảng: %q", rep.Added)
	}
	// bảng đã có trong top-k thì không thêm lần nữa
	ev, _ = layVoi(t, ix, "độ nhớt tại 25℃ mẫu thí nghiệm mẫu NC", 2, contracts.KnowledgeQuery{WholeTables: true, TableSlots: 2})
	if n := strings.Count(idsOf(ev), "B311"); n != 1 {
		t.Errorf("bảng phải có đúng 1 lần, được %d: %s", n, idsOf(ev))
	}
}

// Bảng chân trị của labelAsked: tên chỉ tiêu (ô đầu cắt ở "(", chữ số, "tại"/"ở") ≥ 2 từ, nằm NGUYÊN cụm trong câu hỏi.
func TestLabelAsked(t *testing.T) {
	for _, c := range []struct {
		label, q string
		want     bool
	}{
		{"Độ nhớt tại 25℃ (KU)", "kết quả đo độ nhớt của 2 mẫu", true},
		{"Hàm lượng rắn (%)", "hàm lượng rắn ảnh hưởng thế nào", true},
		{"Hàm lượng rắn (%)", "ham luong ran bao nhieu", true}, // gõ không dấu
		{"Thời gian ráo mặt (phút)", "thời gian từng bước", false},
		{"Độ bóng (GU) 60°", "sơn bóng có độ cứng thế nào", false},
		{"Độ bóng (GU) 60°", "độ bóng 60 độ của mẫu", true},
		{"pH", "pH bao nhiêu", false}, // một từ: quá chung, không kéo bảng
	} {
		if got := labelAsked(c.label, c.q); got != c.want {
			t.Errorf("labelAsked(%q, %q) = %v, muốn %v", c.label, c.q, got, c.want)
		}
	}
}

// table_slots kéo bảng NGOÀI xếp hạng nên phải qua đúng luật quyền / phiên bản của đường gọi (CLAUDE.md §21): bảng có hàng khớp chỉ tiêu nhưng của
// vai khác, của bản đã bị thay, hay của bản nháp không được vào ngữ cảnh lẫn vết; bảng người hỏi được đọc thì vẫn thêm (test không rỗng nghĩa).
func TestExtendThemBangTheoQuyen(t *testing.T) {
	bang := func(v string) string {
		return "| Tiêu chí | Mẫu |\n|---|---|\n| Độ nhớt tại 25℃ (KU) | " + v + " |"
	}
	docs := []Document{
		{ID: "C1", Tenant: "a", Title: "Tổng quan", ACL: []string{"r"},
			Body: "Kết quả đo độ nhớt của các mẫu sơn cho thấy chênh lệch lớn, ưu điểm và nhược điểm của độ nhớt thấp là dễ dàn trải.\nDòng khác."},
		{ID: "BOK", Tenant: "a", Title: "Bảng được đọc", ACL: []string{"r"}, Body: bang("53")},
		{ID: "BKHAC", Tenant: "a", Title: "Bảng vai khác", ACL: []string{"khac"}, Body: bang("91")},
		{ID: "BCU", Tenant: "a", Title: "Bảng bản cũ", ACL: []string{"r"}, Version: 1, Status: StatusSuperseded, Body: bang("92")},
		{ID: "BCU", Tenant: "a", Title: "Bảng bản mới", ACL: []string{"r"}, Version: 2, Status: StatusApproved,
			Body: "| Tiêu chí | Mẫu |\n|---|---|\n| Độ bóng (GU) | 80 |"},
		{ID: "BNHAP", Tenant: "a", Title: "Bảng bản nháp", ACL: []string{"r"}, Version: 1, Status: StatusDraft, Body: bang("93")},
		// cùng mã, bản 2 chỉ vai khác đọc: người hỏi có đúng MỘT bản làm căn cứ (bản 1) — bản 2 không được lọt vì serving đếm theo mã
		{ID: "BQC", Tenant: "a", Title: "Bảng QC", ACL: []string{"r"}, Version: 1, Status: StatusApproved, EffectiveFrom: "2025-01-01", Body: bang("54")},
		{ID: "BQC", Tenant: "a", Title: "Bảng QC", ACL: []string{"khac"}, Version: 2, Status: StatusApproved, EffectiveFrom: "2026-01-01", Body: bang("94")},
	}
	ix := NewMemoryIndex("a", docs)
	q := "Kết quả đo độ nhớt của 2 mẫu, có chênh lệch, cho thấy ưu điểm và nhược điểm nào"
	ev, rep := layVoi(t, ix, q, 1, contracts.KnowledgeQuery{WholeTables: true, TableSlots: 4})
	if !strings.Contains(idsOf(ev), "BOK#0") {
		t.Fatalf("bảng người hỏi được đọc phải được thêm: %s", idsOf(ev))
	}
	all := idsOf(ev) + "\n" + rep.Added
	for _, e := range ev {
		all += "\n" + e.Text
	}
	for _, cam := range []string{"BKHAC", "| 91 |", "| 92 |", "BNHAP", "| 93 |", "BQC@v2", "| 94 |"} {
		if strings.Contains(all, cam) {
			t.Errorf("bảng không được đọc / bản cũ / bản nháp lọt vào ngữ cảnh hoặc vết (%q): %s\nvết: %q", cam, idsOf(ev), rep.Added)
		}
	}
}

// Như TestExtendThemBangTheoQuyen nhưng ở ĐƯỜNG LAI (đường production): closure ok() của đường lai là bản riêng (thêm releasable) — sửa nhầm nó thì bảng
// của vai khác / bản cũ / bản nháp lọt vào ngữ cảnh mà test đường từ khoá vẫn xanh (soát vòng 2).
func TestExtendThemBangTheoQuyenDuongLai(t *testing.T) {
	bang := func(v string) string {
		return "| Tiêu chí | Mẫu |\n|---|---|\n| Độ nhớt tại 25℃ (KU) | " + v + " |"
	}
	docs := []Document{
		{ID: "C1", Tenant: "a", Title: "Tổng quan", ACL: []string{"r"},
			Body: "Kết quả đo độ nhớt của các mẫu sơn cho thấy chênh lệch lớn, ưu điểm và nhược điểm của độ nhớt thấp là dễ dàn trải.\nDòng khác."},
		{ID: "BOK", Tenant: "a", Title: "Bảng được đọc", ACL: []string{"r"}, Body: bang("53")},
		{ID: "BKHAC", Tenant: "a", Title: "Bảng vai khác", ACL: []string{"khac"}, Body: bang("91")},
		{ID: "BCU", Tenant: "a", Title: "Bảng bản cũ", ACL: []string{"r"}, Version: 1, Status: StatusSuperseded, Body: bang("92")},
		{ID: "BCU", Tenant: "a", Title: "Bảng bản mới", ACL: []string{"r"}, Version: 2, Status: StatusApproved,
			Body: "| Tiêu chí | Mẫu |\n|---|---|\n| Độ bóng (GU) | 80 |"},
		{ID: "BNHAP", Tenant: "a", Title: "Bảng bản nháp", ACL: []string{"r"}, Version: 1, Status: StatusDraft, Body: bang("93")},
		// cùng mã, bản 2 chỉ vai khác đọc: người hỏi có đúng MỘT bản làm căn cứ (bản 1) — bản 2 không được lọt vì serving đếm theo mã
		{ID: "BQC", Tenant: "a", Title: "Bảng QC", ACL: []string{"r"}, Version: 1, Status: StatusApproved, EffectiveFrom: "2025-01-01", Body: bang("54")},
		{ID: "BQC", Tenant: "a", Title: "Bảng QC", ACL: []string{"khac"}, Version: 2, Status: StatusApproved, EffectiveFrom: "2026-01-01", Body: bang("94")},
	}
	ix := NewMemoryIndex("a", docs)
	e := &nhungGia{khaiNiem: [][]string{{"ưu điểm"}}}
	vs, err := e.Embed(context.Background(), ix.EmbedTexts(), false)
	if err != nil {
		t.Fatal(err)
	}
	ix.Semantic = &Semantic{Embedder: e, Vectors: map[string][]float32{}}
	for i, s := range ix.EmbedTexts() {
		ix.Semantic.Vectors[EmbedKey(s)] = vs[i]
	}
	q := "Kết quả đo độ nhớt của 2 mẫu, có chênh lệch, cho thấy ưu điểm và nhược điểm nào"
	ev, rep := layVoi(t, ix, q, 1, contracts.KnowledgeQuery{WholeTables: true, TableSlots: 4})
	if !strings.HasPrefix(rep.Path, "lai") || len(ev) == 0 || ev[0].ID != "C1#0" {
		t.Fatalf("muốn đường lai, ev[0] = C1#0; được %q %s", rep.Path, idsOf(ev))
	}
	if !strings.Contains(idsOf(ev), "BOK#0") {
		t.Fatalf("bảng người hỏi được đọc phải được thêm: %s", idsOf(ev))
	}
	all := idsOf(ev) + "\n" + rep.Added
	for _, e := range ev {
		all += "\n" + e.Text
	}
	for _, cam := range []string{"BKHAC", "| 91 |", "| 92 |", "BNHAP", "| 93 |", "BQC@v2", "| 94 |"} {
		if strings.Contains(all, cam) {
			t.Errorf("đường lai: bảng không được đọc / bản cũ / bản nháp lọt vào ngữ cảnh hoặc vết (%q): %s\nvết: %q", cam, idsOf(ev), rep.Added)
		}
	}
}
