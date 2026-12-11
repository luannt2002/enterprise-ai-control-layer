package rag

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestCSVToMarkdownDirtyProductionEdgeCases(t *testing.T) {
	var b strings.Builder
	b.WriteString("\ufeffBẢNG GIÁ THÁNG 10/2026,,,,\n")
	b.WriteString("Vùng triệt,Combo 10 (VND),,Ghi chú,\n")
	b.WriteString("Mép\u200B,899000,Hot,Áp dụng T10,\n")
	for i := 0; i < 200; i++ {
		b.WriteString(",,,,\n")
	}
	b.WriteString("Toàn thân,11999000,VIP,Tặng dưỡng,\n")

	md := CSVToMarkdown(b.String(), "BangGia", 25, 550)
	if strings.Contains(md, "\ufeff") || strings.Contains(md, "\u200B") {
		t.Fatalf("BOM and zero-width chars must be stripped:\n%s", md)
	}
	if !strings.Contains(md, "| Vùng triệt | Combo 10 (VND) | Col3 | Ghi chú |") {
		t.Fatalf("expected title banner skipped, unnamed col labeled Col3, and empty trailing col pruned:\n%s", md)
	}
	if !strings.Contains(md, "| Mép | 899000 | Hot | Áp dụng T10 |") || !strings.Contains(md, "| Toàn thân | 11999000 | VIP | Tặng dưỡng |") {
		t.Fatalf("both first and last rows across 200 blank rows must survive:\n%s", md)
	}
}

func TestAdaptiveRetrieverCAGvsRAGRoleAndTenantIsolation(t *testing.T) {
	now := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	docs := []Document{
		{ID: "DOC-PUB", Tenant: "t1", Title: "PublicMenu", Summary: "Bảng giá dịch vụ công khai", ACL: []string{"user", "admin"}, Version: 1, Status: StatusApproved, Body: "| Item | Price |\n|---|---|\n| Basic | 899000 |"},
		{ID: "DOC-SECRET", Tenant: "t1", Title: "AdminBoard", ACL: []string{"admin"}, Version: 1, Status: StatusApproved, Body: strings.Repeat("Báo cáo mật tài chính nội bộ quý 2 năm 2026 của ban giám đốc. ", 80)},
		{ID: "DOC-DRAFT", Tenant: "t1", Title: "DraftDoc", ACL: []string{"user", "admin"}, Version: 1, Status: StatusDraft, Body: "Nội dung nháp chưa duyệt 999999."},
		{ID: "DOC-OLD", Tenant: "t1", Title: "ExpiredDoc", ACL: []string{"user", "admin"}, Version: 1, Status: StatusApproved, EffectiveTo: "2025-01-01", Body: "Giá cũ hết hiệu lực 111111."},
		{ID: "DOC-HOLD", Tenant: "t1", Title: "HeldDoc", ACL: []string{"user", "admin"}, Version: 1, Status: StatusApproved, Hold: "legal-review", Body: "Tài liệu đang tạm giữ 222222."},
	}
	ix := NewMemoryIndex("t1", docs)
	ix.Now = func() time.Time { return now }
	ix.MinScore = 0.1
	adaptive := NewAdaptiveRetriever(ix, StrategyAuto, 1000)

	prUser := contracts.Principal{ID: "u1", TenantID: "t1", WorkspaceID: "ws-1", Kind: contracts.PrincipalUser, Roles: []string{"user"}}
	prAdmin := contracts.Principal{ID: "a1", TenantID: "t1", WorkspaceID: "ws-1", Kind: contracts.PrincipalUser, Roles: []string{"admin"}}
	prEvil := contracts.Principal{ID: "e1", TenantID: "t2", WorkspaceID: "ws-1", Kind: contracts.PrincipalUser, Roles: []string{"user"}}

	ctxV1 := contracts.WithKnowledgeQuery(context.Background(), contracts.KnowledgeQuery{AsOf: now, EpochSignature: "v1"})
	ctxV2 := contracts.WithKnowledgeQuery(context.Background(), contracts.KnowledgeQuery{AsOf: now, EpochSignature: "v2"})

	stratUser, keyV1, _ := adaptive.ResolveStrategy(ctxV1, prUser)
	if stratUser != StrategyFullContext || keyV1 == "" {
		t.Fatalf("small visible corpus for user must select FULL_CONTEXT, got %s key=%q", stratUser, keyV1)
	}
	_, keyV2, _ := adaptive.ResolveStrategy(ctxV2, prUser)
	if keyV1 == keyV2 {
		t.Fatalf("changing EpochSignature must invalidate prefix cache key")
	}

	stratAdmin, _, _ := adaptive.ResolveStrategy(ctxV1, prAdmin)
	if stratAdmin != StrategyRAG {
		t.Fatalf("large visible corpus for admin (>1000 runes) must switch to RAG, got %s", stratAdmin)
	}

	evUser, err := adaptive.Retrieve(ctxV1, prUser, "giá cơ bản", 3)
	if err != nil || len(evUser) != 1 || evUser[0].Source.DocumentID != "DOC-PUB" {
		t.Fatalf("user CAG must return only DOC-PUB, got ev=%v err=%v", evUser, err)
	}
	evUser[0].Text = "MUTATED_BY_CALLER"
	evUserAgain, err := adaptive.Retrieve(ctxV1, prUser, "giá cơ bản", 3)
	if err != nil || strings.Contains(evUserAgain[0].Text, "MUTATED_BY_CALLER") {
		t.Fatalf("prefix cache must return immutable clone, got %q", evUserAgain[0].Text)
	}

	evAdmin, err := adaptive.Retrieve(ctxV1, prAdmin, "báo cáo mật tài chính", 3)
	if err != nil || len(evAdmin) == 0 || evAdmin[0].Source.DocumentID != "DOC-SECRET" {
		t.Fatalf("admin RAG fallback must retrieve DOC-SECRET, got ev=%v err=%v", evAdmin, err)
	}

	if _, err := adaptive.Retrieve(ctxV1, prEvil, "giá", 3); err == nil {
		t.Fatalf("cross-tenant principal must fail-closed")
	}

	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			pr := prUser
			q := "basic"
			if id%2 == 1 {
				pr = prAdmin
				q = "tài chính"
			}
			if _, err := adaptive.Retrieve(ctxV1, pr, q, 3); err != nil {
				t.Errorf("concurrent Retrieve failed: %v", err)
			}
		}(i)
	}
	wg.Wait()
}

func TestAdaptiveRetrieverVersionConflictDelegatesFailClosed(t *testing.T) {
	now := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	docs := []Document{
		{ID: "SOP-1", Tenant: "t1", Title: "SOP", ACL: []string{"user"}, Version: 1, Status: StatusApproved, Body: "Quy trình chuẩn phiên bản một."},
		{ID: "SOP-1", Tenant: "t1", Title: "SOP", ACL: []string{"user"}, Version: 2, Status: StatusApproved, Body: "Quy trình chuẩn phiên bản hai."},
	}
	ix := NewMemoryIndex("t1", docs)
	ix.Now = func() time.Time { return now }
	ix.MinScore = 0.1
	adaptive := NewAdaptiveRetriever(ix, StrategyAuto, 32000)

	pr := contracts.Principal{ID: "u1", TenantID: "t1", Kind: contracts.PrincipalUser, Roles: []string{"user"}}
	_, err := adaptive.Retrieve(context.Background(), pr, "quy trình chuẩn", 3)
	if err == nil {
		t.Fatalf("simultaneously effective versions must fail-closed with VersionNotice conflict")
	}
}
