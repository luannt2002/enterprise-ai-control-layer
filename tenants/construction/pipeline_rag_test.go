package construction_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

func sopBan(v int, status, from, to, han string) rag.Document {
	return rag.Document{ID: "SOP-FUEL-01", Tenant: "abc-infra", Title: "Quy trình xử lý chênh lệch nhiên liệu",
		ACL: []string{"director", "site_engineer"}, Version: v, Status: status, EffectiveFrom: from, EffectiveTo: to,
		Body: "1. Khi lượng xuất kho và lượng tiêu thụ đo được lệch quá dung sai, tổ trưởng kho lập biên bản đối soát trong vòng " + han + ".\n" +
			"2. Kế toán chỉ đối chiếu hoá đơn sau khi biên bản đối soát được ký."}
}

func newAskPhienBan(t *testing.T, docs ...rag.Document) (*pipeline.Ask, *models.Extractive) {
	t.Helper()
	a, m := newAsk(t), &models.Extractive{}
	ix := rag.NewMemoryIndex("abc-infra", docs)
	ix.Now = func() time.Time { return time.Date(2026, 10, 20, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600)) }
	a.Deps.Knowledge, a.Deps.Model = ix, m
	return a, m
}

const cauQuyTrinh = "Quy trình xử lý chênh lệch nhiên liệu là gì?"
const cauGhep = "EX-03 hôm nay được cấp bao nhiêu dầu, và theo quy trình thì khi lệch phải làm gì?"

func TestRAGPhienBanTraBanHieuLuc(t *testing.T) {
	a, m := newAskPhienBan(t, sopBan(1, rag.StatusApproved, "2025-01-01", "2026-03-01", "24 giờ"), sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	r := ask(t, a, user("director", ""), cauQuyTrinh).Response
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "48 giờ") || strings.Contains(r.Answer, "24 giờ") || m.Calls() != 1 {
		t.Errorf("muốn trích v2 (48 giờ), được %s → %q (model %d)", r.Outcome, r.Answer, m.Calls())
	}
	if len(r.Citations) == 0 || r.Citations[0].Source.DocumentVersion != 2 {
		t.Errorf("trích dẫn phải mang bản 2: %+v", r.Citations)
	}
}

func TestRAGVersionConflict(t *testing.T) {
	a, m := newAskPhienBan(t, sopBan(1, rag.StatusApproved, "2025-01-01", "", "24 giờ"), sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	r := ask(t, a, user("director", ""), cauQuyTrinh).Response
	if r.Outcome != contracts.OutcomeSourceConflict || m.Calls() != 0 {
		t.Errorf("muốn SOURCE_CONFLICT, 0 lời gọi model; được %s, %d → %q", r.Outcome, m.Calls(), r.Answer)
	}
	for _, s := range []string{"Quy trình xử lý chênh lệch nhiên liệu", "v1, v2", "xác nhận"} {
		if !strings.Contains(r.Answer, s) {
			t.Errorf("thiếu %q trong %q", s, r.Answer)
		}
	}
	for _, s := range []string{"24 giờ", "48 giờ", "đã chuyển"} {
		if strings.Contains(r.Answer, s) {
			t.Errorf("không được có %q trong %q", s, r.Answer)
		}
	}
}

func TestRAGVersionWithoutVersionDiffLuc(t *testing.T) {
	a, m := newAskPhienBan(t, sopBan(1, rag.StatusApproved, "2025-01-01", "2026-03-01", "24 giờ"), sopBan(2, rag.StatusNeedsReview, "2026-03-01", "", "48 giờ"))
	r := ask(t, a, user("director", ""), cauQuyTrinh).Response
	if r.Outcome != contracts.OutcomeInsufficientEvidence || m.Calls() != 0 || !strings.Contains(r.Answer, "v1, v2") || strings.Contains(r.Answer, "24 giờ") {
		t.Errorf("muốn INSUFFICIENT_EVIDENCE nêu v1, v2, không trích bản cũ; được %s → %q", r.Outcome, r.Answer)
	}
}

func TestRAGHybridGiuPhanSo(t *testing.T) {
	a, m := newAskPhienBan(t, sopBan(1, rag.StatusApproved, "2025-01-01", "", "24 giờ"), sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	r := ask(t, a, user("director", ""), cauGhep).Response
	if r.Route != contracts.RouteHybrid || r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "3.850") || !strings.Contains(r.Answer, "xác nhận") || m.Calls() != 0 {
		t.Errorf("HYBRID + xung đột: muốn số 3.850 + câu xung đột, 0 model; được %s/%s → %q", r.Route, r.Outcome, r.Answer)
	}
	a.Deps.Knowledge = loiTruyXuat{}
	r = ask(t, a, user("director", ""), cauGhep).Response
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "3.850") || !strings.Contains(r.Answer, "chưa tra được") {
		t.Errorf("HYBRID + lỗi truy xuất: muốn giữ 3.850 và báo phần quy trình chưa tra được, được %s → %q", r.Outcome, r.Answer)
	}
	if strings.Contains(r.Answer, "Chưa có tài liệu") {
		t.Errorf("lỗi hệ thống không được giả làm 'không có tài liệu': %q", r.Answer)
	}

	if _, err := a.Handle(context.Background(), user("director", ""), contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: cauQuyTrinh}); err == nil {
		t.Errorf("RAG thuần + lỗi truy xuất: muốn lỗi")
	}
}

type loiTruyXuat struct{}

func (loiTruyXuat) Retrieve(context.Context, contracts.Principal, string, int) ([]contracts.Evidence, error) {
	return nil, errors.New("chỉ mục không trả lời")
}

func TestRAGHybridModelLoi(t *testing.T) {
	a, _ := newAskPhienBan(t, sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	a.Deps.Model = modelLoi{}
	r := ask(t, a, user("director", ""), cauGhep).Response
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "3.850") || !strings.Contains(r.Answer, "chưa tra được") {
		t.Errorf("HYBRID + model lỗi: muốn giữ 3.850, được %s → %q", r.Outcome, r.Answer)
	}
	if _, err := a.Handle(context.Background(), user("director", ""), contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: cauQuyTrinh}); err == nil {
		t.Errorf("RAG thuần + model lỗi: muốn lỗi")
	}
}

func TestRAGModelReject(t *testing.T) {
	a, _ := newAskPhienBan(t, sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	a.Deps.Model = modelTuChoi{}
	r := ask(t, a, user("director", ""), cauQuyTrinh).Response
	if r.Outcome != contracts.OutcomeInsufficientEvidence || len(r.Citations) != 0 || strings.Contains(r.Answer, "48 giờ") {
		t.Errorf("model từ chối: muốn INSUFFICIENT_EVIDENCE, không trích dẫn; được %s → %q %+v", r.Outcome, r.Answer, r.Citations)
	}
	r = ask(t, a, user("director", ""), cauGhep).Response
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "3.850") || strings.Contains(r.Answer, "48 giờ") {
		t.Errorf("HYBRID + model từ chối: muốn giữ 3.850, bỏ phần quy trình; được %s → %q", r.Outcome, r.Answer)
	}

	for name, m := range map[string]models.Gateway{"văn xuôi": modelVanXuoi{}, "rỗng không cờ": modelRong{}} {
		a.Deps.Model = m
		if r := ask(t, a, user("director", ""), cauQuyTrinh).Response; r.Outcome != contracts.OutcomeSystemFailure {
			t.Errorf("%s: muốn S9 chặn (SYSTEM_FAILURE), được %s → %q", name, r.Outcome, r.Answer)
		}
	}
}

type modelRong struct{}

func (modelRong) Generate(context.Context, models.Request) (contracts.Draft, error) {
	return contracts.Draft{Model: "gia"}, nil
}

type modelTuChoi struct{}

func (modelTuChoi) Generate(context.Context, models.Request) (contracts.Draft, error) {
	return contracts.Draft{Model: "gia", Refused: true}, nil
}

type modelVanXuoi struct{}

func (modelVanXuoi) Generate(context.Context, models.Request) (contracts.Draft, error) {
	return contracts.Draft{Text: "Lập biên bản trong 48 giờ.", Model: "gia"}, nil
}

type modelLoi struct{}

func (modelLoi) Generate(context.Context, models.Request) (contracts.Draft, error) {
	return contracts.Draft{}, errors.New("model hết giờ")
}

func TestRAGDateHoiAndScopeFromTurn(t *testing.T) {
	a, m := newAsk(t), &models.Extractive{}
	ban1 := sopBan(1, rag.StatusApproved, "2025-01-01", "2026-03-01", "24 giờ")
	ban2 := sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ")
	ban1.Scope, ban2.Scope = []string{"PRJ-A"}, []string{"PRJ-A"}
	ix := rag.NewMemoryIndex("abc-infra", []rag.Document{ban1, ban2})
	ix.Now = func() time.Time { return time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC) }
	ix.InScope = func(contracts.Principal, []string) bool { return false }
	a.Deps.Knowledge, a.Deps.Model = ix, m
	a.Deps.Now = func() time.Time { return time.Date(2025, 6, 1, 9, 0, 0, 0, time.FixedZone("ICT", 7*3600)) }

	if r := ask(t, a, user("director", ""), cauQuyTrinh).Response; !strings.Contains(r.Answer, "24 giờ") || strings.Contains(r.Answer, "48 giờ") {
		t.Errorf("director ngày 01/06/2025: muốn trích v1 (24 giờ), được %s → %q", r.Outcome, r.Answer)
	}
	if r := ask(t, a, user("site_engineer", "PRJ-A"), cauQuyTrinh).Response; !strings.Contains(r.Answer, "24 giờ") {
		t.Errorf("site_engineer phạm vi PRJ-A: muốn trích v1, được %s → %q", r.Outcome, r.Answer)
	}

	if r := ask(t, a, user("site_engineer", "PRJ-B"), cauQuyTrinh).Response; r.Outcome == contracts.OutcomeResolved || strings.Contains(r.Answer, "giờ") {
		t.Errorf("site_engineer phạm vi PRJ-B không được thấy tài liệu PRJ-A: %s → %q", r.Outcome, r.Answer)
	}
}

func TestRAGScopeSameRoleDateTenantReplay(t *testing.T) {
	a, m := newAsk(t), &models.Extractive{}
	ban1 := sopBan(1, rag.StatusApproved, "2025-01-01", "2026-03-01", "24 giờ")
	ban2 := sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ")
	ban1.Scope, ban2.Scope = []string{"PRJ-A"}, []string{"PRJ-A"}
	a.Deps.Knowledge, a.Deps.Model = rag.NewMemoryIndex("abc-infra", []rag.Document{ban1, ban2}), m

	a.Deps.Now = func() time.Time { return time.Date(2025, 6, 1, 9, 0, 0, 0, time.UTC) }
	haiVai := contracts.Principal{ID: "u-hai-vai", TenantID: "abc-infra", Kind: contracts.PrincipalUser,
		Roles: []string{"accountant", "site_engineer"}, Attributes: map[string]string{"entity_scope": "PRJ-B"}}
	if r := ask(t, a, haiVai, cauQuyTrinh).Response; r.Outcome == contracts.OutcomeResolved || strings.Contains(r.Answer, "giờ") {
		t.Errorf("accountant + site_engineer phạm vi PRJ-B thấy tài liệu PRJ-A nhờ mượn scope của accountant: %s → %q", r.Outcome, r.Answer)
	}

	a.Deps.Now = func() time.Time { return time.Date(2026, 2, 28, 20, 0, 0, 0, time.UTC) }
	if r := ask(t, a, user("director", ""), cauQuyTrinh).Response; !strings.Contains(r.Answer, "48 giờ") {
		t.Errorf("20:00 UTC 28/02 là 01/03 ở ICT: muốn v2 (48 giờ), được %s → %q", r.Outcome, r.Answer)
	}

	a.Deps.Now = func() time.Time { return time.Date(2025, 6, 1, 9, 0, 0, 0, time.UTC) }
	d := ask(t, a, user("director", ""), cauQuyTrinh).Decision
	later := *a
	later.Deps.Now = func() time.Time { return time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC) }
	if diff, err := later.Replay(context.Background(), d); err != nil || len(diff) != 0 {
		t.Errorf("phát lại lượt tri thức ngày 01/06/2025: lệch %v (lỗi %v) — phải dùng ngày đã ghi", diff, err)
	}
}

func TestRAGNoAnswerTableChunkLacDe(t *testing.T) {
	docs, err := rag.LoadMarkdown("knowledge/s7/kho", "abc-infra")
	if err != nil {
		t.Fatal(err)
	}
	a, m := newAsk(t), &models.Extractive{}
	a.Deps.Knowledge, a.Deps.Model = rag.NewMemoryIndex("abc-infra", docs), m
	for _, q := range []string{"thủ tục xin giấy phép xây dựng gồm những gì?", "quy trình xin nghỉ phép năm như thế nào?"} {
		if r := ask(t, a, user("director", ""), q).Response; r.Outcome != contracts.OutcomeInsufficientEvidence || m.Calls() != 0 {
			t.Errorf("%q: muốn INSUFFICIENT_EVIDENCE, 0 lời gọi model; được %s → %q", q, r.Outcome, r.Answer)
		}
	}

	if r := ask(t, a, user("director", ""), "khi chênh lệch nhiên liệu thì bao lâu phải lập biên bản đối soát?").Response; r.Outcome != contracts.OutcomeResolved {
		t.Errorf("câu có đáp án phải RESOLVED, được %s → %q", r.Outcome, r.Answer)
	}
}

func TestRAGTraceViSaoWhenNoticeAndError(t *testing.T) {
	a, _ := newAskPhienBan(t, sopBan(1, rag.StatusApproved, "2025-01-01", "", "24 giờ"), sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	ctx := ask(t, a, user("director", ""), cauQuyTrinh).Decision.Why.Context
	if s := strings.Join(ctx.Reasons, " | "); !strings.Contains(s, "version_conflict") || !strings.Contains(s, "v1") || !strings.Contains(s, "v2") {
		t.Errorf("thông báo xung đột phiên bản: vết S7 phải nêu loại thông báo và các bản, được %q", s)
	}
	a.Deps.Knowledge = loiTruyXuat{}
	ctx = ask(t, a, user("director", ""), cauGhep).Decision.Why.Context
	if s := strings.Join(ctx.Reasons, " | "); !strings.Contains(s, "truy xuất lỗi") {
		t.Errorf("HYBRID + lỗi truy xuất: vết S7 phải nói phần quy trình bị bỏ vì lỗi, được %q", s)
	}
}
