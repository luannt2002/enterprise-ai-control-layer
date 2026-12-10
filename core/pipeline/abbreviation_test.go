package pipeline

import (
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

func TestExpandAbbr(t *testing.T) {
	a, _ := soTayAsk(t)
	now := time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC)
	for q, want := range map[string]string{
		"Đ 5 K 1 quy định gì?":             "Điều 5 khoản 1 quy định gì?",
		"Theo Đ 30, K 2 thì sao?":          "Theo Điều 30, khoản 2 thì sao?",
		"nghỉ 3 đ k được không?":           "nghỉ 3 đ k được không?",
		"Quy trình xin nghỉ phép thế nào?": "Quy trình xin nghỉ phép thế nào?",
		"Điều 5 khoản 1 quy định gì?":      "Điều 5 khoản 1 quy định gì?",
	} {
		in := a.RT.Normalizer.Normalize(q, normalization.Options{Now: now})
		if got := a.expandAbbr(in, now).Raw; got != want {
			t.Errorf("expandAbbr(%q) = %q, muốn %q", q, got, want)
		}
	}
}

func TestAbbreviationRetrieval(t *testing.T) {
	a, m := soTayAsk(t)
	a.Deps.Knowledge = rag.NewMemoryIndex(a.RT.Meta.Tenant, []rag.Document{{ID: "TT-MAU", Tenant: a.RT.Meta.Tenant, Title: "Thông tư mẫu",
		ACL: []string{"nhan-vien"}, Version: 1, Status: rag.StatusApproved, EffectiveFrom: "2021-01-01",
		Body: "## Điều 5. Phân loại hệ thống thông tin\n1. Hệ thống thông tin được phân loại theo năm cấp độ.\n2. Tổ chức tự xác định cấp độ.\n" +
			"## Điều 6. Quy chế an toàn thông tin\n1. Quy chế quy định việc quản lý tài sản theo quy định của tổ chức.\n2. Quy chế quy định chế độ báo cáo.\n"}})
	out := hoiSoTay(t, a, "nhan-vien", "c1", "Đ 5 K 1 quy định gì?")
	ex := strings.Join(out.Decision.Why.Execute.Reasons, "\n")
	if r := out.Response; r.Outcome != contracts.OutcomeResolved || m.Calls() != 1 || strings.Contains(ex, "chủ đề ngoài kho") {
		t.Errorf("câu viết tắt không được im oan: muốn RESOLVED, 1 lời gọi model; được %s, %d lời gọi → %q\n%s", r.Outcome, m.Calls(), r.Answer, ex)
	}
	if !strings.Contains(ex, "“Điều 5 khoản 1 quy định gì?”") {
		t.Errorf("vết S6 phải kể câu đã mở viết tắt: %q", ex)
	}
}

func TestAbbreviationRetrievalCorpusFourDieu(t *testing.T) {
	a, m := soTayAsk(t)
	a.Deps.Knowledge = rag.NewMemoryIndex(a.RT.Meta.Tenant, []rag.Document{{ID: "TT-MAU", Tenant: a.RT.Meta.Tenant, Title: "Thông tư mẫu",
		ACL: []string{"nhan-vien"}, Version: 1, Status: rag.StatusApproved, EffectiveFrom: "2021-01-01",
		Body: "## Điều 5. Phân loại hệ thống thông tin\n1. Hệ thống thông tin được phân loại theo năm cấp độ.\n2. Tổ chức tự xác định cấp độ.\n" +
			"## Điều 6. Quy chế an toàn thông tin\n1. Quy chế quy định việc quản lý tài sản theo quy định của tổ chức.\n2. Quy chế quy định chế độ báo cáo.\n" +
			"## Điều 7. Quản lý tài sản\n1. Tổ chức quy định việc kiểm kê tài sản.\n2. Tổ chức quy định việc thanh lý tài sản.\n" +
			"## Điều 8. Quản lý nhân sự\n1. Tổ chức quy định trách nhiệm của cá nhân.\n2. Tổ chức quy định việc đào tạo.\n"}})
	out := hoiSoTay(t, a, "nhan-vien", "c1", "Đ 5 K 1 quy định gì?")
	if r := out.Response; !strings.Contains(r.Answer, "năm cấp độ") || m.Calls() != 1 {
		t.Errorf("muốn trích khoản 1 Điều 5 (năm cấp độ), được %s → %q", r.Outcome, r.Answer)
	}
	if ex := strings.Join(out.Decision.Why.Execute.Reasons, "\n"); !strings.Contains(ex, "“Điều 5 khoản 1 quy định gì?”") {
		t.Errorf("vết S6 phải kể câu đã mở viết tắt: %q", ex)
	}
}
