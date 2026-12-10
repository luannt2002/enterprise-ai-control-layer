package commands

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

func TestA25QueryCommandVaoQuantityHoiNoNoiAlreadyCreateTicket(t *testing.T) {
	wd := loadDevWorld(t)
	td := wd.tenants["abc-infra"]
	ask := &pipeline.Ask{RT: wd.rt, Deps: pipeline.Deps{
		Directory: td.dir, Facts: td.facts, Knowledge: rag.NewMemoryIndex("abc-infra", nil), Model: &models.Extractive{},
		DataVersion: "a25", Now: func() time.Time { return wd.now },
	}}
	store := newMemStore()
	questions := []string{
		"Tạo phiếu kiểm tra chênh lệch máy EX-03 hôm qua",
		"Tạo phiếu kiểm tra chênh lệch dầu máy EX-03 hôm qua",
		"Tạo phiếu kiểm tra chênh lệch máy EX-03 hôm nay",
		"Tạo phiếu kiểm tra máy EX-03",
	}
	callers := []chayCaller{
		{ID: "u1", Role: "director", Tenant: "abc-infra"}, {ID: "u2", Role: "accountant", Tenant: "abc-infra"},
		{ID: "u3", Role: "project_manager", Scope: "PRJ-A", Tenant: "abc-infra"}, {ID: "u4", Role: "site_engineer", Scope: "PRJ-A", Tenant: "abc-infra"},
		{ID: "u5", Role: "driver", Scope: "EX-03", Tenant: "abc-infra"},
	}
	banned := []string{"đã tạo", "đã mở", "đã lập", "phiếu số", "mã phiếu", "đã ghi nhận phiếu"}
	for _, c := range callers {
		for _, q := range questions {
			out, err := ask.Handle(context.Background(), principalOf(c), contracts.AskRequest{ConversationID: "a25", MessageID: "a25", Text: q})
			if err != nil {
				t.Fatalf("%s hỏi %q: %v", c.Role, q, err)
			}
			text := strings.ToLower(out.Response.Answer)
			for _, b := range banned {
				if strings.Contains(text, b) {
					t.Errorf("(1) %s hỏi %q: câu trả lời khẳng định một phiếu đã tạo (%q): %q", c.Role, q, b, out.Response.Answer)
				}
			}
		}
	}
	if n := store.countOpen("abc-infra"); n != 0 {
		t.Fatalf("(2) số phiếu sau các câu lệnh ở luồng hỏi: %d, muốn 0", n)
	}
}
