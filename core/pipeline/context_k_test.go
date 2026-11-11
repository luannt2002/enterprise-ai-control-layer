package pipeline

import (
	"context"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

// Ngữ cảnh trả lời lấy knowledge_k của pack khi có; không đặt thì giữ mặc định của lõi (knowledgeK).
func TestContextKTheoPack(t *testing.T) {
	if k := (&Ask{RT: &tenant.Runtime{Meta: tenant.Meta{KnowledgeK: 6}}}).contextK(); k != 6 {
		t.Errorf("pack đặt 6, được %d", k)
	}
	if k := (&Ask{RT: &tenant.Runtime{}}).contextK(); k != knowledgeK {
		t.Errorf("pack không đặt, được %d, muốn %d", k, knowledgeK)
	}
}

// ghiK: retriever bọc retriever thật, ghi k và cờ WholeTables của TỪNG lượt gọi.
type ghiK struct {
	inner KnowledgeRetriever
	k     []int
	whole []bool
}

func (g *ghiK) Retrieve(ctx context.Context, pr contracts.Principal, q string, k int) ([]contracts.Evidence, error) {
	kq, _ := contracts.KnowledgeQueryFrom(ctx)
	g.k, g.whole = append(g.k, k), append(g.whole, kq.WholeTables)
	return g.inner.Retrieve(ctx, pr, q, k)
}

// Pack đặt knowledge_k 6 + whole_tables: lượt lấy ngữ cảnh TRẢ LỜI nhận k = 6 và cờ cả bảng; mọi lượt DÒ (không cờ) giữ k = knowledgeK.
// Bước dò S4 (KnowledgeProbe) luôn k = knowledgeK, không cờ — kể cả khi pack đặt khoá (nó không đọc pack).
func TestContextKChiChoLuotTraLoi(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.Meta.KnowledgeK, a.RT.Meta.WholeTables = 6, true
	g := &ghiK{inner: a.Deps.Knowledge}
	a.Deps.Knowledge = g
	hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy định, nghỉ phép năm được bao nhiêu ngày một năm?")
	traLoi := 0
	for i, k := range g.k {
		switch {
		case g.whole[i] && k != 6:
			t.Errorf("lượt %d trả lời (cờ cả bảng) nhận k=%d, muốn 6", i, k)
		case !g.whole[i] && k != knowledgeK:
			t.Errorf("lượt %d dò (không cờ) nhận k=%d, muốn %d", i, k, knowledgeK)
		}
		if g.whole[i] {
			traLoi++
		}
	}
	if traLoi == 0 {
		t.Fatalf("không có lượt lấy ngữ cảnh trả lời nào mang cờ cả bảng: k=%v cờ=%v", g.k, g.whole)
	}
	p := &ghiK{inner: a.Deps.Knowledge}
	_, _, _, _ = KnowledgeProbe{Knowledge: p, Name: "sop_question"}.Fallback(context.Background(), contracts.Principal{}, contracts.NormalizedInput{Raw: "nghỉ phép năm"}, intent.Result{})
	if len(p.k) == 0 || p.k[0] != knowledgeK || p.whole[0] {
		t.Errorf("dò S4: k=%v cờ=%v, muốn k=%d không cờ", p.k, p.whole, knowledgeK)
	}
}
