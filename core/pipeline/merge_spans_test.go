package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

func TestMergeDerivedNumberImplicitPercent(t *testing.T) {
	const hoi = "Theo quy trình, pha 500 g mẫu thì cân bao nhiêu g chất A?"
	for _, dap := range []string{"Với 500 g mẫu: cân 435 g chất A.", "Cân 500 g × 87 % = 435 g chất A."} {
		a := loaiSoAsk(t, true, false, dap, "| Chất A (%) | 87 |\n| Số mẻ thử | 2 |")
		if r := hoiSoTay(t, a, "nhan-vien", "c1", hoi).Response; r.Outcome != contracts.OutcomeResolved {
			t.Errorf("%q: bật number_kinds muốn RESOLVED, được %s %+v", dap, r.Outcome, r.Verdict.Violations)
		}
		a = loaiSoAsk(t, false, false, dap, "| Chất A (%) | 87 |\n| Số mẻ thử | 2 |")
		if r := hoiSoTay(t, a, "nhan-vien", "c1", hoi).Response; r.Outcome != contracts.OutcomeSystemFailure {
			t.Errorf("%q: tắt number_kinds muốn SYSTEM_FAILURE như cũ, được %s", dap, r.Outcome)
		}
	}
}

func TestMergeDerivedNumberRejectsResult0(t *testing.T) {
	a := loaiSoAsk(t, true, true, "Chất C: 2 kg × 3 % = 0 kg.", "Chất C chiếm 3 %.")
	if r := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, mẻ 2 kg mẫu B thì chất C cân bao nhiêu gam").Response; r.Outcome != contracts.OutcomeSystemFailure {
		t.Errorf("muốn SYSTEM_FAILURE, được %s %q", r.Outcome, r.Answer)
	}
}

func TestMergeCodeInSourceName(t *testing.T) {
	a, _ := soTayAsk(t)
	e, err := normalization.Compile(normalization.Lexicon{Codes: []normalization.CodeDef{{Type: "material", Pattern: `(?i)X-?(?P<n>\d{4})`, Format: "X-{n}", Upper: true}}})
	if err != nil {
		t.Fatal(err)
	}
	a.RT.Normalizer = e
	a.Deps.Knowledge = khoDoan{doanBang("DOAN-1", "Phiếu X1234", "| Liều dùng (%) | 0,3 |")}
	for dap, want := range map[string]contracts.Outcome{
		"X-1234 dùng 0,3 %.":       contracts.OutcomeResolved,
		"X-1235 dùng 0,3 %.":       contracts.OutcomeSystemFailure,
		"X-1234 dùng 1234 gam/m2.": contracts.OutcomeSystemFailure,
	} {
		a.Deps.Model = modelCauSan{cau: dap, ten: "gia"}
		if r := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, liều dùng của chất này là gì").Response; r.Outcome != want {
			t.Errorf("%q: muốn %s, được %s %+v", dap, want, r.Outcome, r.Verdict.Violations)
		}
	}
}

type khoGhi struct {
	ev []contracts.Evidence
	kq *contracts.KnowledgeQuery
}

func (k khoGhi) Retrieve(ctx context.Context, _ contracts.Principal, _ string, _ int) ([]contracts.Evidence, error) {
	if q, ok := contracts.KnowledgeQueryFrom(ctx); ok && q.Answer {
		*k.kq = q
	}
	return k.ev, nil
}

func TestMergeAskTurnWithExtraTableAndLabelReference(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.Meta.WholeTables, a.RT.Meta.TableSlots, a.RT.Meta.AdjacentChunks, a.RT.Meta.ReferencePrefixes = true, 2, 1, []string{"VN-"}
	var kq contracts.KnowledgeQuery
	a.Deps.Knowledge = khoGhi{ev: []contracts.Evidence{doanBang("VN-A", "Đồ án nhóm khác", "| Hàm rắn mẫu (%) | 28,8 |")}, kq: &kq}
	a.Deps.Model = modelCauSan{cau: "Hàm rắn 28,8 %.", ten: "gia"}
	r := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, mẫu hàm rắn bao nhiêu").Response
	if kq.TableSlots != 2 || kq.AdjacentChunks != 1 || !kq.WholeTables {
		t.Errorf("lượt hỏi phải đưa cờ của pack vào truy xuất ngữ cảnh trả lời, được %+v", kq)
	}
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, ReferenceLabel) {
		t.Errorf("câu giao dẫn đoạn tham khảo phải mang nhãn %q: %s %q", ReferenceLabel, r.Outcome, r.Answer)
	}
}

type khoGhiCau struct{ q *[]string }

func (k khoGhiCau) Retrieve(_ context.Context, _ contracts.Principal, q string, _ int) ([]contracts.Evidence, error) {
	*k.q = append(*k.q, q)
	return nil, nil
}

func TestMergeReturnTableCodeChuan(t *testing.T) {
	rt, err := tenant.Load("../../tenants/construction/pack")
	if err != nil {
		t.Fatal(err)
	}
	var qs []string
	a := &Ask{RT: rt, Deps: Deps{Knowledge: khoGhiCau{&qs}}}
	pr := contracts.Principal{ID: "u-d", TenantID: contracts.TenantID(rt.Meta.Tenant), Kind: contracts.PrincipalUser, Roles: []string{"director"}}
	const cau = "phiếu px123 xuất gì"
	if _, _, err := a.Evidence(context.Background(), pr, "sop_question", cau, 3); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	probe := KnowledgeProbe{Knowledge: khoGhiCau{&qs}, Name: "sop_question", MinCover: ProbeMinCover}
	if _, err := a.fallbackIntent(context.Background(), now, pr, rt.Normalizer.Normalize(cau, normalization.Options{Now: now}), intent.Result{}, probe); err != nil {
		t.Fatal(err)
	}
	if len(qs) != 2 || !strings.Contains(qs[0], "PX-123") || !strings.Contains(qs[1], "PX-123") {
		t.Errorf("câu tra của /v1/evidence và của bước dò phải mang mã dạng chuẩn PX-123, được %q", qs)
	}
}

func TestMergeCoverageViaCodeOfQuery(t *testing.T) {
	rt, err := tenant.Load("../../tenants/construction/pack")
	if err != nil {
		t.Fatal(err)
	}
	in := rt.Normalizer.Normalize("phiếu px123 ghi gì vậy, giải thích kỹ giúp em với mọi người", normalization.Options{Now: time.Now()})
	ok, _, why, _ := KnowledgeProbe{Knowledge: truyDoan{"Phiếu PX-123 xuất 200 lít dầu cho máy đào."}, Name: "sop_question", MinCover: ProbeMinCover}.
		Fallback(context.Background(), contracts.Principal{}, in, intent.Result{})
	if !ok || !strings.Contains(why, "qua mã / số hiệu") {
		t.Errorf("đoạn mang đúng mã PX-123 + từ \"phiếu\": phải đủ độ phủ qua mã, được %v %q", ok, why)
	}
}
