package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/meta"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/execution/commands"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/pgstore"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

type store interface {
	entityresolution.Directory
	sourceoftruth.Store
	pipeline.KnowledgeRetriever
	SaveDecision(ctx context.Context, rec traces.Record) (bool, error)
	Decision(ctx context.Context, traceID string) (traces.Record, error)
	SaveUsage(ctx context.Context, u pgstore.UsageRecord) (bool, error)
	Usage(ctx context.Context, traceID string) ([]pgstore.UsageRecord, error)
	SaveQuarantine(ctx context.Context, loadID string, recs []pgstore.QuarantineRecord) (int, error)
	Quarantine(ctx context.Context, loadID string) ([]pgstore.QuarantineRecord, error)
	Load(ctx context.Context, entities []entityresolution.Entity, facts []sourceoftruth.Fact, docs []rag.Document) error
	Ping(ctx context.Context) error
	Ready(ctx context.Context) error
}

var _ store = (*pgstore.Store)(nil)

type loadLedger interface {
	LoadWithVersion(ctx context.Context, info pgstore.LoadInfo, entities []entityresolution.Entity, facts []sourceoftruth.Fact, docs []rag.Document) error
	LatestLoad(ctx context.Context) (pgstore.LoadRecord, error)
}

var _ loadLedger = (*pgstore.Store)(nil)

func ledgerOf(st store) loadLedger {
	l, _ := any(st).(loadLedger)
	return l
}

const dataVersionNone = "(chưa ghi nhận lần nạp)"

type config struct {
	Pack  string
	Data  string
	World string
	Now   string

	Answer bool
}

type app struct {
	rt       *tenant.Runtime
	sm       ingestion.SourceMap
	docsOnly bool
	st       store
	dataRoot string
	clock    func() time.Time
	model    *meteredModel

	rewriter pipeline.QueryRewriter
	history  pipeline.ConversationHistory
	dlp      *validation.DLPGuard
	log      *slog.Logger

	afterRead func()

	ask atomic.Pointer[pipeline.Ask]

	tools *commands.Tools
	cmds  map[string]*commands.Pipeline
}

func newApp(cfg config, st store, log *slog.Logger) (*app, error) {
	rt, err := tenant.Load(cfg.Pack)
	if err != nil {
		return nil, err
	}
	if !validTenantID(rt.Meta.Tenant) {
		return nil, fmt.Errorf("pack %s: tenant %q không hợp lệ (chữ thường, số, gạch ngang / dưới)", cfg.Pack, rt.Meta.Tenant)
	}
	sm, err := ingestion.LoadSources(filepath.Join(cfg.Pack, "sources.yaml"), rt)
	docsOnly := errors.Is(err, fs.ErrNotExist)
	if docsOnly && len(rt.Metrics.MetricIDs()) > 0 {
		return nil, fmt.Errorf("pack %s khai chỉ số nhưng thiếu sources.yaml: %w", cfg.Pack, err)
	}
	if err != nil && !docsOnly {
		return nil, err
	}
	if docsOnly {
		log.Info("pack chỉ tài liệu (không có sources.yaml): chỉ nạp docs/", "pack", cfg.Pack)
	}
	a := &app{rt: rt, sm: sm, docsOnly: docsOnly, st: st, dataRoot: cfg.Data, model: &meteredModel{inner: &models.Extractive{}, name: "extractive"}, log: log}

	if os.Getenv("EAIS_REWRITE_PROVIDER") != "" && rt.KnowledgeFallback == "" {
		log.Warn("EAIS_REWRITE_PROVIDER đặt nhưng pack không bật knowledge_fallback: lớp viết lại TẮT", "pack", cfg.Pack)
	} else if os.Getenv("EAIS_REWRITE_PROVIDER") != "" {
		r, err := models.NewRewriter(models.ServiceFromEnv("REWRITE"))
		if err != nil {
			return nil, fmt.Errorf("cấu hình viết lại câu hỏi (EAIS_REWRITE_*): %w", err)
		}
		a.rewriter, a.history = meteredRewriter{inner: r}, pipeline.NewMemoryHistory(rewriteTurns)
		log.Warn("BẬT viết lại câu hỏi: câu hỏi + các lượt hỏi đáp trước của cùng hội thoại (có chữ trích tài liệu) gửi ra dịch vụ ngoài")
	}

	switch answer := os.Getenv("EAIS_ANSWER_PROVIDER") != ""; {
	case !cfg.Answer:
	case answer != rt.Meta.AnswerModel:
		log.Warn("model sinh câu S8 TẮT: cần cả pack bật answer_model lẫn EAIS_ANSWER_PROVIDER", "pack", cfg.Pack, "answer_model", rt.Meta.AnswerModel,
			"EAIS_ANSWER_PROVIDER", answer)
	case answer:
		g, err := models.NewAnswerer(models.ServiceFromEnv("ANSWER"))
		if err != nil {
			return nil, fmt.Errorf("cấu hình model sinh câu (EAIS_ANSWER_*): %w", err)
		}
		a.model = &meteredModel{inner: answerFallback{model: g, budget: answerBudget, log: log}, name: g.Name()}
		log.Warn("BẬT model sinh câu S8: câu hỏi + các đoạn bằng chứng người hỏi được đọc gửi ra dịch vụ ngoài")
	}

	if err := a.configureKnowledge(); err != nil {
		return nil, fmt.Errorf("cấu hình truy hồi tri thức (pack.yaml): %w", err)
	}
	switch embed := os.Getenv("EAIS_EMBED_PROVIDER") != ""; {
	case embed != rt.Meta.HybridRetrieval:
		log.Warn("truy hồi lai TẮT: cần cả pack bật hybrid_retrieval lẫn EAIS_EMBED_PROVIDER", "pack", cfg.Pack, "hybrid_retrieval", rt.Meta.HybridRetrieval,
			"EAIS_EMBED_PROVIDER", embed)
	case embed:
		if err := a.enableHybrid(); err != nil {
			return nil, fmt.Errorf("cấu hình truy hồi lai (EAIS_EMBED_* / EAIS_RERANK_* / EAIS_RAG_*): %w", err)
		}
	}
	if a.clock, err = parseClock(cfg, rt); err != nil {
		return nil, err
	}
	if err := a.loadCommands(cfg.Pack); err != nil {
		return nil, err
	}
	dv, err := dataVersion(a.tenantDir())
	if err != nil {
		return nil, err
	}
	if ledgerOf(st) != nil {
		ctx, cancel := context.WithTimeout(context.Background(), saveTimeout)
		defer cancel()
		if dv, err = a.loadedVersion(ctx, contracts.TenantID(a.tenantID())); err != nil {
			return nil, fmt.Errorf("không đọc được phiên bản dữ liệu từ sổ nạp của kho: %w", err)
		}
	}
	a.setAsk(dv)
	return a, nil
}

func (a *app) enableHybrid() error {
	th, err := hybridThresholds(a.rt.Meta.RerankThresholds)
	if err != nil {
		return err
	}
	ps, ok := a.st.(*pgstore.Store)
	if !ok {
		return errors.New("truy hồi lai cần kho PG (vector lưu ở bảng document_vectors)")
	}
	e, err := models.NewEmbedder(models.ServiceFromEnv("EMBED"))
	if err != nil {
		return err
	}
	sem := &rag.Semantic{Embedder: e, Calibrator: buildCalibrator(th), MinScore: th.MinScore, ChunkFloor: th.ChunkFloor, MinRatio: th.MinRatio}
	if os.Getenv("EAIS_RERANK_PROVIDER") != "" {
		r, err := models.NewReranker(models.ServiceFromEnv("RERANK"))
		if err != nil {
			return err
		}
		sem.Reranker = r
	}
	if v := os.Getenv("EAIS_RAG_POOL"); v != "" {
		if sem.Pool, err = strconv.Atoi(v); err != nil || sem.Pool <= 0 {
			return fmt.Errorf("EAIS_RAG_POOL %q phải là số nguyên dương", v)
		}
	}
	ps.Semantic = sem
	a.log.Warn("BẬT truy hồi lai: chữ đoạn tài liệu của tenant + câu hỏi gửi ra dịch vụ nhúng; câu hỏi + đoạn ứng viên gửi ra dịch vụ xếp lại (nếu bật)",
		"không_gian", e.Name(), "xếp_lại", sem.Reranker != nil, "min_score", sem.MinScore, "ngưỡng_của_model", th.Model, "chunk_floor", sem.ChunkFloor,
		"min_ratio", sem.MinRatio)
	return nil
}

func hybridThresholds(t *meta.RerankThresholds) (meta.RerankThresholds, error) {
	v := os.Getenv("EAIS_RAG_MIN_SCORE")
	if t == nil {
		var th meta.RerankThresholds
		if v != "" {
			var err error
			if th.MinScore, err = strconv.ParseFloat(v, 64); err != nil || !(th.MinScore >= 0) || math.IsInf(th.MinScore, 0) {
				return th, fmt.Errorf("EAIS_RAG_MIN_SCORE %q phải là số ≥ 0", v)
			}
		}
		return th, nil
	}
	if v != "" {
		return *t, fmt.Errorf("pack.yaml khai rerank_thresholds nên EAIS_RAG_MIN_SCORE (%q) phải trống: một nguồn ngưỡng", v)
	}
	model := ""
	if os.Getenv("EAIS_RERANK_PROVIDER") != "" {
		model = os.Getenv("EAIS_RERANK_MODEL")
	}
	if model != t.Model {
		return *t, fmt.Errorf("pack.yaml rerank_thresholds chọn cho model xếp lại %q nhưng EAIS_RERANK_MODEL đang là %q (EAIS_RERANK_PROVIDER trống = không xếp lại): "+
			"chọn lại ngưỡng cho model này rồi sửa pack, hoặc đặt lại model cũ", t.Model, model)
	}
	return *t, nil
}

func (a *app) configureKnowledge() error {
	if a.rt.Meta.DLPProfile != "" || len(a.rt.Meta.CustomDLPPatterns) > 0 {
		custom := make([]validation.DLPRule, len(a.rt.Meta.CustomDLPPatterns))
		for i, r := range a.rt.Meta.CustomDLPPatterns {
			custom[i] = validation.DLPRule{Name: r.Name, Regex: r.Regex, Replacement: r.Replacement}
		}
		g, err := validation.NewDLPGuard(a.rt.Meta.DLPProfile, custom)
		if err != nil {
			return err
		}
		a.dlp = g
	}
	ps, ok := a.st.(*pgstore.Store)
	if !ok {
		return nil
	}
	if err := configureVectorBackend(ps); err != nil {
		return err
	}
	if a.rt.Meta.LexicalScoring == meta.LexicalBM25 {
		ps.LexicalScorer = rag.DefaultBM25Scorer()
	}
	if a.rt.Meta.RetrievalCacheTTLSeconds > 0 {
		ps.Cache = rag.NewRetrievalCache(time.Duration(a.rt.Meta.RetrievalCacheTTLSeconds)*time.Second, 512)
	}
	if len(a.rt.Meta.BoostRules) > 0 {
		rules := make([]rag.BoostRule, len(a.rt.Meta.BoostRules))
		for i, r := range a.rt.Meta.BoostRules {
			rules[i] = rag.BoostRule{
				Name:       r.Name,
				QueryRegex: r.QueryRegex,
				DocRegex:   r.DocRegex,
				Bonus:      r.Bonus,
				HeadBonus:  r.HeadBonus,
				HeadRunes:  r.HeadRunes,
			}
		}
		eng, err := rag.NewBoostEngine(rules)
		if err != nil {
			return err
		}
		ps.Booster = eng
	}
	return nil
}

func buildCalibrator(th meta.RerankThresholds) rag.ScoreCalibrator {
	switch th.Calibration {
	case meta.CalibrationRelativePeak:
		return rag.RelativePeakCalibrator{MinRawPeak: th.MinRawPeak}
	case meta.CalibrationSigmoidLogit:
		return rag.SigmoidLogitCalibrator{Scale: th.SigmoidScale, Bias: th.SigmoidBias}
	default:
		return nil
	}
}

func configureVectorBackend(ps *pgstore.Store) error {
	switch kind := strings.ToLower(strings.TrimSpace(os.Getenv("EAIS_VECTOR_BACKEND"))); kind {
	case "", "array":
		ps.VectorBackend = pgstore.ArrayVectorBackend{}
		return nil
	case "pgvector":
		b := pgstore.PgVectorBackend{Table: strings.TrimSpace(os.Getenv("EAIS_PGVECTOR_TABLE"))}
		if _, err := b.SchemaSQL(); err != nil {
			return err
		}
		ps.VectorBackend = b
		return nil
	default:
		return fmt.Errorf("EAIS_VECTOR_BACKEND %q không thuộc array | pgvector", kind)
	}
}

func (a *app) embed(ctx context.Context) (string, error) {
	ps, ok := a.st.(*pgstore.Store)
	if !ok || ps.Semantic == nil {
		return "", nil
	}
	added, removed, err := ps.EmbedKnowledge(ctx, contracts.TenantID(a.tenantID()))
	if err != nil {
		return "", fmt.Errorf("nhúng kho tri thức: %w", err)
	}
	sum := fmt.Sprintf("%s: %d vector mới, %d xoá", ps.Semantic.Embedder.Name(), added, removed)
	a.log.Info("đã đồng bộ vector kho tri thức", "tenant", a.tenantID(), "vector", sum)
	return sum, nil
}

func (a *app) loadCommands(packDir string) error {
	tools, err := commands.LoadTools(packDir, a.rt.Policy, a.rt.Metrics)
	if err != nil {
		return err
	}
	a.tools = tools
	if len(tools.Names()) == 0 {
		a.log.Warn("pack không có tool lệnh nào (tools.yaml vắng, đổi tên hay rỗng): không có route /v1/commands/<tool>", "pack", packDir)
	} else {
		a.log.Info("đã nạp tool lệnh của pack", "pack", packDir, "tools", strings.Join(tools.Names(), ","))
	}
	ts := commandStoreOf(a.st)
	if ts == nil {
		return nil
	}
	a.cmds = map[string]*commands.Pipeline{}
	for _, name := range tools.Names() {
		tool, _ := tools.Get(name)
		p, err := commands.New(commands.Deps{
			Tenant: a.tenantID(), Location: a.rt.Location, Tool: tool, Policy: a.rt.Policy, Catalog: a.rt.Metrics,
			Facts: a.st, Directory: a.st, Store: ts, PackVersion: a.rt.PackVersion, CodeVersion: buildRevision(), Now: a.now,
		})
		if err != nil {
			return fmt.Errorf("lệnh %s: %w", name, err)
		}
		a.cmds[name] = p
	}
	return nil
}
