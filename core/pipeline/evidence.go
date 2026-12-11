package pipeline

import (
	"context"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

func (a *Ask) Evidence(ctx context.Context, pr contracts.Principal, knowledgeIntent, text string, k int) ([]contracts.Evidence, contracts.RetrievalReport, error) {
	var rep contracts.RetrievalReport
	if err := pr.Validate(); err != nil {
		return nil, rep, err
	}
	if string(pr.TenantID) != a.RT.Meta.Tenant {
		return nil, rep, contracts.Errorf(contracts.FaultPolicy, "principal không thuộc tenant của runtime")
	}
	ctx = contracts.WithTenant(ctx, pr.TenantID)
	if a.Deps.DLP != nil {
		text, _ = a.Deps.DLP.Scrub(text)
	}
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
	qin := a.expandAbbr(in, now)
	kctx := contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{AsOf: asOf, InScope: a.RT.Policy.InScope, Topic: KnowledgeTopic(qin),
		WholeTables: a.RT.Meta.WholeTables, TableSlots: a.RT.Meta.TableSlots, AdjacentChunks: a.RT.Meta.AdjacentChunks,
		EpochSignature: a.RT.PackVersion, Report: &rep, Answer: true})
	ev, err := a.Deps.Knowledge.Retrieve(kctx, a.RT.Policy.Holding(pr, def.Capability), qin.Raw, k)
	rep.Query = qin.Raw
	return a.labelReferences(ev), rep, err
}
