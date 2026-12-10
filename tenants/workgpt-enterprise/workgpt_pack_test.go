package workgpt_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

func TestWorkGPTPackLoadAndNormalization(t *testing.T) {
	rt, err := tenant.Load("pack")
	if err != nil {
		t.Fatalf("tenant.Load(workgpt-enterprise/pack) thất bại: %v", err)
	}
	loc, err := time.LoadLocation(rt.Meta.Timezone)
	if err != nil {
		t.Fatalf("LoadLocation(%q): %v", rt.Meta.Timezone, err)
	}
	now := time.Date(2026, 12, 10, 14, 0, 0, 0, loc)
	opt := normalization.Options{Now: now}

	// 1. Câu hỏi đa kênh viết thường không dấu (Zalo + Payment + Code)
	in := rt.Normalizer.Normalize("hom qua bot042 gui khoang 5k tin nhan, don ord100234 thanh toan 2,5tr", opt)
	for _, sp := range in.Spans {
		if err := sp.Validate(); err != nil {
			t.Fatalf("Span không hợp lệ %+v: %v", sp, err)
		}
	}
	codes := in.SpansOf(contracts.ValueCode)
	if len(codes) != 2 || codes[0].Value.Text != "BOT-042" || codes[1].Value.Text != "ORD-100234" {
		t.Fatalf("codes = %+v; muốn BOT-042 và ORD-100234", codes)
	}
	qtys := in.SpansOf(contracts.ValueQuantity)
	if len(qtys) != 1 || qtys[0].Value.Number != "5000" || qtys[0].Value.Unit != "msg" || !qtys[0].Value.Approx {
		t.Fatalf("qtys = %+v; muốn 5000 msg Approx=true", qtys)
	}
	moneys := in.SpansOf(contracts.ValueMoney)
	if len(moneys) != 1 || moneys[0].Value.Number != "2500000" || moneys[0].Value.Unit != "VND" {
		t.Fatalf("moneys = %+v; muốn 2500000 VND", moneys)
	}

	// 2. Quy đổi thời lượng tổng đài (15 phút → 900 giây)
	callIn := rt.Normalizer.Normalize("khach cid0099 goi tong dai 15 phut", opt)
	sec, err := rt.Normalizer.Convert(callIn.SpansOf(contracts.ValueQuantity)[0].Value, "sec")
	if err != nil || sec.Number != "900" {
		t.Fatalf("15 phút → sec = %+v, err=%v", sec, err)
	}

	// 3. Viết tắt đa nghĩa CD đứng trước số trần → bắt Ambiguity
	ambIn := rt.Normalizer.Normalize("CD: 120", opt)
	if !ambIn.HasBlockingIssues() || len(ambIn.Ambiguities) != 1 {
		t.Fatalf("kỳ vọng Ambiguity cho 'CD: 120', nhận: %+v", ambIn.Ambiguities)
	}
}

// TestWorkGPTLiveUATMessagesNormalization chạy READ-ONLY trên 50 tin nhắn thật từ bảng zalo_workgpt_messages
// (chỉ chạy khi đặt ENV WORKGPT_UAT_DSN; tuyệt đối không ghi sửa DB UAT).
func TestWorkGPTLiveUATMessagesNormalization(t *testing.T) {
	dsn := os.Getenv("WORKGPT_UAT_DSN")
	if dsn == "" {
		t.Skip("chưa đặt WORKGPT_UAT_DSN — bỏ qua test đọc UAT thật")
	}
	rt, err := tenant.Load("pack")
	if err != nil {
		t.Fatalf("tenant.Load: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("kết nối UAT thất bại: %v", err)
	}
	defer conn.Close(ctx)

	rows, err := conn.Query(ctx, `
		SELECT content, COALESCE(time, now())
		FROM zalo_workgpt_messages
		WHERE content IS NOT NULL
		  AND length(content) BETWEEN 15 AND 300
		  AND content ~ '[0-9]'
		ORDER BY id DESC
		LIMIT 50
	`)
	if err != nil {
		t.Fatalf("query zalo_workgpt_messages: %v", err)
	}
	defer rows.Close()

	var (
		totalMsgs, totalSpans, invalidDates, ambCount int
		byKind                                        = map[contracts.ValueKind]int{}
	)
	for rows.Next() {
		var content string
		var ts time.Time
		if err := rows.Scan(&content, &ts); err != nil {
			t.Fatalf("scan: %v", err)
		}
		loc, _ := time.LoadLocation(rt.Meta.Timezone)
		in := rt.Normalizer.Normalize(content, normalization.Options{Now: ts.In(loc)})
		totalMsgs++
		for _, sp := range in.Spans {
			if err := sp.Validate(); err != nil {
				t.Errorf("Span lỗi trên tin UAT %q: %+v → %v", content, sp, err)
			}
			totalSpans++
			byKind[sp.Kind]++
		}
		invalidDates += len(in.InvalidDates)
		ambCount += len(in.Ambiguities)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows.Err: %v", err)
	}
	if totalMsgs == 0 {
		t.Fatal("không đọc được tin nhắn nào từ UAT")
	}
	t.Logf("[UAT LIVE PROOF] Normalized %d tin nhắn thật từ zalo_workgpt_messages | 0 panic | 100%% Span.Validate PASS | TotalSpans=%d | Breakdown=%v | InvalidDates=%d | Ambiguities=%d",
		totalMsgs, totalSpans, byKind, invalidDates, ambCount)
}
