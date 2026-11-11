package pipeline

import (
	"context"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

// Evidence trả đoạn tài liệu người hỏi được đọc cho MỘT câu — chặng S2 (chuẩn hoá, mở viết tắt) + S6 (truy xuất) của câu tri thức, KHÔNG
// S4 / S8 / S9: không phân loại, không sinh câu, không kiểm. Dành cho bên gọi tự dựng ngữ cảnh (cầu chat, lượt có tệp người hỏi gửi). Quyền đọc
// như lượt tri thức: chỉ các vai có capability của ý định tri thức knowledgeIntent (Policy.Holding, Q11), ACL / phạm vi tài liệu do chỉ mục kiểm.
// rep là vết của chặng truy xuất (đường, đoạn thêm, im vì sao) cho log của bên gọi; nhãn tài liệu tham khảo (reference_prefixes) gắn ở đây (lượt /v1/ask chưa gắn).
func (a *Ask) Evidence(ctx context.Context, pr contracts.Principal, knowledgeIntent, text string, k int) ([]contracts.Evidence, contracts.RetrievalReport, error) {
	var rep contracts.RetrievalReport
	if string(pr.TenantID) != a.RT.Meta.Tenant { // S1 như Handle
		return nil, rep, contracts.Errorf(contracts.FaultPolicy, "principal không thuộc tenant của runtime")
	}
	ctx = contracts.WithTenant(ctx, pr.TenantID) // RLS: tầng lưu trữ đặt GUC từ giá trị này
	ctx = context.WithValue(ctx, askedKey{}, text)
	def, ok := a.RT.Intents.Def(knowledgeIntent)
	if !ok {
		return nil, rep, contracts.Errorf(contracts.FaultCode, "pack không có ý định tri thức "+contracts.Quote(knowledgeIntent))
	}
	if a.Deps.Knowledge == nil {
		return nil, rep, contracts.Errorf(contracts.FaultCode, "chưa có chỉ mục tài liệu")
	}
	now := a.now()
	in := a.RT.Normalizer.Normalize(text, normalization.Options{Now: now})
	asOf, _ := knowledgeAsOf(in, now, askedText(ctx))
	qin := a.expandAbbr(in, now) // như answerKnowledge
	kctx := contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{AsOf: asOf, InScope: a.RT.Policy.InScope, Topic: KnowledgeTopic(qin),
		WholeTables: a.RT.Meta.WholeTables, TableSlots: a.RT.Meta.TableSlots, AdjacentChunks: a.RT.Meta.AdjacentChunks, Report: &rep, Answer: true})
	ev, err := a.Deps.Knowledge.Retrieve(kctx, a.RT.Policy.Holding(pr, def.Capability), qin.Raw, k)
	rep.Query = qin.Raw // sau Retrieve: chỉ mục dựng lại rep từ đầu
	return a.labelReferences(ev), rep, err
}
