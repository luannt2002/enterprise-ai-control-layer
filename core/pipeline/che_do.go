package pipeline

import (
	"context"
	"fmt"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

// typedBody dựng phần trả lời của bản nháp có kiểu (chế độ bang_chung_va_kien_thuc_nghe) bằng khuôn của pack: các ý từ tài liệu theo thứ tự, rồi phần
// kiến thức nghề bọc trong mẫu knowledge_expert. Không ý nào từ tài liệu (doc = false): cả phần là mẫu knowledge_expert_only. Dựng TRƯỚC S9 để vết S8 /
// S10 đối chiếu đúng chữ giao; S9 kiểm các ý gốc (draft.Claims), không kiểm chữ của mẫu. Ý kiểu lạ không bao giờ đứng như chữ của tài liệu: nó vào phần
// kiến thức nghề, và S9 chặn cả câu.
func (a *Ask) typedBody(d contracts.Draft) (body string, doc bool) {
	var docs, exp []string
	for _, c := range d.Claims {
		if c.Kind == contracts.ClaimEvidence {
			docs = append(docs, c.Text)
		} else {
			exp = append(exp, c.Text)
		}
	}
	if len(docs) == 0 {
		return a.render("knowledge_expert_only", map[string]string{"procedure": strings.Join(exp, " ")}), false
	}
	body = strings.Join(docs, " ")
	if len(exp) > 0 {
		body += "\n" + a.render("knowledge_expert", map[string]string{"procedure": strings.Join(exp, " ")})
	}
	return body, true
}

// noteTyped ghi S8 của bản nháp có kiểu: kiểu và số id đoạn của TỪNG ý (không in chữ của ý — bản nháp S9 loại thì vết không mang chữ của nó, V8AS-06;
// kiểu lạ không in nguyên văn vì đó là chữ của model), rồi dòng bản nháp nói rõ câu ghép bằng khuôn của pack từ nguyên văn các ý của model.
func (a *Ask) noteTyped(ctx context.Context, why *traces.Why, prefix string, d contracts.Draft) {
	if a.noWhy {
		return
	}
	ys := make([]string, len(d.Claims))
	for i, c := range d.Claims {
		kind := c.Kind
		if kind != contracts.ClaimEvidence && kind != contracts.ClaimExpert {
			kind = "kiểu không hợp lệ"
		}
		ys[i] = fmt.Sprintf("ý %d %s (%d id đoạn)", i+1, kind, len(c.EvidenceIDs))
	}
	why.Generate.Reason("%schế độ %s: bản nháp gồm %d ý — %s; câu giao dựng bằng khuôn của pack (đầu nguồn cho ý từ tài liệu, nhãn kiến thức nghề), "+
		"S9 kiểm từng ý theo kiểu: số chỉ được có ở ý bang_chung và phải có trong bằng chứng", prefix, a.RT.Meta.AnswerMode, len(d.Claims), strings.Join(ys, ", "))
	model := d.Model
	if model == "" {
		model = "(không khai tên)"
	}
	a.noteDraft(ctx, why, prefix, "ghép bằng khuôn của pack từ nguyên văn các ý do model "+model+" viết", d.Text)
}
