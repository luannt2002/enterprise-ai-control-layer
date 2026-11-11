package rag

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// bangVatTu: dòng chữ (0) + bảng 8 hàng (header ở dòng 1, hàng ở dòng 3..10). Câu "phá bọt" chỉ chấm trúng hàng 2 và 3 của bảng.
const bangVatTu = "Danh mục áp dụng từ quý ba.\n" +
	"| STT | Thành phần | Mã | Tỉ lệ |\n" +
	"|---|---|---|---|\n" +
	"| 1 | Nhựa nền | PA-11 | 87 |\n" +
	"| 2 | Phá bọt | MT-902 | 0.6 |\n" +
	"| 3 | Phá bọt | MT-024 | 0.3 |\n" +
	"| 4 | Thấm ướt | W-61 | 0.2 |\n" +
	"| 5 | Trợ tạo màng | DPM | 2.3 |\n" +
	"| 6 | Chống thối | CT-320 | 0.1 |\n" +
	"| 7 | Tạo đặc | U-62 | 9.5 |\n" +
	"| Tổng | - | - | 100 |"

// caBang: bảng đầy đủ đúng thứ tự tài liệu (header + mọi hàng, không dòng phân cách) — chữ mà đoạn mở rộng phải mang.
func caBang(body string) string {
	var out []string
	for _, l := range strings.Split(body, "\n") {
		if strings.HasPrefix(l, "|") && !isTableSeparator(l) {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

func traLoi(rep *contracts.RetrievalReport) context.Context {
	return contracts.WithKnowledgeQuery(context.Background(), contracts.KnowledgeQuery{WholeTables: true, Report: rep})
}

// Lượt TRẢ LỜI: hai hàng của cùng bảng được chấm trúng ⇒ MỘT đoạn mang cả bảng (header + 8 hàng đúng thứ tự), mã trỏ dòng header, giữ
// tài liệu / bản / nguồn; số đoạn không vượt k; vết nói rõ "mở rộng thành cả bảng" và hàng nào đã được chấm. Không đặt cờ (bước dò) thì như cũ.
func TestCaBangKhiTraLoi(t *testing.T) {
	ix := NewMemoryIndex("a", []Document{{ID: "VT", Tenant: "a", Version: 2, Status: StatusApproved, Title: "Danh mục vật tư", ACL: []string{"r"}, Body: bangVatTu}})
	const hoi = "Phá bọt gồm những gì?"
	var rep contracts.RetrievalReport
	ev, err := ix.Retrieve(traLoi(&rep), principal("a", "r"), hoi, 3)
	if err != nil || len(ev) != 1 {
		t.Fatalf("muốn đúng 1 đoạn (hai hàng cùng bảng gộp một), được %v / %v", ids(ev), err)
	}
	e := ev[0]
	if e.Text != caBang(bangVatTu) {
		t.Errorf("đoạn phải là cả bảng đúng thứ tự:\n%s\nmuốn:\n%s", e.Text, caBang(bangVatTu))
	}
	if e.ID != "VT@v2#1" || e.Source.DocumentID != "VT" || e.Source.DocumentVersion != 2 || e.Source.Name != "Danh mục vật tư" || e.Kind != contracts.EvidencePassage {
		t.Errorf("provenance: được %+v", e)
	}
	if strings.Count(rep.Tables, "\n") != 0 || !strings.Contains(rep.Tables, "mở rộng thành cả bảng") || !strings.Contains(rep.Tables, "VT@v2#1") ||
		!strings.Contains(rep.Tables, "#4") || !strings.Contains(rep.Tables, "#5") {
		t.Errorf("vết phải nói mở rộng thành cả bảng và hàng đã chấm: %q", rep.Tables)
	}
	// Bước dò không đặt cờ: từng hàng như cũ.
	ev, err = ix.Retrieve(context.Background(), principal("a", "r"), hoi, 3)
	if got := strings.Join(ids(ev), ","); err != nil || got != "VT@v2#4,VT@v2#5" {
		t.Errorf("không đặt cờ: muốn hai hàng VT@v2#4,VT@v2#5, được %s / %v", got, err)
	}
}

// Hàng của bảng xen giữa các đoạn khác: bảng đứng ở chỗ hàng xếp cao nhất, đoạn khác giữ nguyên chỗ và chữ; không lặp hàng nào.
func TestCaBangGiuChoVaKhongLap(t *testing.T) {
	body := "Phá bọt phải khuấy chậm.\n" + bangVatTu[strings.Index(bangVatTu, "\n")+1:] + "\nPhá bọt bảo quản nơi khô."
	ix := NewMemoryIndex("a", []Document{{ID: "VT", Tenant: "a", Title: "Danh mục vật tư", ACL: []string{"r"}, Body: body}})
	ev, err := ix.Retrieve(traLoi(&contracts.RetrievalReport{}), principal("a", "r"), "Phá bọt", 4)
	if err != nil {
		t.Fatal(err)
	}
	bang := 0
	for _, e := range ev {
		if strings.Contains(e.Text, "| STT |") {
			bang++
			if e.Text != caBang(body) {
				t.Errorf("đoạn bảng phải là cả bảng: %q", e.Text)
			}
		}
	}
	if bang != 1 || len(ev) != 3 || ev[0].ID != "VT#0" || ev[2].ID != "VT#11" {
		t.Errorf("muốn VT#0, cả bảng, VT#11 (bảng một lần), được %v", ids(ev))
	}
}

// Câu dẫn ":" đã mang bảng (tail) và hàng của chính bảng đó cùng được chấm: một đoạn (câu dẫn + cả bảng), không lặp bảng.
func TestCaBangGopVoiCauDan(t *testing.T) {
	body := "Mức xử lý theo số ngày nộp trễ:\n| Số ngày trễ | Mức xử lý |\n|---|---|\n| Từ 1 đến 3 ngày | Nhắc nhở |\n| Trên 3 ngày | Cảnh cáo |\n| Trên 10 ngày | Kỷ luật |"
	ix := NewMemoryIndex("a", []Document{{ID: "D", Tenant: "a", Title: "Quy định nộp hồ sơ", ACL: []string{"r"}, Body: body}})
	ev, err := ix.Retrieve(traLoi(&contracts.RetrievalReport{}), principal("a", "r"), "Mức xử lý cảnh cáo khi nộp trễ", 3)
	if err != nil {
		t.Fatal(err)
	}
	all := ""
	for _, e := range ev {
		all += e.Text + "\n"
	}
	if strings.Count(all, "Cảnh cáo") != 1 || strings.Count(all, "Kỷ luật") != 1 || !strings.Contains(all, "Mức xử lý theo số ngày nộp trễ:\n| Số ngày trễ") {
		t.Errorf("câu dẫn + cả bảng đúng một lần, được %v:\n%s", ids(ev), all)
	}
}

// Trần an toàn: bảng quá maxTableRows hàng hay quá maxTableRunes ký tự thì giữ từng hàng như cũ, vết nói rõ vì sao không mở rộng.
func TestCaBangQuaTranGiuTungHang(t *testing.T) {
	nhieuHang := "| Mã | Mô tả |\n|---|---|\n"
	for i := range maxTableRows + 1 {
		nhieuHang += fmt.Sprintf("| M%d | mục %d |\n", i, i)
	}
	dai := "| Mã | Mô tả |\n|---|---|\n"
	for i := range 20 {
		dai += fmt.Sprintf("| D%d | %s |\n", i, strings.Repeat("chữ dài ", maxTableRunes/20/8+1))
	}
	for name, body := range map[string]string{"quá số hàng": nhieuHang, "quá số ký tự": dai} {
		ix := NewMemoryIndex("a", []Document{{ID: "B", Tenant: "a", Title: "Bảng mã", ACL: []string{"r"}, Body: body}})
		var rep contracts.RetrievalReport
		hoi := "M3 M7"
		if name == "quá số ký tự" {
			hoi = "D3 D7"
		}
		ev, err := ix.Retrieve(traLoi(&rep), principal("a", "r"), hoi, 3)
		if err != nil || len(ev) != 2 {
			t.Fatalf("%s: muốn 2 hàng, được %v / %v", name, ids(ev), err)
		}
		for _, e := range ev {
			if strings.Count(e.Text, "\n") != 1 {
				t.Errorf("%s: đoạn phải là header + một hàng, được %q", name, e.Text)
			}
		}
		if strings.Count(rep.Tables, "\n") != 0 || !strings.Contains(rep.Tables, "không mở rộng") {
			t.Errorf("%s: vết phải nói không mở rộng vì quá trần: %q", name, rep.Tables)
		}
	}
}

// Đường LAI (lỗi thật đi đường này): hàng bảng được xếp hạng bằng vector cũng mở rộng thành cả bảng, không lặp, không vượt k.
func TestCaBangDuongLai(t *testing.T) {
	docs := []Document{{ID: "VT", Tenant: "t", Version: 1, Status: StatusApproved, Title: "Danh mục vật tư", ACL: []string{"ks"}, Body: bangVatTu}}
	ix := chiMucLai(t, docs, &nhungGia{khaiNiem: [][]string{{"phá bọt", "khử bọt"}}})
	ix.Semantic.MinScore = 0.1
	var rep contracts.RetrievalReport
	ev, err := ix.Retrieve(traLoi(&rep), ksLai(""), "chất khử bọt", 3)
	if err != nil || len(ev) == 0 || len(ev) > 3 {
		t.Fatalf("muốn 1..3 đoạn, được %v / %v", ids(ev), err)
	}
	if ev[0].ID != "VT@v1#1" || ev[0].Text != caBang(bangVatTu) {
		t.Errorf("đoạn đầu phải là cả bảng VT@v1#1, được %v %q", ids(ev), ev[0].Text)
	}
	for _, e := range ev[1:] {
		if strings.Contains(e.Text, "|") {
			t.Errorf("hàng của bảng lặp lại sau khi đã có cả bảng: %v", ids(ev))
		}
	}
	if strings.Count(rep.Tables, "\n") != 0 || !strings.Contains(rep.Tables, "mở rộng thành cả bảng") {
		t.Errorf("vết: %q", rep.Tables)
	}
}
