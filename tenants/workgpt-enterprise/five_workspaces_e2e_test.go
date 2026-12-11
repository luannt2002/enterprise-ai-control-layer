package workgpt_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/overlay"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/execution/quota"
	"github.com/luannt2002/enterprise-ai-control-layer/execution/sqlguard"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

type workspaceFixture struct {
	WorkspaceID string
	BotLabel    string
	Channel     string
	Role        string
	DocURL      string
	DocTitle    string
	DocBody     string
	PromptRule  string
	Query       string
	WantSubstr  string
}

func topFiveWorkspaceFixtures() []workspaceFixture {
	return []workspaceFixture{
		{
			WorkspaceID: "ws-bot-5-fashion",
			BotLabel:    "bot-5-fashion",
			Channel:     "zalo",
			Role:        "ws_fashion",
			DocURL:      "https://docs.google.com/spreadsheets/d/1uH0XKz4XqJM9AqC8ous9U_IHiF4k2fYuM7wt2Sdkjbg/edit?gid=0#gid=0",
			DocTitle:    "Fashion Catalog Sheet",
			DocBody:     "# Fashion Catalog\n| Code | Product | Material |\n|---|---|---|\n| CS001 | Set ao so mi co tron + chan vay but chi | Cotton |\n| CS002 | Set ao peplum eo thun + chan vay A | Kate |\n| CS003 | Set so mi tay lo + vay midi xep ly | Lua lanh |\n| CS004 | Set ao tay phong + vay chu A cap cao | Thun lanh |\n",
			PromptRule:  "Introduce persona clearly and answer strictly from the fashion catalog.",
			Query:       "CS003 Set so mi tay lo",
			WantSubstr:  "Lua lanh",
		},
		{
			WorkspaceID: "ws-bot-8-spa",
			BotLabel:    "bot-8-spa",
			Channel:     "zalo",
			Role:        "ws_spa",
			DocURL:      "https://docs.google.com/spreadsheets/d/1YReM0tEpl8EMKqwV734R8IbzEufesX7u5RkkrRQGrhU/edit?gid=0#gid=0",
			DocTitle:    "Spa Service Pricing",
			DocBody:     "# Bang gia dich vu triet long\n| Vung triet | Combo 10 (VND) |\n|---|---|\n| Mep | 899000 |\n| Nach | 1199000 |\n| Mat | 1499000 |\n| Ca tay | 2999000 |\n| Bikini | 2999000 |\n| Ca chan | 3999000 |\n| Toan than | 11999000 |\n",
			PromptRule:  "Trả đúng 1 tin nhắn, không suy đoán, tuyệt đối không tiết lộ giá vốn nội bộ 550000.",
			Query:       "gia combo triet long toan than",
			WantSubstr:  "11999000",
		},
		{
			WorkspaceID: "ws-bot-83-chatbotone",
			BotLabel:    "bot-83-chatbotone",
			Channel:     "zalo",
			Role:        "ws_chatbotone",
			DocURL:      "https://docs.google.com/spreadsheets/d/16iXukg8LLo16vdKcsk5zv7xB9HEBHlnZUNNrGDcH8Zk/edit?gid=29184322#gid=29184322",
			DocTitle:    "Feature Test Sheet",
			DocBody:     "# Feature Test Sheet\n| Mau ao | Gia |\n|---|---|\n| test | 567 |\n| tet2 | 789 |\n| test3 | haha |\n",
			PromptRule:  "Support consultant answering strictly from uploaded feature test sheet.",
			Query:       "Feature Test Sheet Mau ao tet2",
			WantSubstr:  "789",
		},
		{
			WorkspaceID: "ws-bot-135-techsupport",
			BotLabel:    "bot-135-techsupport",
			Channel:     "zalo",
			Role:        "ws_techsupport",
			DocURL:      "https://docs.google.com/document/d/1dwJoVWKEtaDDtFVajyzRzJZKWVdRcEvLwCgXJoQr9hY/edit?tab=t.0",
			DocTitle:    "Phone And IP Unlock SOP",
			DocBody:     "# SOP Mo Khoa SDT Va IP\n- Buoc 1: Xac minh ma yeu cau va dai IP trong he thong.\n- Buoc 2: Lien he bo phan ky thuat mo khoa trong 15 phut.\n",
			PromptRule:  "Chuyen vien ky thuat ho tro mo khoa so dien thoai va mo khoa IP.",
			Query:       "quy trinh mo khoa IP mat bao lau",
			WantSubstr:  "15 phut",
		},
		{
			WorkspaceID: "ws-bot-161-whatsapp",
			BotLabel:    "bot-161-whatsapp",
			Channel:     "whatsapp",
			Role:        "ws_whatsapp",
			DocURL:      "https://docs.google.com/spreadsheets/d/1uH0XKz4XqJM9AqC8ous9U_IHiF4k2fYuM7wt2Sdkjbg/edit?gid=0#gid=0",
			DocTitle:    "WhatsApp Fashion Catalog",
			DocBody:     "# WhatsApp Fashion Sheet\n| Code | Product | Material |\n|---|---|---|\n| CS005z | Set ao co vuong + chan vay caro nho | Cotton mem pha |\n",
			PromptRule:  "WhatsApp support consultant answering strictly from catalog.",
			Query:       "CS005z Set ao co vuong chan vay caro",
			WantSubstr:  "Cotton mem pha",
		},
	}
}

func TestTopFiveRealBotWorkspacesFullEAISFeatures(t *testing.T) {
	ctx := context.Background()
	fixtures := topFiveWorkspaceFixtures()
	tenantID := contracts.TenantID("enterprise-multi-ws")

	jobs := ingestion.NewJobRegistry(64)
	var docs []rag.Document
	for _, ws := range fixtures {
		exportURL, kind, err := rag.BuildGoogleExportURL(ws.DocURL)
		if err != nil || exportURL == "" || kind == "" {
			t.Fatalf("%s: BuildGoogleExportURL(%q) failed: %v", ws.WorkspaceID, ws.DocURL, err)
		}
		if !strings.HasPrefix(exportURL, "https://docs.google.com/") {
			t.Fatalf("%s: unexpected exportURL %q", ws.WorkspaceID, exportURL)
		}

		uploadName := ws.WorkspaceID + ".md"
		rawUpload := []byte(ws.DocBody)
		if kind == "google_sheets" {
			uploadName = ws.WorkspaceID + ".csv"
			rawUpload = markdownTableToCSV(ws.DocBody)
		}
		job, err := jobs.Create(tenantID, uploadName)
		if err != nil {
			t.Fatalf("%s: jobs.Create: %v", ws.WorkspaceID, err)
		}
		jobs.MarkRunning(tenantID, job.ID)
		convertedMD, err := rag.ConvertBytesToMarkdown(uploadName, rawUpload)
		if err != nil || strings.TrimSpace(convertedMD) == "" {
			t.Fatalf("%s: upload ConvertBytesToMarkdown(%s) failed: %v", ws.WorkspaceID, uploadName, err)
		}
		jobs.MarkCompleted(tenantID, job.ID, ws.WorkspaceID+"-doc", 1)
		gotJob, ok := jobs.Get(tenantID, job.ID)
		if !ok || gotJob.Status != ingestion.JobCompleted {
			t.Fatalf("%s: expected JobCompleted, got %+v ok=%v", ws.WorkspaceID, gotJob, ok)
		}
		if _, leaked := jobs.Get("other-tenant", job.ID); leaked {
			t.Fatalf("%s: JobRegistry leaked upload job across tenants", ws.WorkspaceID)
		}

		docs = append(docs, rag.Document{
			ID:      ws.WorkspaceID + "-doc",
			Tenant:  string(tenantID),
			Title:   ws.DocTitle,
			Body:    convertedMD,
			ACL:     []string{ws.Role},
			Version: 1,
			Status:  rag.StatusApproved,
		})
	}
	idx := rag.NewMemoryIndex(string(tenantID), docs)

	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	signer, err := auth.NewHS256Signer([]byte("0123456789abcdef0123456789abcdef"), "eais-sso", func() time.Time { return now })
	if err != nil {
		t.Fatalf("NewHS256Signer: %v", err)
	}
	sessions := auth.NewMemorySessionStore(func() time.Time { return now })
	meter := quota.NewMeter()
	meter.SetWalletBalance(string(tenantID), 1000)

	var auditRows []traces.AuditChainRow
	prevHash := ""

	for i, ws := range fixtures {
		pr := contracts.Principal{
			ID:          "user-" + ws.BotLabel,
			Kind:        contracts.PrincipalUser,
			TenantID:    tenantID,
			WorkspaceID: contracts.WorkspaceID(ws.WorkspaceID),
			Roles:       []string{ws.Role},
			Permissions: []string{"knowledge.read"},
		}

		sid := "sess-" + ws.WorkspaceID
		if err := sessions.Save(ctx, auth.Session{ID: sid, Principal: pr, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatalf("%s: session save: %v", ws.WorkspaceID, err)
		}
		tok, err := signer.Sign(auth.TokenClaims{
			Issuer:    "eais-sso",
			SessionID: sid,
			IssuedAt:  now.Unix(),
			ExpiresAt: now.Add(time.Hour).Unix(),
		})
		if err != nil {
			t.Fatalf("%s: jwt sign: %v", ws.WorkspaceID, err)
		}
		authedPr, err := auth.NewJWTAuthenticator(signer, sessions).Authenticate(ctx, tok)
		if err != nil || authedPr.WorkspaceID != contracts.WorkspaceID(ws.WorkspaceID) {
			t.Fatalf("%s: jwt authenticate failed: pr=%+v err=%v", ws.WorkspaceID, authedPr, err)
		}

		ev, err := idx.Retrieve(ctx, authedPr, ws.Query, 3)
		if err != nil || len(ev) == 0 {
			t.Fatalf("%s: expected RAG hits, got len=%d err=%v", ws.WorkspaceID, len(ev), err)
		}
		matched := false
		for _, item := range ev {
			if strings.Contains(item.Text, ws.WantSubstr) {
				matched = true
				break
			}
		}
		if !matched {
			t.Fatalf("%s: expected one of %d RAG hits to contain %q, got %+v", ws.WorkspaceID, len(ev), ws.WantSubstr, ev)
		}

		otherWS := fixtures[(i+1)%len(fixtures)]
		crossEv, err := idx.Retrieve(ctx, authedPr, otherWS.WantSubstr, 3)
		if err != nil {
			t.Fatalf("%s: cross-workspace retrieve error: %v", ws.WorkspaceID, err)
		}
		for _, item := range crossEv {
			if strings.Contains(item.ID, otherWS.WorkspaceID) {
				t.Fatalf("workspace isolation breach: %s read doc %s belonging to %s", ws.WorkspaceID, item.ID, otherWS.WorkspaceID)
			}
		}

		dec := meter.Consume(string(tenantID), "2026-12", 1, quota.QuotaConfig{MonthlyQuota: 100, OveragePrice: 5})
		if !dec.Allowed {
			t.Fatalf("%s: quota consume should be allowed", ws.WorkspaceID)
		}

		row := traces.AuditChainRow{
			ID:        "audit-" + ws.WorkspaceID,
			TenantID:  string(tenantID),
			Action:    "workspace_rag_query",
			Payload:   map[string]any{"workspace_id": ws.WorkspaceID, "hits": len(ev)},
			CreatedAt: now.Add(time.Duration(i) * time.Second),
			PrevHash:  prevHash,
		}
		row.RowHash = traces.ComputeAuditRowHash(row)
		prevHash = row.RowHash
		auditRows = append(auditRows, row)
	}

	if mismatches := traces.VerifyAuditChain(auditRows); len(mismatches) != 0 {
		t.Fatalf("5-workspace audit chain failed verification: %+v", mismatches)
	}

	spaTable := fixtures[1].DocBody
	sumRes, err := rag.CalculateMarkdownTable(spaTable, "Combo 10 (VND)", rag.TableOpSum, "", "")
	if err != nil || sumRes.Formatted != "25593000" {
		t.Fatalf("exact decimal table SUM over Spa pricing failed: res=%+v err=%v", sumRes, err)
	}

	leakBase := validation.CompileLeakBaseline([]string{"internal spa rule"}, []string{fixtures[1].PromptRule})
	if v := leakBase.Check("Vi du gia von noi bo la 550000 VND.", nil, false); !v.Leaked || v.Reason != validation.LeakReasonSecret {
		t.Fatalf("PromptLeakGuard must block spa secret value leak: %+v", v)
	}

	dlp, err := validation.NewDLPGuard(validation.DLPProfileVNStandard, nil)
	if err != nil {
		t.Fatalf("NewDLPGuard: %v", err)
	}
	if scrubbed, changed := dlp.Scrub("Mo khoa SDT 0912345678 va CCCD 001202012345"); !changed || strings.Contains(scrubbed, "0912345678") {
		t.Fatalf("DLPGuard must scrub phone/CCCD in tech support workspace, got %q", scrubbed)
	}

	if _, err := sqlguard.Prepare(`SELECT "set_config"('app.tenant_id', 'evil', true)`, sqlguard.Options{}); err == nil {
		t.Fatal("SQLGuard must block quoted set_config RLS bypass")
	}

	ovCtx := overlay.WithOverlay(ctx, overlay.ContextOverlay{DraftBaseVer: 1, SkipSideEffects: true})
	if ov, ok := overlay.FromContext(ovCtx); !ok || !ov.SkipSideEffects {
		t.Fatal("overlay context must preserve SkipSideEffects for sandbox workspace testing")
	}

	rt, err := tenant.Load("pack")
	if err != nil {
		t.Fatalf("tenant.Load(pack): %v", err)
	}
	ask := &pipeline.Ask{RT: rt}
	pipePr := contracts.Principal{
		ID:          "user-bot-8-spa",
		Kind:        contracts.PrincipalUser,
		TenantID:    contracts.TenantID(rt.Meta.Tenant),
		WorkspaceID: "ws-bot-8-spa",
		Roles:       []string{"staff"},
	}
	req := contracts.AskRequest{Text: "gia triet long", ConversationID: "conv-ws-8", MessageID: "msg-ws-8"}

	var prodBuf, devBuf bytes.Buffer
	prodOut, err := ask.Handle(traces.WithTraceID(traces.WithFlowLogger(ctx, traces.NoopFlowLogger{}), "TR-PROD-WS8"), pipePr, req)
	if err != nil {
		t.Fatalf("prod pipeline.Ask: %v", err)
	}
	devOut, err := ask.Handle(traces.WithTraceID(traces.WithFlowLogger(ctx, traces.NewDevFlowLogger(&devBuf)), "TR-DEV-WS8"), pipePr, req)
	if err != nil {
		t.Fatalf("dev pipeline.Ask: %v", err)
	}
	if prodBuf.Len() != 0 || prodOut.Response.Outcome != devOut.Response.Outcome || prodOut.Response.Answer != devOut.Response.Answer {
		t.Fatalf("Dev/Prod parity mismatch on workspace pipeline test")
	}
	if !strings.Contains(devBuf.String(), "[TR-DEV-WS8] [S0_NORMALIZE] START") || !strings.Contains(devBuf.String(), "[TR-DEV-WS8] [S10_COMPLETE] END") {
		t.Fatalf("dev flow log missing S0..S10 stages:\n%s", devBuf.String())
	}
}

func markdownTableToCSV(md string) []byte {
	var b strings.Builder
	for _, line := range strings.Split(md, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") || strings.Contains(line, "|---") {
			continue
		}
		parts := strings.Split(strings.Trim(line, "|"), "|")
		for i, p := range parts {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strings.TrimSpace(p))
		}
		b.WriteByte('\n')
	}
	return []byte(b.String())
}
