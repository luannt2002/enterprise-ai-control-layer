package pipeline

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/simulations/fixtures"
)

func vetAsk(t *testing.T) *Ask {
	t.Helper()
	rt, err := tenant.Load("../../tenants/construction/pack")
	if err != nil {
		t.Fatalf("nạp pack: %v", err)
	}
	dir, err := fixtures.LoadDirectory("../../tenants/construction/seed/entities.yaml")
	if err != nil {
		t.Fatalf("nạp danh mục: %v", err)
	}
	facts, err := fixtures.LoadFacts("../../tenants/construction/seed/facts.yaml", rt, dir)
	if err != nil {
		t.Fatalf("nạp fact: %v", err)
	}
	now := time.Date(2026, 10, 19, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	return &Ask{RT: rt, Deps: Deps{Directory: dir, Facts: facts, Now: func() time.Time { return now }, DataVersion: "seed-test",
		Knowledge: rag.NewMemoryIndex("abc-infra", []rag.Document{{ID: "SOP-FUEL-01", Tenant: "abc-infra", Title: "Quy trình xử lý chênh lệch nhiên liệu",
			ACL: []string{"director"}, Body: "1. Khi lượng xuất kho và lượng tiêu thụ đo được lệch quá dung sai, tổ trưởng kho lập biên bản đối soát trong vòng 24 giờ."}}),
		Model: &models.Extractive{}}}
}

var vetDirector = contracts.Principal{ID: "u-dir", TenantID: "abc-infra", Kind: contracts.PrincipalUser, Roles: []string{"director"}}

func vetTurn(t *testing.T, a *Ask, pr contracts.Principal, q string) (Outcome, traces.Record) {
	t.Helper()
	out, err := a.Handle(context.Background(), pr, contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: q})
	if err != nil {
		t.Fatalf("%q: %v", q, err)
	}
	return out, traces.NewRecord(traces.Turn{Decision: out.Decision, Spans: out.Spans, TotalMs: out.TotalMs, UnaccountedMs: out.UnaccountedMs, Plan: out.Plan, Response: out.Response})
}

func vetStep(t *testing.T, rec traces.Record, stage string) traces.Step {
	t.Helper()
	for _, s := range rec.Steps {
		if s.Stage == stage {
			return s
		}
	}
	t.Fatalf("bản ghi không có bước %s", stage)
	return traces.Step{}
}

func cutAnswer(n int) func(*contracts.AskResponse) {
	return func(r *contracts.AskResponse) {
		if rs := []rune(r.Answer); len(rs) > n {
			r.Answer = string(rs[:n]) + "…"
		}
	}
}

func TestTraceS10QueryGiaoIsTrimBeforeDecisionThenS10IsStepLechStartMoney(t *testing.T) {
	for _, c := range []struct {
		name, q string
		cut     int
		route   contracts.RouteKind
	}{
		{"route tri thức: câu giao bọc bản nháp", "Quy trình xử lý chênh lệch nhiên liệu là gì?", 120, contracts.RouteRAG},
		{"route số liệu: câu giao chính là bản nháp mẫu câu", "RL-02 hôm nay được cấp bao nhiêu lít dầu?", 30, contracts.RouteSQLQuery},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := vetAsk(t)

			healthy, hrec := vetTurn(t, a, vetDirector, c.q)
			if healthy.Plan.Route != c.route || vetStep(t, hrec, "S10").Status != traces.StatusOK || !strings.Contains(traces.FormatTable(hrec), "Không có bước lệch.") {
				t.Fatalf("tiền đề: lượt khoẻ route %s phải không có bước lệch:\n%s", healthy.Plan.Route, traces.FormatTable(hrec))
			}
			if utf8.RuneCountInString(healthy.Response.Answer) <= c.cut+1 {
				t.Fatalf("tiền đề: câu giao %q phải dài hơn %d ký tự để lỗi gieo có tác dụng", healthy.Response.Answer, c.cut+1)
			}

			a.beforeDecision = cutAnswer(c.cut)
			out, rec := vetTurn(t, a, vetDirector, c.q)
			ans := out.Decision.Answer
			if n := utf8.RuneCountInString(ans); n != c.cut+1 || !strings.HasSuffix(ans, "…") || out.Response.Answer != ans {
				t.Fatalf("tiền đề: lỗi gieo phải cắt câu giao còn %d ký tự ở CẢ Decision lẫn Response, được %d ký tự: %q", c.cut+1, n, ans)
			}
			s10, table := vetStep(t, rec, "S10"), traces.FormatTable(rec)

			want := "câu giao: " + strconv.Itoa(utf8.RuneCountInString(ans)) + " ký tự · băm " + sha12(ans)
			if !strings.Contains(s10.Reason, want) {
				t.Errorf("S10 phải mang dấu vân tay của câu giao đã chốt %q:\n  %s", want, s10.Reason)
			}
			if !strings.Contains(s10.Reason, "câu giao KHÔNG chứa nguyên văn bản nháp ở S8") || strings.Contains(s10.Reason, "trùng bản nháp ở S8") {
				t.Errorf("S10 phải nói câu giao KHÔNG chứa bản nháp đã qua S9, không được khẳng định ngược lại:\n  %s", s10.Reason)
			}
			if s10.Status != traces.StatusDeviant || !strings.Contains(table, "BƯỚC LỆCH ĐẦU TIÊN: S10 respond") {
				t.Errorf("S10 phải là bước lệch đầu tiên (người đọc không được đổ lỗi cho S8):\n%s", table)
			}

			if s8 := vetStep(t, rec, "S8"); s8.Status == traces.StatusDeviant {
				t.Errorf("S8 không lệch trong lượt này: %+v", s8)
			}
		})
	}
}

func TestTraceS10QueryWriteInRecordIsTrimThenS10Lech(t *testing.T) {
	const q = "Quy trình xử lý chênh lệch nhiên liệu là gì?"
	a := vetAsk(t)
	a.afterDecision = func(d *traces.Decision) {
		if rs := []rune(d.Answer); len(rs) > 120 {
			d.Answer = string(rs[:120]) + "…"
		}
	}
	out, rec := vetTurn(t, a, vetDirector, q)
	if out.Decision.Answer == out.Response.Answer || utf8.RuneCountInString(out.Decision.Answer) != 121 {
		t.Fatalf("tiền đề: chỉ câu ghi trong bản ghi bị cắt (121 ký tự), câu trả về nguyên vẹn: %q / %q", out.Decision.Answer, out.Response.Answer)
	}
	s10, table := vetStep(t, rec, "S10"), traces.FormatTable(rec)
	want := "câu giao: " + strconv.Itoa(utf8.RuneCountInString(out.Decision.Answer)) + " ký tự · băm " + sha12(out.Decision.Answer)
	if !strings.Contains(s10.Reason, want) || !strings.Contains(s10.Reason, "câu giao KHÔNG chứa nguyên văn bản nháp ở S8") {
		t.Errorf("S10 phải mang dấu vân tay của câu ghi trong bản ghi (%q) và nói KHÔNG chứa bản nháp:\n  %s", want, s10.Reason)
	}
	if s10.Status != traces.StatusDeviant || !strings.Contains(table, "BƯỚC LỆCH ĐẦU TIÊN: S10 respond") {
		t.Errorf("S10 phải là bước lệch đầu tiên:\n%s", table)
	}
}
