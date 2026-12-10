package pipeline

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

type ghiAnswer struct {
	inner  KnowledgeRetriever
	answer []bool
}

func (g *ghiAnswer) Retrieve(ctx context.Context, pr contracts.Principal, q string, k int) ([]contracts.Evidence, error) {
	kq, _ := contracts.KnowledgeQueryFrom(ctx)
	g.answer = append(g.answer, kq.Answer)
	return g.inner.Retrieve(ctx, pr, q, k)
}

func TestWithAnswerOnlyForAnswerTurn(t *testing.T) {
	a, _ := soTayAsk(t)
	g := &ghiAnswer{inner: a.Deps.Knowledge}
	a.Deps.Knowledge = g
	hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy định, nghỉ phép năm được bao nhiêu ngày một năm?")
	if !slices.Contains(g.answer, true) {
		t.Errorf("route tri thức: không lượt truy xuất nào mang cờ Answer: %v", g.answer)
	}
	g.answer = nil
	if _, _, err := a.Evidence(context.Background(), soTayNguoi(a, "nhan-vien"), "hoi_so_tay", "nghỉ phép năm", 3); err != nil || !slices.Equal(g.answer, []bool{true}) {
		t.Errorf("/v1/evidence: muốn một lượt mang cờ Answer, được %v (lỗi %v)", g.answer, err)
	}
	p := &ghiAnswer{inner: g.inner}
	_, _, _, _ = KnowledgeProbe{Knowledge: p, Name: "hoi_so_tay"}.Fallback(context.Background(), contracts.Principal{}, contracts.NormalizedInput{Raw: "nghỉ phép năm"}, intent.Result{})
	if len(p.answer) == 0 || p.answer[0] {
		t.Errorf("dò S4: muốn một lượt KHÔNG cờ Answer, được %v", p.answer)
	}
}

func TestTraceS6AdjacentChunkFilteredByFloor(t *testing.T) {
	const dong = "sàn từng đoạn loại 1 đoạn khỏi ngữ cảnh (sàn 0.250, tụt dưới 0.00 × điểm đoạn đầu 0.900): E@v1#0 0.200"
	var why traces.Why
	noteExecute(&why, "", contracts.RetrievalReport{Path: "lai, xếp lại", Floored: dong}, nil, 5)
	if !strings.Contains(strings.Join(why.Execute.Rejected, "\n"), dong) {
		t.Errorf("vết S6 thiếu dòng sàn: %q", why.Execute.Rejected)
	}
}
