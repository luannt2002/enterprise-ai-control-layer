package pipeline

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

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

	in.Spans = append(in.Spans, contracts.Span{Kind: contracts.ValueNumber, Start: 3, End: 1}, contracts.Span{Kind: contracts.ValueNumber, Start: 0, End: 999})
	_ = KnowledgeTopic(in)
}

func TestKnowledgePart(t *testing.T) {
	kw := []string{"quy trình", "khi lệch", "bao lâu"}
	for _, c := range []struct{ raw, want string }{
		{"Cầu A tháng 9 kho xuất tổng cộng bao nhiêu lít, rồi quy trình đối soát khi lệch là gì?", "rồi quy trình đối soát khi lệch là gì?"},
		{"EX-03 hôm qua lệch 1,5 lít; theo quy trình thì sao?", "theo quy trình thì sao?"},
		{"Theo quy trình, EX-03 hôm nay cấp bao nhiêu? Lập biên bản trong bao lâu?", "Theo quy trình, Lập biên bản trong bao lâu?"},
		{"EX-03 hôm nay được cấp bao nhiêu dầu?", ""},
		{"Theo quy trình thì khi lệch phải làm gì?", ""},
		{"Quy trình đối soát, khi lệch thì sao?", ""},
		{"EX-03 hôm nay được cấp bao nhiêu dầu và quy trình là gì?", ""},
	} {
		if got := knowledgePart(c.raw, kw); got != c.want {
			t.Errorf("knowledgePart(%q) = %q, muốn %q", c.raw, got, c.want)
		}
	}
}
