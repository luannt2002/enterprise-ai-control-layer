package construction_test

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

func TestTraceS8KeyVatViaForTrimBlocked(t *testing.T) {
	const (
		name = "Máy ủi DZ-03"
		q    = "Quy trình xử lý chênh lệch nhiên liệu của máy 03 là gì?"
		tail = " lập biên bản đối soát nhiên liệu trong vòng hai ngày."
	)
	nameRunes := len([]rune(name))

	fragments := []string{"Má", "ủi", "DZ", "Z-0", "-03"}
	straddled := 0
	for pad := 56; pad <= 84; pad++ {
		a := newAsk(t)
		a.Deps.Knowledge = rag.NewMemoryIndex("abc-infra", []rag.Document{{ID: "SOP-FUEL-03", Tenant: "abc-infra", Title: "Quy trình xử lý chênh lệch nhiên liệu của máy 03",
			ACL: []string{"director", "site_engineer"}, Body: strings.Repeat("x", pad) + " " + name + tail}})
		a.Deps.Model = &models.Extractive{}
		eng, dir := ask(t, a, user("site_engineer", "PRJ-A"), q), ask(t, a, user("director", ""), q)
		if eng.Plan.Route != contracts.RouteRAG || dir.Plan.Route != contracts.RouteRAG || eng.Response.Outcome != contracts.OutcomeResolved {
			t.Fatalf("pad %d, tiền đề: route RAG và S9 phải nhận bản nháp (%s / %s, outcome %s)", pad, eng.Plan.Route, dir.Plan.Route, eng.Response.Outcome)
		}
		engS8, dirS8 := stepOfRecord(t, recordOfTurn(eng), "S8").Reason, stepOfRecord(t, recordOfTurn(dir), "S8").Reason
		for _, f := range fragments {
			if strings.Contains(engS8, f) {
				t.Errorf("pad %d: mảnh %q của tên / khoá ngoài phạm vi lọt vào đoạn đầu S8 của kỹ sư PRJ-A:\n  %s", pad, f, engS8)
			}
		}
		if !strings.Contains(engS8, "đầu “") || !strings.HasSuffix(engS8, "”") {
			t.Errorf("pad %d: S8 của kỹ sư phải còn đoạn đầu trong cặp “…”: %s", pad, engS8)
		}

		if pad+1+nameRunes <= 80 && !strings.Contains(dirS8, strings.Repeat("x", pad)+" "+name) {
			t.Errorf("pad %d: người toàn quyền phải thấy tên trong đoạn đầu: %s", pad, dirS8)
		}
		if pad+1 < 80 && pad+1+nameRunes > 80 {
			straddled++
			if !strings.Contains(dirS8, "…”") {
				t.Errorf("pad %d: đoạn đầu của người toàn quyền phải bị cắt ở 80 ký tự: %s", pad, dirS8)
			}
		}
	}
	if straddled < 8 {
		t.Fatalf("tiền đề: bộ quét chỉ có %d chỗ cắt rơi vào giữa tên, muốn ≥ 8", straddled)
	}
}
