package pipeline

import (
	"context"
	"fmt"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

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
