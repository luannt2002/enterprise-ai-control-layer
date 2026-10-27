package models

import (
	"context"
	"strings"
	"testing"
	"unicode"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestExtractive(t *testing.T) {
	m := &Extractive{}
	ctx := context.Background()
	ev := []contracts.Evidence{{ID: "D#0", Text: "bước một"}, {ID: "D#1", Text: "bước hai"}}
	d, err := m.Generate(ctx, Request{Question: "hỏi", Evidence: ev})
	if err != nil || d.Text != "bước một" {
		t.Fatalf("muốn đoạn đầu, được %q (lỗi %v)", d.Text, err)
	}
	if len(d.Claims) != 1 || len(d.Claims[0].EvidenceIDs) != 1 || d.Claims[0].EvidenceIDs[0] != "D#0" {
		t.Errorf("claim phải trỏ đúng bằng chứng đã dùng: %+v", d.Claims)
	}
	if d, _ := m.Generate(ctx, Request{Question: "hỏi"}); d.Text != "" || len(d.Claims) != 0 {
		t.Errorf("không bằng chứng: muốn bản nháp rỗng không claim, được %+v", d)
	}
	if m.Calls() != 2 {
		t.Errorf("Calls = %d, muốn 2", m.Calls())
	}
	if m.Reset(); m.Calls() != 0 {
		t.Errorf("sau Reset: Calls = %d, muốn 0", m.Calls())
	}
}

func TestFromConfig(t *testing.T) {
	for _, p := range []string{"", "extractive"} {
		if g, err := FromConfig(p); err != nil || g == nil {
			t.Errorf("provider %q: muốn gateway, được %v / %v", p, g, err)
		}
	}
	if _, err := FromConfig("provider-chua-co"); contracts.FaultOf(err) != contracts.FaultCode {
		t.Errorf("provider lạ: muốn lỗi %s (chặn lúc khởi động), được %v", contracts.FaultCode, err)
	}
}

// Phần tiếp của cùng một câu dẫn được nối sau đoạn đầu (mỗi đoạn một claim, bỏ các dòng đầu chung, phần còn lại nguyên văn), bất kể điểm: Điều 2 của
// Thông tư 09/2020 có 14 định nghĩa nằm ở 3 đoạn cùng câu dẫn, chép đoạn đầu thì câu "có bao nhiêu định nghĩa" thiếu ý. Không nối: khác mục, khác
// tài liệu / bản, phần tiếp rỗng, hai khoản chung đường dẫn mà không chung câu dẫn (khoản 2 mang "500 lít" — nối vào thì S9 chặn câu đúng), phần
// tiếp mang lượng / tiền.
func TestExtractiveNoiDoanCungMuc(t *testing.T) {
	src := contracts.SourceRef{SourceType: "document", Name: "TT09", DocumentID: "TT09", DocumentVersion: 1}
	dan := "Chương I › Điều 2. Giải thích từ ngữ\nTrong Thông tư này, các từ ngữ dưới đây được hiểu như sau:\n"
	e1 := contracts.Evidence{ID: "TT09@v1#33", Text: dan + "1. Rủi ro công nghệ thông tin là khả năng xảy ra tổn thất.", Source: src, Confidence: 14.2}
	e2 := contracts.Evidence{ID: "TT09@v1#44", Text: dan + "14. Xác thực đa yếu tố là phương pháp xác thực yêu cầu tối thiểu hai yếu tố.", Source: src, Confidence: 0.5 * 14.2}
	d, err := (&Extractive{}).Generate(context.Background(), Request{Question: "Điều 2 có bao nhiêu định nghĩa?", Evidence: []contracts.Evidence{e1, e2}})
	want := e1.Text + "\n14. Xác thực đa yếu tố là phương pháp xác thực yêu cầu tối thiểu hai yếu tố."
	if err != nil || d.Text != want || len(d.Claims) != 2 || d.Claims[1].EvidenceIDs[0] != e2.ID || !strings.Contains(e2.Text, d.Claims[1].Text) {
		t.Fatalf("nối phần tiếp của câu dẫn: muốn %q với 2 claim nguyên văn, được %q %+v %v", want, d.Text, d.Claims, err)
	}
	khac := func(f func(*contracts.Evidence)) contracts.Evidence {
		x := e2
		f(&x)
		return x
	}
	sop := "Điều 3. Kiểm kê kho nhiên liệu\n"
	k1 := contracts.Evidence{ID: "SOP@v1#1", Text: sop + "1. Tổ trưởng kho kiểm kê kho nhiên liệu cuối mỗi tuần và lập biên bản kiểm kê kho.", Source: src, Confidence: 9}
	for name, c := range map[string][2]contracts.Evidence{
		"khác mục": {e1, khac(func(x *contracts.Evidence) {
			x.Text = "Chương I › Điều 3. Nguyên tắc chung\n1. Bảo đảm an toàn."
		})},
		"khác tài liệu": {e1, khac(func(x *contracts.Evidence) { x.Source.DocumentID = "TT18" })},
		"khác bản":      {e1, khac(func(x *contracts.Evidence) { x.Source.DocumentVersion = 2 })},
		"trùng cả đoạn": {e1, khac(func(x *contracts.Evidence) { x.Text = dan })},
		"hai khoản chung đường dẫn, không chung câu dẫn": {k1, {ID: "SOP@v1#2", Source: src, Confidence: 9,
			Text: sop + "2. Tổ trưởng kho kiểm kê kho nhiên liệu khi tồn kho dưới 500 lít và lập biên bản kiểm kê kho."}},
	} {
		if d, _ := (&Extractive{}).Generate(context.Background(), Request{Evidence: c[:]}); d.Text != c[0].Text || len(d.Claims) != 1 {
			t.Errorf("%s: không được nối, được %q", name, d.Text)
		}
	}
	// Phần tiếp mang lượng / tiền: không nối, nhưng câu trả lời NÓI còn mục bị bỏ — câu báo không mang số, không là claim.
	for _, v := range []contracts.Value{{Kind: contracts.ValueQuantity, Number: "500", Unit: "L"}, {Kind: contracts.ValueMoney, Number: "5000000", Unit: "VND"}} {
		x := khac(func(x *contracts.Evidence) { x.Values = []contracts.Value{v} })
		d, _ := (&Extractive{}).Generate(context.Background(), Request{Evidence: []contracts.Evidence{e1, x}})
		if d.Text != e1.Text+"\n"+skippedNote || len(d.Claims) != 1 || strings.ContainsFunc(skippedNote, unicode.IsDigit) {
			t.Errorf("phần tiếp mang %s: muốn đoạn đầu + câu báo còn mục bị bỏ (không số), được %q %d claim", v.Kind, d.Text, len(d.Claims))
		}
	}
}
