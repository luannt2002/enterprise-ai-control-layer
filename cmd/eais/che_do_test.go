package main

import (
	"context"
	"log/slog"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
)

// Bước 10 (answer_mode bang_chung_va_kien_thuc_nghe): ứng dụng bọc model sinh câu trong answerFallback, lớp này thay bản nháp "sai khuôn"
// (validation.Bound) bằng bản trích nguyên văn. Bản nháp có kiểu — ý kiến thức nghề không trỏ đoạn nào, kể cả khi lượt không có bằng chứng — phải tới
// nguyên vẹn S9 của luồng hỏi; ý "bang_chung" trỏ đoạn ngoài ngữ cảnh, hay ý kiểu lạ ("tinh_ra" — không còn kiểu phép tính) không id, vẫn là sai khuôn
// như cũ.
func TestAnswerFallbackGiuBanNhapCoKieu(t *testing.T) {
	tra := func(y ...contracts.Claim) answerFallback {
		g := gatewayFunc(func(context.Context, models.Request) (contracts.Draft, error) {
			return contracts.Draft{Text: "ý", Claims: y, Model: "m"}, nil
		})
		return answerFallback{model: g, budget: answerBudget, log: slog.New(slog.DiscardHandler)}
	}
	nghe := contracts.Claim{Kind: contracts.ClaimExpert, Text: "Rỗ thường do bọt khí chưa thoát kịp."}
	nghe2 := contracts.Claim{Kind: contracts.ClaimExpert, Text: "Nên khuấy chậm và để yên trước khi phủ."}
	for _, ev := range [][]contracts.Evidence{nil, {{ID: "D#1", Text: "đoạn"}}} {
		d, err := tra(nghe, nghe2).Generate(context.Background(), models.Request{Question: "Vì sao mẫu bị rỗ?", Evidence: ev, Expert: true})
		if err != nil || d.Verbatim || len(d.Claims) != 2 || d.Model != "m" {
			t.Errorf("%d đoạn: bản nháp có kiểu phải giữ nguyên, được %+v %v", len(ev), d, err)
		}
	}
	bia := contracts.Claim{Kind: contracts.ClaimEvidence, Text: "Theo tài liệu, do bọt khí.", EvidenceIDs: []string{"D#9"}}
	tinh := contracts.Claim{Kind: "tinh_ra", Text: "2 kg × 2 % = 0,04 kg"}
	for ten, y := range map[string]contracts.Claim{"ý bang_chung trỏ đoạn ngoài ngữ cảnh": bia, "ý kiểu lạ không id": tinh} {
		d, err := tra(nghe, y).Generate(context.Background(), models.Request{Question: "Vì sao mẫu bị rỗ?", Evidence: []contracts.Evidence{{ID: "D#1", Text: "đoạn"}},
			Expert: true})
		if err != nil || !d.Verbatim {
			t.Errorf("%s: sai khuôn như cũ (trích dự phòng), được %+v %v", ten, d, err)
		}
	}
}
