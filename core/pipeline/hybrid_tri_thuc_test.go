package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/simulations/fixtures"
)

// congTrinhHoi dựng luồng hỏi của pack cầu đường (danh mục + fact mẫu) trên kho tài liệu docs, hỏi câu cau bằng vai giám đốc lúc now.
func congTrinhHoi(t *testing.T, now time.Time, cau string, docs ...rag.Document) (Outcome, *models.Extractive) {
	t.Helper()
	rt, err := tenant.Load("../../tenants/construction/pack")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := fixtures.LoadDirectory("../../tenants/construction/seed/entities.yaml")
	if err != nil {
		t.Fatal(err)
	}
	facts, err := fixtures.LoadFacts("../../tenants/construction/seed/facts.yaml", rt, dir)
	if err != nil {
		t.Fatal(err)
	}
	m := &models.Extractive{}
	a := &Ask{RT: rt, Deps: Deps{Directory: dir, Facts: facts, Knowledge: rag.NewMemoryIndex("abc-infra", docs), Model: m, Now: func() time.Time { return now }}}
	pr := contracts.Principal{ID: "u-director", TenantID: "abc-infra", Kind: contracts.PrincipalUser, Roles: []string{"director"}}
	out, err := a.Handle(context.Background(), pr, contracts.AskRequest{ConversationID: "c1", MessageID: "m1", Text: cau})
	if err != nil {
		t.Fatal(err)
	}
	return out, m
}

func sopNhienLieu(v int, from, to, body string) rag.Document {
	return rag.Document{ID: "SOP-FUEL-01", Tenant: "abc-infra", Title: "Quy trình xử lý chênh lệch nhiên liệu", ACL: []string{"director"}, Version: v,
		Status: rag.StatusApproved, EffectiveFrom: from, EffectiveTo: to, Body: body}
}

// Câu truy xuất của phần tri thức trong câu HYBRID chỉ gồm vế mang ý định tri thức. Đưa cả câu làm chủ đề thì chữ của vế số liệu ("tổng cộng", "lít",
// "cấp"…) bị chỉ mục đếm là từ ngoài kho, phần quy trình im oan ("Chưa có tài liệu…") dù tài liệu nói đúng điều được hỏi.
func TestHybridTriThucChiVeTriThuc(t *testing.T) {
	out, m := congTrinhHoi(t, time.Date(2026, 10, 19, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600)),
		"EX-03 hôm nay được cấp tổng cộng bao nhiêu lít dầu, rồi quy trình đối soát khi lệch là gì?",
		sopNhienLieu(1, "2025-01-01", "", "1. Khi lượng xuất kho và lượng tiêu thụ đo được của một máy lệch nhau quá dung sai trong một ngày, tổ trưởng kho lập biên bản đối soát trong vòng 24 giờ.\n"+
			"2. Phiếu xuất kho là chứng từ có thẩm quyền cho lượng xuất; số báo cáo hiện trường chỉ dùng để tham khảo.\n"+
			"4. Kế toán chỉ đối chiếu hoá đơn sau khi biên bản đối soát được ký."))
	r := out.Response
	if r.Route != contracts.RouteHybrid || r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "3.850") || !strings.Contains(r.Answer, "biên bản đối soát") || m.Calls() != 1 {
		t.Fatalf("muốn HYBRID: số 3.850 + đoạn quy trình, 1 lời gọi model; được %s/%s, %d lời gọi → %q", r.Route, r.Outcome, m.Calls(), r.Answer)
	}
	if ex := strings.Join(out.Decision.Why.Execute.Reasons, "\n"); !strings.Contains(ex, "chỉ vế mang từ khoá của ý định sop_question") {
		t.Errorf("vết S6 phải nói phần tri thức chỉ lấy vế nào: %q", ex)
	}
}

// Mốc người hỏi nêu quyết bản tài liệu, kể cả khi mốc nằm ở VẾ SỐ LIỆU của câu HYBRID (vế tri thức chỉ đổi câu truy xuất): hỏi ngày 19/10 thì trích bản
// hiệu lực ngày 19/10 (48 giờ), không phải bản của hôm nay (24 giờ), và câu giao nói rõ đã trả theo mốc nào.
func TestHybridTriThucTheoMocCauHoi(t *testing.T) {
	v1 := sopNhienLieu(1, "2025-01-01", "2026-10-20", "1. Khi lượng xuất kho và lượng tiêu thụ đo được của một máy lệch nhau quá dung sai, tổ trưởng kho lập biên bản đối soát trong vòng 48 giờ.")
	v2 := sopNhienLieu(2, "2026-10-20", "", "1. Khi lượng xuất kho và lượng tiêu thụ đo được của một máy lệch nhau quá dung sai, tổ trưởng kho lập biên bản đối soát trong vòng 24 giờ.")
	out, _ := congTrinhHoi(t, time.Date(2026, 10, 25, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600)),
		"EX-03 ngày 19/10/2026 được cấp tổng cộng bao nhiêu lít dầu, rồi quy trình đối soát khi lệch là gì?", v1, v2)
	r := out.Response
	if r.Route != contracts.RouteHybrid || !strings.Contains(r.Answer, "3.850") || !strings.Contains(r.Answer, "48 giờ") || strings.Contains(r.Answer, "24 giờ") {
		t.Fatalf("muốn HYBRID trích bản ngày 19/10 (48 giờ); được %s/%s → %q", r.Route, r.Outcome, r.Answer)
	}
	if !strings.Contains(r.Answer, "Theo mốc “19/10/2026” trong câu hỏi") {
		t.Errorf("câu giao phải nói đã trả theo mốc của câu hỏi: %q", r.Answer)
	}
}
