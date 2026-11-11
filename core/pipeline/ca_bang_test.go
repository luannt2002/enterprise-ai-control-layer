package pipeline

import (
	"fmt"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

// Ngữ cảnh TRẢ LỜI mang cả bảng: câu hỏi chấm trúng hàng "Huế", k = 3 nên hàng "Cần Thơ" không được chấm vào ngữ cảnh; model nêu số của hàng đó
// (200). Số có trong đoạn cả bảng nên S9 (kiểm số, ràng buộc claim) cho qua: RESOLVED, trích dẫn trỏ đoạn bảng (mã dòng header); vết S6 nói
// "mở rộng thành cả bảng".
func TestKnowledgeCaBangS9ThaySoCuaHangKhongCham(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.Meta.WholeTables = true
	a.Deps.Knowledge = rag.NewMemoryIndex(a.RT.Meta.Tenant, []rag.Document{{ID: "QD-PHU-CAP", Tenant: a.RT.Meta.Tenant, Version: 1,
		Status: rag.StatusApproved, Title: "Quy định phụ cấp công tác", ACL: []string{"nhan-vien"},
		Body: "| Nơi đến | Mức phụ cấp |\n|---|---|\n| Hà Nội | 300 |\n| Đà Nẵng | 250 |\n| Cần Thơ | 200 |\n| Huế | 180 |"}})
	a.Deps.Model = modelCauSan{cau: "Mức phụ cấp ở Cần Thơ là 200.", ten: "gia"}
	out := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy định, phụ cấp công tác đi Huế thế nào?")
	r := out.Response
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "200") || len(r.Citations) != 1 || r.Citations[0].EvidenceID != "QD-PHU-CAP@v1#0" {
		t.Fatalf("muốn RESOLVED chứa 200, trích QD-PHU-CAP@v1#0; được %s %q %+v %+v", r.Outcome, r.Answer, r.Citations, r.Verdict.Violations)
	}
	if s6 := strings.Join(out.Decision.Why.Execute.Reasons, "\n"); !strings.Contains(s6, "mở rộng thành cả bảng") {
		t.Errorf("vết S6 phải nói mở rộng thành cả bảng: %q", out.Decision.Why.Execute.Reasons)
	}
}

// Pack KHÔNG bật whole_tables (mặc định, vd construction — CON-F-028): ngữ cảnh giữ từng hàng như cũ; model nêu số của hàng không được
// chấm vào ngữ cảnh thì S9 chặn (không RESOLVED), vết S6 không mở rộng.
func TestKnowledgeKhongCaBangKhiPackTat(t *testing.T) {
	a, _ := soTayAsk(t)
	a.Deps.Knowledge = rag.NewMemoryIndex(a.RT.Meta.Tenant, []rag.Document{{ID: "QD-PHU-CAP", Tenant: a.RT.Meta.Tenant, Version: 1,
		Status: rag.StatusApproved, Title: "Quy định phụ cấp công tác", ACL: []string{"nhan-vien"},
		Body: "| Nơi đến | Mức phụ cấp |\n|---|---|\n| Hà Nội | 300 |\n| Đà Nẵng | 250 |\n| Cần Thơ | 200 |\n| Huế | 180 |"}})
	a.Deps.Model = modelCauSan{cau: "Mức phụ cấp ở Cần Thơ là 200.", ten: "gia"}
	out := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy định, phụ cấp công tác đi Huế thế nào?")
	if out.Response.Outcome != contracts.OutcomeSystemFailure || !strings.Contains(fmt.Sprint(out.Response.Verdict.Violations), "200") {
		t.Fatalf("pack tắt whole_tables: muốn S9 chặn số 200 (SYSTEM_FAILURE + vi phạm nêu 200), được %s %q %+v", out.Response.Outcome, out.Response.Answer, out.Response.Verdict.Violations)
	}
	if s6 := strings.Join(out.Decision.Why.Execute.Reasons, "\n"); strings.Contains(s6, "mở rộng thành cả bảng") {
		t.Errorf("pack tắt mà vết S6 vẫn mở rộng: %q", s6)
	}
}
