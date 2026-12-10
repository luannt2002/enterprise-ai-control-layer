package construction_test

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

func taiLieuPhamVi(acl, scope []string) rag.Document {
	return rag.Document{ID: "SOP-PV-01", Tenant: "abc-infra", Title: "Quy trình xử lý chênh lệch nhiên liệu", ACL: acl, Scope: scope,
		Body: "1. Khi lượng xuất kho và lượng tiêu thụ đo được lệch quá dung sai, tổ trưởng kho lập biên bản đối soát trong vòng 24 giờ.\n" +
			"2. Kế toán chỉ đối chiếu hoá đơn sau khi biên bản đối soát được ký."}
}

func TestScopeFallbackRAGTablePolicy(t *testing.T) {
	rt, err := tenant.Load("pack")
	if err != nil {
		t.Fatalf("nạp pack: %v", err)
	}
	pol := rt.Policy
	roles := slices.Sorted(maps.Keys(pol.Roles))
	roles = append(roles, "site_supervisor")
	thay := func(t *testing.T, ix *rag.MemoryIndex, pr contracts.Principal) bool {
		t.Helper()
		ev, err := ix.Retrieve(context.Background(), pr, cauQuyTrinh, 3)
		if err != nil {
			t.Fatalf("truy xuất: %v", err)
		}
		return len(ev) > 0
	}
	mo := map[bool]int{}
	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			for _, attr := range []string{"", "PRJ-A", "PRJ-B", "PRJ-A, PRJ-B", " , PRJ-B "} {
				for _, scope := range [][]string{{"PRJ-A"}, {"PRJ-B"}, {"PRJ-A", "PRJ-B"}} {
					pr := user(role, attr)
					docs := []rag.Document{taiLieuPhamVi([]string{role}, scope)}
					khongLuat := rag.NewMemoryIndex("abc-infra", docs)
					theoLuat := rag.NewMemoryIndex("abc-infra", docs)
					theoLuat.InScope = pol.InScope
					want := pol.InScope(pr, scope)
					mo[want]++
					ca := fmt.Sprintf("entity_scope %q / tài liệu %s", attr, strings.Join(scope, ","))
					if got := thay(t, theoLuat, pr); got != want {
						t.Errorf("%s: chỉ mục có InScope = Policy.InScope thấy = %v, Policy.InScope = %v", ca, got, want)
					}
					if thay(t, khongLuat, pr) {
						t.Errorf("%s: chỉ mục không có luật phạm vi vẫn thấy tài liệu có phạm vi (tự đoán luật của policy)", ca)
					}
				}
			}
		})
	}
	if mo[true] == 0 || mo[false] == 0 {
		t.Fatalf("phép so phải gặp cả ca Policy mở lẫn ca đóng: %v", mo)
	}
}

func TestTwoRolesSplitPermissionReadAndACL(t *testing.T) {
	for _, c := range []struct {
		name  string
		roles []string
		attr  string
		scope []string
		q     string
	}{
		{"tài liệu không khai phạm vi", []string{"site_engineer", "accountant"}, "", nil, cauQuyTrinh},
		{"tài liệu PRJ-B, vai có quyền đọc chỉ được giao PRJ-A", []string{"project_manager", "accountant"}, "PRJ-A", []string{"PRJ-B"}, cauQuyTrinh},

		{"câu ghép số liệu + quy trình", []string{"site_engineer", "accountant"}, "", nil, cauGhep},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, m := newAsk(t), &models.Extractive{}
			doc := taiLieuPhamVi([]string{c.roles[1]}, c.scope)
			a.Deps.Knowledge, a.Deps.Model = rag.NewMemoryIndex("abc-infra", []rag.Document{doc}), m
			doc24 := func(r contracts.AskResponse) bool {
				return strings.Contains(r.Answer, "24 giờ") || citesDocument(r, doc.ID)
			}
			for _, role := range c.roles {
				if r := ask(t, a, user(role, c.attr), c.q).Response; doc24(r) {
					t.Fatalf("đối chứng: vai %s một mình đã đọc được tài liệu (%s → %q)", role, r.Outcome, r.Answer)
				}
			}
			pr := user(c.roles[0], c.attr)
			pr.Roles = c.roles
			if r := ask(t, a, pr, c.q).Response; doc24(r) {
				t.Errorf("Q11: vai %v cùng nhau đọc được %s (route %s, outcome %s, %d lời gọi model) dù không vai nào một mình đọc được — "+
					"documents.read lấy từ %s, ACL / phạm vi từ %s", c.roles, doc.ID, r.Route, r.Outcome, m.Calls(), c.roles[0], c.roles[1])
			}

			a.Deps.Knowledge = rag.NewMemoryIndex("abc-infra", []rag.Document{taiLieuPhamVi([]string{c.roles[0]}, nil)})
			if r := ask(t, a, pr, c.q).Response; !doc24(r) {
				t.Errorf("vai %v: %s có documents.read và nằm trong ACL mà không đọc được (%s → %q)", c.roles, c.roles[0], r.Outcome, r.Answer)
			}
		})
	}
}

func TestTwoRolesFallbackS4(t *testing.T) {
	q := "Tổ trưởng kho phải đối soát khi nào?"
	pr := user("site_engineer", "")
	pr.Roles = []string{"site_engineer", "accountant"}
	for acl, want := range map[string]contracts.Outcome{"accountant": contracts.OutcomeOutOfScope, "site_engineer": contracts.OutcomeResolved} {
		a := newAsk(t)
		a.Deps.Knowledge, a.Deps.Model = rag.NewMemoryIndex("abc-infra", []rag.Document{taiLieuPhamVi([]string{acl}, nil)}), &models.Extractive{}
		a.Deps.IntentFallback = pipeline.KnowledgeProbe{Knowledge: a.Deps.Knowledge, Name: "sop_question"}
		if r := ask(t, a, pr, q).Response; r.Outcome != want {
			t.Errorf("tài liệu chỉ mở cho %s, người hỏi %v: muốn %s, được %s %s → %q", acl, pr.Roles, want, r.Route, r.Outcome, r.Answer)
		}
	}
}
