package pipeline

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// KnowledgeTopic: chủ đề của câu hỏi cho chỉ mục tri thức = câu gốc bỏ con số, ngày, mốc kỳ, giờ, mã mà S2 đã chuẩn hoá; thuật
// ngữ của pack ở lại (chính là điều được hỏi).
func TestKnowledgeTopic(t *testing.T) {
	raw := "EX-03 hôm nay được cấp bao nhiêu dầu, lệch 120 L thì sao?"
	span := func(kind contracts.ValueKind, s string) contracts.Span {
		i := strings.Index(raw, s)
		return contracts.Span{Kind: kind, Raw: s, Start: i, End: i + len(s)}
	}
	in := contracts.NormalizedInput{Raw: raw, Spans: []contracts.Span{
		span(contracts.ValueCode, "EX-03"), span(contracts.ValuePeriod, "hôm nay"), span(contracts.ValueTerm, "dầu"),
		span(contracts.ValueQuantity, "120 L"),
	}}
	got := KnowledgeTopic(in)
	for _, bo := range []string{"EX-03", "hôm nay", "120"} {
		if strings.Contains(got, bo) {
			t.Errorf("chủ đề còn %q: %q", bo, got)
		}
	}
	for _, giu := range []string{"được cấp bao nhiêu", "dầu", "lệch", "thì sao"} {
		if !strings.Contains(got, giu) {
			t.Errorf("chủ đề mất %q: %q", giu, got)
		}
	}
	// Span hỏng (vị trí ngoài câu, chồng nhau) không làm hàm panic hay cắt sai.
	in.Spans = append(in.Spans, contracts.Span{Kind: contracts.ValueNumber, Start: 3, End: 1}, contracts.Span{Kind: contracts.ValueNumber, Start: 0, End: 999})
	_ = KnowledgeTopic(in)
}

// knowledgePart: phần tri thức của câu HYBRID chỉ gồm vế mang từ khoá của ý định tri thức; không tách được (không vế nào / mọi vế) thì "" (dùng cả câu).
func TestKnowledgePart(t *testing.T) {
	kw := []string{"quy trình", "khi lệch", "bao lâu"}
	for _, c := range []struct{ raw, want string }{
		{"Cầu A tháng 9 kho xuất tổng cộng bao nhiêu lít, rồi quy trình đối soát khi lệch là gì?", "rồi quy trình đối soát khi lệch là gì?"},
		{"EX-03 hôm qua lệch 1,5 lít; theo quy trình thì sao?", "theo quy trình thì sao?"}, // "1,5" không phải chỗ cắt vế
		{"Theo quy trình, EX-03 hôm nay cấp bao nhiêu? Lập biên bản trong bao lâu?", "Theo quy trình, Lập biên bản trong bao lâu?"},
		{"EX-03 hôm nay được cấp bao nhiêu dầu?", ""},                    // không vế nào
		{"Theo quy trình thì khi lệch phải làm gì?", ""},                 // một vế, có từ khoá: cả câu
		{"Quy trình đối soát, khi lệch thì sao?", ""},                    // mọi vế đều có từ khoá
		{"EX-03 hôm nay được cấp bao nhiêu dầu và quy trình là gì?", ""}, // không dấu cắt vế: giữ cả câu (thà như cũ còn hơn cắt sai)
	} {
		if got := knowledgePart(c.raw, kw); got != c.want {
			t.Errorf("knowledgePart(%q) = %q, muốn %q", c.raw, got, c.want)
		}
	}
}
