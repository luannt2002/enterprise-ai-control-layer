package main

import (
	"context"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/pgstore"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	"log/slog"
	"sync"
	"time"
)

func (a *app) loadInto(ctx context.Context, info pgstore.LoadInfo, entities []entityresolution.Entity, facts []sourceoftruth.Fact, docs []rag.Document) error {
	if l := ledgerOf(a.st); l != nil {
		return l.LoadWithVersion(ctx, info, entities, facts, docs)
	}
	return a.st.Load(ctx, entities, facts, docs)
}

type meteredModel struct {
	inner models.Gateway
	name  string
}

type usageKey struct{}

type usageAcc struct {
	mu     sync.Mutex
	calls  int
	tokens contracts.Usage
}

func (m *meteredModel) Generate(ctx context.Context, req models.Request) (contracts.Draft, error) {
	d, err := m.inner.Generate(ctx, req)
	if _, own := m.inner.(answerFallback); !own {
		countUsage(ctx, d.Usage)
	}
	return d, err
}

func countUsage(ctx context.Context, u contracts.Usage) {
	if acc, ok := ctx.Value(usageKey{}).(*usageAcc); ok {
		acc.mu.Lock()
		acc.calls++
		acc.tokens.InputTokens += u.InputTokens
		acc.tokens.OutputTokens += u.OutputTokens
		acc.tokens.CacheRead += u.CacheRead
		acc.tokens.CacheWrite += u.CacheWrite
		acc.mu.Unlock()
	}
}

const (
	answerBudget  = 600 * time.Second
	answerReserve = 3 * time.Second
)

type answerFallback struct {
	model  models.Gateway
	budget time.Duration
	log    *slog.Logger
}

func (f answerFallback) Generate(ctx context.Context, req models.Request) (contracts.Draft, error) {
	if req.Hybrid {
		return (&models.Extractive{}).Generate(ctx, req)
	}
	budget := f.budget
	if dl, ok := ctx.Deadline(); ok {
		budget = min(budget, time.Until(dl)-answerReserve)
	}
	var reason string
	switch {
	case req.Secret || traces.Sanitize(req.Question) != req.Question:
		reason = "câu có chuỗi giống bí mật, không gửi ra ngoài"
		f.log.Warn("model sinh câu: câu hỏi mang chuỗi giống bí mật, không gửi ra ngoài; lượt này trích nguyên văn")
	case budget <= 0:
		reason = "hạn lượt không đủ, không gọi model"
		f.log.Warn("model sinh câu: hạn lượt còn không đủ, không gọi model; lượt này trích nguyên văn")
	default:
		mctx, cancel := context.WithTimeout(ctx, budget)
		d, err := f.model.Generate(mctx, req)
		cancel()
		countUsage(ctx, d.Usage)
		if reason = f.unusable(d, err, req.Evidence); reason == "" {
			return d, nil
		}
	}

	x, err := (&models.Extractive{}).Generate(ctx, req)
	x.Model += " (dự phòng — " + reason + ")"
	return x, err
}

func (f answerFallback) unusable(d contracts.Draft, err error, ev []contracts.Evidence) string {
	if err != nil {
		fault, msg := traces.SanitizeError(err)
		if fault == contracts.FaultCode {
			f.log.Error("model sinh câu bị từ chối: lỗi CẤU HÌNH — kiểm EAIS_ANSWER_* (khoá / model / điểm cuối); lượt này trích nguyên văn", "fault", fault, "lỗi", msg)
		} else if contracts.IsThirdParty(err) && !contracts.Retryable(err) {
			f.log.Error("model sinh câu bị từ chối: TÀI KHOẢN nhà cung cấp (hết số dư / chưa thanh toán / không có quyền); lượt này trích nguyên văn", "fault", fault, "lỗi", msg)
		} else {
			f.log.Warn("model sinh câu lỗi: lượt này trích nguyên văn", "fault", fault, "lỗi", msg)
		}
		return "model lỗi " + fault
	}
	if v := validation.Bound(d, ev); !d.Refused && len(v) > 0 {
		f.log.Warn("model sinh câu trả bản nháp sai khuôn: lượt này trích nguyên văn", "vi_pham", v[0].Code, "so_claim", len(d.Claims))
		return "bản nháp sai khuôn " + v[0].Code
	}
	return ""
}

const rewriteTurns = 3

type meteredRewriter struct{ inner pipeline.QueryRewriter }

func (m meteredRewriter) Rewrite(ctx context.Context, req pipeline.RewriteRequest) (pipeline.RewriteResult, error) {
	r, err := m.inner.Rewrite(ctx, req)
	countUsage(ctx, r.Usage)
	return r, err
}

func (a *usageAcc) record(traceID, model string) pgstore.UsageRecord {
	a.mu.Lock()
	defer a.mu.Unlock()
	return pgstore.UsageRecord{TraceID: traceID, Model: model, Calls: a.calls, Tokens: a.tokens}
}
