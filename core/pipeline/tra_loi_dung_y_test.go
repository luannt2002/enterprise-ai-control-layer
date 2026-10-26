package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

// soTayAsk dựng luồng hỏi trên ví dụ kho tri thức trung tính (examples/01-knowledge-base: pack chỉ có tài liệu, sổ tay quy trình giả lập), model tất định
// trả nguyên văn đoạn đầu. Ngày hỏi: bản 2 của quy trình nghỉ phép đang hiệu lực.
func soTayAsk(t *testing.T) (*Ask, *models.Extractive) {
	t.Helper()
	rt, err := tenant.Load("../../examples/01-knowledge-base/pack")
	if err != nil {
		t.Fatalf("nạp pack: %v", err)
	}
	docs, err := rag.LoadMarkdown("../../examples/01-knowledge-base/docs", rt.Meta.Tenant)
	if err != nil {
		t.Fatalf("nạp tài liệu: %v", err)
	}
	m := &models.Extractive{}
	now := time.Date(2026, 10, 20, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	return &Ask{RT: rt, Deps: Deps{Directory: entityresolution.MemoryDirectory{}, Facts: sourceoftruth.MemoryStore{},
		Knowledge: rag.NewMemoryIndex(rt.Meta.Tenant, docs), Model: m, Now: func() time.Time { return now }}}, m
}

func soTayNguoi(a *Ask, vai string) contracts.Principal {
	return contracts.Principal{ID: "u-" + vai, TenantID: contracts.TenantID(a.RT.Meta.Tenant), Kind: contracts.PrincipalUser, Roles: []string{vai}}
}

func hoiSoTay(t *testing.T, a *Ask, vai, conv, cau string) Outcome {
	t.Helper()
	out, err := a.Handle(context.Background(), soTayNguoi(a, vai), contracts.AskRequest{ConversationID: conv, MessageID: "m-" + cau, Text: cau})
	if err != nil {
		t.Fatalf("%q: %v", cau, err)
	}
	return out
}

// B1: câu hỏi đòi "bao nhiêu ngày MỘT NĂM" mà đoạn truy xuất được chỉ nói "gửi đơn trước 5 ngày làm việc" — trả lời câu KHÁC. Không đoạn nào
// mang kỳ "năm" ⇒ INSUFFICIENT_EVIDENCE với đúng câu "không có" của pack, model không được gọi, vết S7 kể đoạn bị loại vì sao.
func TestKnowledgeDoanKhongMangDieuCauHoiDoi(t *testing.T) {
	a, m := soTayAsk(t)
	out := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy định, nghỉ phép năm được bao nhiêu ngày một năm?")
	if out.Response.Outcome != contracts.OutcomeInsufficientEvidence || out.Response.Answer != a.RT.Templates["no_knowledge"] || len(out.Response.Citations) != 0 {
		t.Fatalf("muốn INSUFFICIENT_EVIDENCE + câu no_knowledge, không trích dẫn; được %s %q %v", out.Response.Outcome, out.Response.Answer, out.Response.Citations)
	}
	if m.Calls() != 0 {
		t.Errorf("không đoạn nào trả lời được thì không gọi model, đã gọi %d lần", m.Calls())
	}
	ctxRej := strings.Join(out.Decision.Why.Context.Rejected, "\n")
	if !strings.Contains(ctxRej, "QT-NGHI-PHEP@v2#0") || !strings.Contains(ctxRej, "kỳ năm") {
		t.Errorf("S7 phải kể đoạn bị loại và điều câu hỏi đòi mà đoạn không mang: %q", out.Decision.Why.Context.Rejected)
	}
	if gen := strings.Join(out.Decision.Why.Generate.Reasons, "\n"); !strings.Contains(gen, "không đoạn nào") {
		t.Errorf("S8 phải nói lý do thoát sớm: %q", out.Decision.Why.Generate.Reasons)
	}
}

// B1 không chặn oan: câu đang trả lời đúng vẫn RESOLVED. Câu "bao lâu": hai đoạn gần ngang điểm thì đoạn nêu khoảng thời gian
// thắng ("nghỉ phép … báo trước bao lâu"); đoạn đầu bỏ xa thì giữ nguyên ("nghỉ ốm … báo trước bao lâu" không được đổi sang đoạn nghỉ phép có số).
func TestKnowledgeDoanMangDuGiuNguyen(t *testing.T) {
	a, _ := soTayAsk(t)
	for _, c := range []struct{ vai, cau, chua string }{
		{"nhan-vien", "Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?", "5 ngày làm việc"},
		{"quan-tri", "Mật khẩu tài khoản quản trị phải đổi sau bao nhiêu ngày?", "90 ngày"},
		{"nhan-vien", "Theo quy trình nghỉ phép, nghỉ ốm đột xuất thì báo ai?", "trưởng nhóm"},
		{"nhan-vien", "Theo quy trình mua sắm, khoản mua trên 50 triệu đồng do ai phê duyệt?", "Giám đốc điều hành"},
		{"nhan-vien", "Nghỉ phép phải báo trước bao lâu?", "5 ngày làm việc"},
		{"nhan-vien", "Nghỉ ốm đột xuất phải báo trước bao lâu?", "trong buổi sáng của ngày nghỉ"},
	} {
		out := hoiSoTay(t, a, c.vai, "c1", c.cau)
		if out.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(out.Response.Answer, c.chua) {
			t.Errorf("%q: muốn RESOLVED chứa %q, được %s %q", c.cau, c.chua, out.Response.Outcome, out.Response.Answer)
		}
	}
}

// B4: câu tri thức nêu ĐÚNG MỘT mốc thời gian đã qua ("Năm 2025, …") thì hỏi tài liệu theo bản hiệu lực ở cuối mốc đó, vết S6 nói ngày hỏi tài
// liệu và mốc; mốc chưa qua ("năm nay"), nhiều mốc, hay không mốc: hôm nay như cũ.
func TestKnowledgeMocThoiGian(t *testing.T) {
	a, _ := soTayAsk(t)
	for _, c := range []struct {
		cau, chua string
		ban       int
		vet       bool
	}{
		{"Năm 2025, quy trình nghỉ phép phải gửi đơn trước bao lâu?", "3 ngày làm việc", 1, true},
		{"Năm nay, quy trình nghỉ phép phải gửi đơn trước bao lâu?", "5 ngày làm việc", 2, false},
		{"Năm 2024 hay năm 2025, quy trình nghỉ phép phải gửi đơn trước bao lâu?", "5 ngày làm việc", 2, false},
		{"Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?", "5 ngày làm việc", 2, false},
	} {
		out := hoiSoTay(t, a, "nhan-vien", "c1", c.cau)
		r := out.Response
		if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, c.chua) || len(r.Citations) == 0 || r.Citations[0].Source.DocumentVersion != c.ban {
			t.Errorf("%q: muốn RESOLVED chứa %q, trích bản %d; được %s %q %+v", c.cau, c.chua, c.ban, r.Outcome, r.Answer, r.Citations)
		}
		if got := strings.Contains(strings.Join(out.Decision.Why.Execute.Reasons, "\n"), "ngày hỏi tài liệu"); got != c.vet {
			t.Errorf("%q: vết S6 nói ngày hỏi tài liệu = %v, muốn %v: %q", c.cau, got, c.vet, out.Decision.Why.Execute.Reasons)
		}
	}
}
