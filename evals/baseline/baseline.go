package baseline

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync/atomic"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

const DefaultTopK = 10

const openRole = "*"

type RAG struct {
	TopK int

	Preamble string

	index *rag.MemoryIndex
	model models.Gateway
	calls atomic.Int64
}

func New(tenant string, paragraphs []string, docs []rag.Document, model models.Gateway) *RAG {
	all := make([]rag.Document, 0, len(paragraphs)+len(docs))
	for _, p := range paragraphs {
		if p = strings.Join(strings.Fields(p), " "); p != "" {
			all = append(all, rag.Document{ID: fmt.Sprintf("P-%06d", len(all)+1), Tenant: tenant, Body: p, ACL: []string{openRole}})
		}
	}
	for _, d := range docs {
		d.ACL = []string{openRole}
		all = append(all, d)
	}
	return &RAG{TopK: DefaultTopK, index: rag.NewMemoryIndex(tenant, all), model: model}
}

func (b *RAG) Ask(ctx context.Context, pr contracts.Principal, question string) (contracts.AskResponse, error) {
	if b.model == nil {
		return contracts.AskResponse{}, errors.New("baseline cần gateway model")
	}
	k := b.TopK
	if k <= 0 {
		k = DefaultTopK
	}
	reader := contracts.Principal{ID: pr.ID, TenantID: pr.TenantID, Kind: pr.Kind, Roles: []string{openRole}}

	ev, err := b.index.Retrieve(ctx, reader, question, math.MaxInt)
	if err != nil {
		return contracts.AskResponse{}, err
	}
	sort.SliceStable(ev, func(i, j int) bool {
		if si, sj := math.Round(ev[i].Confidence*1e9), math.Round(ev[j].Confidence*1e9); si != sj {
			return si > sj
		}
		return ev[i].ID < ev[j].ID
	})
	if len(ev) > k {
		ev = ev[:k]
	}
	b.calls.Add(1)
	mq := question
	if b.Preamble != "" {
		mq = b.Preamble + "\n" + question
	}
	draft, err := b.model.Generate(ctx, models.Request{Question: mq, Evidence: ev})
	if err != nil {
		return contracts.AskResponse{}, err
	}
	outcome := contracts.OutcomeResolved
	if len(ev) == 0 {
		outcome = contracts.OutcomeInsufficientEvidence
	}
	return contracts.AskResponse{Route: contracts.RouteRAG, Outcome: outcome, Answer: draft.Text}, nil
}

func (b *RAG) ModelCalls() int { return int(b.calls.Load()) }

func (b *RAG) ResetModelCalls() { b.calls.Store(0) }
