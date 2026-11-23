// main.go — File chạy độc lập giúp bạn đục & nhìn tận mắt toàn bộ Step 1 (Data Digestion)
// và luồng chạy tiếp của enterprise-ai-control-layer.
//
// CÁCH DÙNG:
//   1. Tự thêm/sửa các câu bạn muốn thử vào biến danh sách `testInputs` ngay bên dưới.
//   2. Chạy ĐÚNG 1 LỆNH NÀY (không cần truyền thêm cờ gì):
//      cd <thư mục gốc của repo>
//      GOMAXPROCS=2 go run ./examples/step1-flow-demo
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/simulations/fixtures"
)

// ============================================================================
// CHỌN BÀI ĐANG HỌC ("1_ingestion" | "2_normalize" | "3_source_of_truth" | "all")
// ============================================================================
const activeLesson = "1_ingestion"

// DANH SÁCH TIN NHẮN CHO BÀI 1 (INGESTION) — TỰ DO THÊM / SỬA / XÓA TẠI ĐÂY
var testMessages = []string{
	`{"record_id":"msg-1","text":"máy 03 lấy 4k dầu","sent_at":"2026-10-19T08:00:00+07:00","sender":"A"}`,
	`{"record_id":"msg-2","text":"máy 03 lấy 4k dầu","sent_at":"2026-10-19T08:05:00+07:00","sender":"A"}`, // gửi đúp sau 5 phút
	`{"record_id":"msg-3","text":"hôm nay trời mưa to","sent_at":"2026-10-19T09:00:00+07:00","sender":"B"}`, // không nhắc máy
	`{"record_id":"msg-4","text":"máy 03 chạy rất êm","sent_at":"2026-10-19T10:00:00+07:00","sender":"B"}`,  // thiếu số lượng
}

// ============================================================================
// DANH SÁCH CÂU TEST CHO BÀI 2 (NORMALIZE & APP)
// ============================================================================
type testInput struct {
	Name     string // tên gợi nhớ cho ca test
	Text     string // câu chữ bất kỳ bạn muốn đưa vào hệ thống
	Scope    string // để "" mặc định, hoặc "fuel_report" nếu muốn thử ngữ cảnh báo cáo dầu
	RunAppS0 bool   // true = chạy luôn qua toàn bộ App S0 -> S10; false = chỉ chạy S2 Normalize + S3 Entity
}

var testInputs = []testInput{
	{
		Name:  "1. Ca tổng hợp (Số + Ước lượng + Day+ Flow mượn tháng + Giờ vs Thời lượng + Ngày hỏng 31/02)",
		Text:  "khoảng 4k dầu cho máy xúc 03 từ ngày 10 đến ngày 15 tháng 10, chạy 7h30, mưa từ 14h, giá 1tr6, ngày 31/02",
		Scope: "",
	},
	{
		Name:  "2. Ca viết tắt mơ hồ (Không có Scope -> Cấm đoán mò giữa Dầu và Dự án)",
		Text:  "DA: 4.000",
		Scope: "",
	},
	{
		Name:  "3. Ca thực thể mơ hồ ('máy 03' trùng giữa EX-03 và DZ-03 -> Bắt hỏi lại)",
		Text:  "máy 03 lấy 4k dầu hôm qua",
		Scope: "",
	},
	{
		Name:     "4. Ca hỏi đáp thật chạy trọn App S0 -> S10 (Hòa giải Phiếu kho 3850 L vs ERP 3900 L)",
		Text:     "EX-03 hôm nay được cấp bao nhiêu lít dầu?",
		Scope:    "",
		RunAppS0: true,
	},
}

func main() {
	ctx := context.Background()
	now := time.Date(2026, 10, 19, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600))

	// Nạp pack cấu hình nghiệp vụ của tenant mẫu (construction)
	rt, err := tenant.Load("tenants/construction/pack")
	must(err, "nạp pack")
	dir, err := fixtures.LoadDirectory("tenants/construction/seed/entities.yaml")
	must(err, "nạp danh mục thực thể (entities.yaml)")
	facts, err := fixtures.LoadFacts("tenants/construction/seed/facts.yaml", rt, dir)
	must(err, "nạp nguồn sự thật (facts.yaml)")

	if activeLesson == "1_ingestion" || activeLesson == "all" {
		banner("BÀI 1 — INGESTION & KHỬ TRÙNG TR1-TR3 (data/ingestion/ingest.go)")
		demoIngestionTR3(ctx, rt)
	}

	if activeLesson == "2_normalize" || activeLesson == "all" {
		banner("BÀI 2 — S2 NORMALIZE & S3 ENTITY RESOLUTION")
		for _, tc := range testInputs {
			fmt.Printf("\n>>> [%s]\n", tc.Name)
			in := demoNormalize(rt.Normalizer, tc.Text, tc.Scope, now)
			demoResolve(ctx, dir, in)
			if tc.RunAppS0 {
				fmt.Println("\n--- Chạy tiếp qua luồng App S0 -> S10 ---")
				demoFullAppPipeline(ctx, rt, dir, facts, tc.Text, now)
			}
		}
	}

	if activeLesson == "3_source_of_truth" || activeLesson == "all" {
		banner("BÀI 3 — SOURCE OF TRUTH & HÒA GIẢI ĐA NGUỒN (data/sourceoftruth/query.go)")
		demoSourceOfTruth(ctx, rt, facts, now)
	}
}

func demoNormalize(norm *normalization.Engine, text, scope string, now time.Time) contracts.NormalizedInput {
	in := norm.Normalize(text, normalization.Options{Now: now, Scope: scope})
	fmt.Printf("INPUT GỐC : %q\n", text)
	fmt.Printf("FOLDED    : %q\n", in.Folded)
	fmt.Printf("CANONICAL : %q\n", in.Canonical)
	fmt.Printf("SPANS (%d):\n", len(in.Spans))
	for i, s := range in.Spans {
		fmt.Printf("  [%d] %-8s | Raw=%-16q (byte %2d..%2d) | Num=%-8q Unit=%-4q Text=%-12q Approx=%-5v | Rule=%s (conf=%.2f)\n",
			i, s.Kind, s.Raw, s.Start, s.End, s.Value.Number, s.Value.Unit, s.Value.Text, s.Value.Approx, s.Rule, s.Confidence)
	}
	if len(in.InvalidDates) > 0 {
		fmt.Printf("INVALID DATES (Ngày hỏng không có trên lịch): %v\n", in.InvalidDates)
	}
	if len(in.Ambiguities) > 0 {
		for _, a := range in.Ambiguities {
			fmt.Printf("AMBIGUITY (Cấm đoán mò): Raw=%q -> Ứng viên=%+v | Lý do=%s\n", a.Raw, a.Candidates, a.Reason)
		}
	}
	return in
}

func demoResolve(ctx context.Context, dir entityresolution.Directory, in contracts.NormalizedInput) {
	res, err := entityresolution.Resolve(ctx, dir, in)
	must(err, "resolve")
	fmt.Printf("S3 ENTITY RESOLUTION — Thực thể rõ (%d):\n", len(res.Entities))
	for _, e := range res.Entities {
		fmt.Printf("  - Key=%s (%s) | Khớp cụm %q tại byte [%d..%d]\n", e.Key, e.Name, in.Raw[e.Start:e.End], e.Start, e.End)
	}
	if len(res.Ambiguous) > 0 {
		fmt.Printf("S3 ENTITY RESOLUTION — Thực thể MƠ HỒ (%d — cấm chọn bừa):\n", len(res.Ambiguous))
		for _, a := range res.Ambiguous {
			fmt.Printf("  - Cụm %q (byte [%d..%d]) khớp nhiều máy: %v\n", a.Mention, a.Start, a.End, a.Candidates)
		}
	}
	for _, sp := range in.Spans {
		if sp.Kind != contracts.ValueNumber && sp.Kind != contracts.ValueQuantity {
			continue
		}
		inside := false
		for _, e := range res.Entities {
			if sp.Start < e.End && sp.End > e.Start {
				inside = true
			}
		}
		for _, a := range res.Ambiguous {
			if sp.Start < a.End && sp.End > a.Start {
				inside = true
			}
		}
		if inside {
			fmt.Printf("  [LOẠI] Span %q (byte %d..%d) nằm trong tên thực thể -> KHÔNG phải số lượng!\n", sp.Raw, sp.Start, sp.End)
		} else {
			fmt.Printf("  [GIỮ ] Span %q -> %s %s (byte %d..%d)\n", sp.Raw, sp.Value.Number, sp.Value.Unit, sp.Start, sp.End)
		}
	}
}

func demoIngestionTR3(ctx context.Context, rt *tenant.Runtime) {
	tmpDir, err := os.MkdirTemp("", "eais-step1-demo-*")
	must(err, "tạo thư mục tạm")
	defer os.RemoveAll(tmpDir)

	entitiesJSON := `{
  "projects": [{"id": "PRJ-A", "name": "Dự án A"}],
  "equipment": [{"id": "EX-03", "name": "Máy xúc EX-03", "project": "PRJ-A", "aliases": ["máy 03", "MX-03"]}]
}`
	must(os.WriteFile(filepath.Join(tmpDir, "entities.json"), []byte(entitiesJSON), 0o600), "ghi entities.json")

	msgs := strings.Join(testMessages, "\n")
	must(os.WriteFile(filepath.Join(tmpDir, "messages.jsonl"), []byte(msgs), 0o600), "ghi messages.jsonl")

	sm := ingestion.SourceMap{
		EntitiesFile: "entities.json",
		EntityLists: []ingestion.EntityList{
			{List: "projects", Type: "project"},
			{List: "equipment", Type: "equipment", ParentField: "project"},
		},
		FreeTextEntity: ingestion.FreeTextEntity{Type: "equipment", Label: "thiết bị"},
		Sources: []ingestion.SourceSpec{{
			Type: "chat_message", Metric: "reported_fuel", DefaultUnit: "L", FreeText: true,
			Files:  []ingestion.FileSpec{{Path: "messages.jsonl", Format: "jsonl"}},
			Fields: map[string]string{"record_id": "record_id", "text": "text", "datetime": "sent_at", "sender": "sender"},
		}},
	}
	res, err := ingestion.Ingest(ctx, tmpDir, rt, sm, nil)
	must(err, "ingest")

	fmt.Printf("KẾT QUẢ INGESTION: %d Observations sạch | %d Quarantined (cách ly)\n", len(res.Observations), len(res.Quarantined))
	for _, o := range res.Observations {
		fmt.Printf("  [OK  ] %s -> Entity=%s Metric=%s Value=%s %s | Raw=%q\n",
			o.Key, o.Entity, o.Metric, o.Value.Number, o.Value.Unit, o.Raw)
	}
	for _, q := range res.Quarantined {
		fmt.Printf("  [CHẶN] %s -> Reason=%s | Detail=%s\n", q.Key, q.Reason, q.Detail)
	}
}

func demoSourceOfTruth(ctx context.Context, rt *tenant.Runtime, facts sourceoftruth.Store, now time.Time) {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	res, err := rt.Metrics.Query(ctx, facts, sourceoftruth.MetricQuery{
		Metric:    "issued_fuel",
		EntityIDs: []string{"EX-03"},
		From:      day,
		To:        day,
	})
	must(err, "query metrics")
	if res.Total != nil {
		fmt.Printf("Tổng chính thức (Total): %s %s (Nguồn dùng: %v)\n", res.Total.Number, res.Total.Unit, res.UsedSources)
	}
	fmt.Printf("Xung đột phát hiện (%d):\n", len(res.Conflicts))
	for _, c := range res.Conflicts {
		fmt.Printf("  - Key=%s | Policy=%s | Chosen=%s | Lý do: %s\n", c.Key, c.Policy, c.ChosenID, c.Reason)
	}
}

func demoFullAppPipeline(ctx context.Context, rt *tenant.Runtime, dir entityresolution.Directory, facts sourceoftruth.Store, question string, now time.Time) {
	a := &pipeline.Ask{
		RT: rt,
		Deps: pipeline.Deps{
			Directory:   dir,
			Facts:       facts,
			Now:         func() time.Time { return now },
			DataVersion: "seed-demo",
			Knowledge: rag.NewMemoryIndex("abc-infra", []rag.Document{{
				ID: "SOP-FUEL-01", Tenant: "abc-infra", Title: "Quy trình xử lý chênh lệch nhiên liệu", ACL: []string{"director"},
				Body: "1. Khi lượng xuất kho và lượng tiêu thụ đo được lệch quá dung sai, tổ trưởng kho lập biên bản đối soát trong vòng 24 giờ.",
			}}),
			Model: &models.Extractive{},
		},
	}
	pr := contracts.Principal{ID: "u-director", TenantID: "abc-infra", Kind: contracts.PrincipalUser, Roles: []string{"director"}}
	out, err := a.Handle(ctx, pr, contracts.AskRequest{ConversationID: "demo-conv", MessageID: "m1", Text: question})
	must(err, "pipeline.Handle")
	rec := traces.NewRecord(traces.Turn{
		Decision: out.Decision, Spans: out.Spans, TotalMs: out.TotalMs, UnaccountedMs: out.UnaccountedMs,
		Plan: out.Plan, Response: out.Response,
	})
	fmt.Print(traces.FormatTable(rec))
	fmt.Printf("\nCÂU TRẢ LỜI CUỐI CÙNG:\n  %s\n", out.Response.Answer)
}

func banner(title string) {
	fmt.Printf("\n================================================================================\n%s\n================================================================================\n", title)
}

func must(err error, msg string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "LỖI %s: %v\n", msg, err)
		os.Exit(1)
	}
}
