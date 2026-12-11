package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

type spyRetriever struct {
	gotQuery string
	ev       []contracts.Evidence
}

func (s *spyRetriever) Retrieve(_ context.Context, _ contracts.Principal, query string, _ int) ([]contracts.Evidence, error) {
	s.gotQuery = query
	return s.ev, nil
}

type spyModel struct {
	gotQuestion string
}

func (s *spyModel) Generate(_ context.Context, req models.Request) (contracts.Draft, error) {
	s.gotQuestion = req.Question
	return contracts.Draft{
		Text:   "Chính sách bảo hành áp dụng cho khách hàng.",
		Model:  "spy",
		Claims: []contracts.Claim{{Text: "Chính sách bảo hành áp dụng cho khách hàng.", EvidenceIDs: []string{"DOC#0"}}},
	}, nil
}

func TestAnswerKnowledgeScrubsInputPIIBeforeOutboundCalls(t *testing.T) {
	norm, err := normalization.Compile(normalization.Lexicon{})
	if err != nil {
		t.Fatal(err)
	}
	dlp, err := validation.NewDLPGuard(validation.DLPProfileVNStandard, nil)
	if err != nil {
		t.Fatal(err)
	}
	ret := &spyRetriever{ev: []contracts.Evidence{{
		ID:     "DOC#0",
		Kind:   contracts.EvidencePassage,
		Text:   "Chính sách bảo hành áp dụng cho khách hàng.",
		Source: contracts.SourceRef{SourceType: "document", Name: "Policy", DocumentID: "DOC"},
	}}}
	mod := &spyModel{}
	cat, err := sourceoftruth.Compile(nil, nil, func(string) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	rt := &tenant.Runtime{
		Normalizer: norm,
		Metrics:    cat,
		Policy:     policy.Policy{},
		Templates:  map[string]string{"knowledge_answer": "{procedure}", "no_knowledge": "none", "fallback_unverified": "fallback"},
	}
	a := &Ask{RT: rt, Deps: Deps{Knowledge: ret, Model: mod, DLP: dlp}}
	pr := contracts.Principal{ID: "u1", TenantID: "t1", Kind: contracts.PrincipalUser, Roles: []string{"emp"}}
	raw := "Khách hàng 0912345678 email test@example.com hỏi chính sách bảo hành"
	in := norm.Normalize(raw, normalization.Options{Now: time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)})
	var resp contracts.AskResponse
	var why traces.Why
	tr := traces.New(nil)
	ctx := context.WithValue(context.Background(), askedKey{}, raw)

	if err := a.answerKnowledge(ctx, tr, time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC), pr, in, in, "knowledge_answer", &resp, false, "", &why); err != nil {
		t.Fatalf("answerKnowledge error: %v", err)
	}
	for _, secret := range []string{"0912345678", "test@example.com"} {
		if strings.Contains(ret.gotQuery, secret) {
			t.Errorf("outbound retriever query leaked PII %q: %q", secret, ret.gotQuery)
		}
		if strings.Contains(mod.gotQuestion, secret) {
			t.Errorf("outbound model question leaked PII %q: %q", secret, mod.gotQuestion)
		}
	}
	if !strings.Contains(ret.gotQuery, "[SĐT ĐÃ CHE]") || !strings.Contains(mod.gotQuestion, "[EMAIL ĐÃ CHE]") {
		t.Errorf("expected DLP placeholders in outbound calls, ret=%q mod=%q", ret.gotQuery, mod.gotQuestion)
	}
}
