package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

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
)

// store là phần của kho mà ứng dụng dùng; *pgstore.Store hiện thực. Giao diện hẹp để test chèn được lỗi (ghi vết thất bại, panic
// trong luồng hỏi) mà không cần giết PG; hành vi thật (RLS, ghi lại không nhân đôi) do test có PG kiểm trên chính *pgstore.Store.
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

// loadLedger là phần TUỲ CHỌN của kho: sổ nạp (migration 0006). *pgstore.Store ghi phiên bản của lần nạp CÙNG giao dịch thay dữ liệu và đọc lại dòng
// mới nhất của tenant; kho bộ nhớ của test không có sổ nên app dùng phiên bản nó tự nhớ (loadedVersion). Tách khỏi store như commands.Store: giao
// diện store của app không đổi, kho nào không có sổ đơn giản không có phiên bản bền.
type loadLedger interface {
	LoadWithVersion(ctx context.Context, info pgstore.LoadInfo, entities []entityresolution.Entity, facts []sourceoftruth.Fact, docs []rag.Document) error
	LatestLoad(ctx context.Context) (pgstore.LoadRecord, error)
}

var _ loadLedger = (*pgstore.Store)(nil)

func ledgerOf(st store) loadLedger {
	l, _ := any(st).(loadLedger)
	return l
}

// dataVersionNone là phiên bản mà vết khai khi PG không có lần nạp nào được ghi nhận cho tenant (chưa từng nạp, hoặc dữ liệu được nạp bằng đường không
// kèm phiên bản): nói rõ là chưa biết, không bịa một băm từ thư mục trên đĩa.
const dataVersionNone = "(chưa ghi nhận lần nạp)"

// config là đầu vào dựng app. Không có giá trị mặc định mang tên tenant: đường dẫn pack / dữ liệu do người chạy (hoặc script) đưa.
type config struct {
	Pack  string // thư mục pack của MỘT tenant
	Data  string // thư mục gốc dữ liệu: <Data>/<tenant>/… (đầu ra của bộ sinh, hoặc dữ liệu nguồn của tenant)
	World string // world.yaml: nguồn principal dev và đồng hồ "world" (chỉ cần khi serve)
	Now   string // "" = đồng hồ thật của tenant · "world" = ngày tham chiếu của world.yaml + 10 giờ (như đường đo WIN) · RFC3339
	// Answer: dựng model sinh câu S8 (D-RAG-08) khi pack + biến môi trường bật — chỉ lệnh serve; ingest không hỏi nên không dựng, không kiểm EAIS_ANSWER_*
	Answer bool
}

// app gom những gì dùng chung giữa CLI và HTTP: runtime của pack, bản đồ nguồn, kho, luồng hỏi.
type app struct {
	rt       *tenant.Runtime
	sm       ingestion.SourceMap
	docsOnly bool // pack không có sources.yaml: tenant chỉ có tài liệu (docs/ + acl.json), không nạp số liệu / danh mục thực thể
	st       store
	dataRoot string
	clock    func() time.Time // nil = đồng hồ của tenant
	model    *meteredModel
	// rewriter, history: lớp viết lại câu hỏi bằng model + lịch sử hội thoại (D-RAG-06) — nil khi EAIS_REWRITE_PROVIDER trống. Dựng MỘT lần ở
	// newApp: setAsk dựng Ask mới mỗi lần nạp, đặt lịch sử ở đó là xoá sạch hội thoại sau mỗi lần nạp.
	rewriter pipeline.QueryRewriter
	history  pipeline.ConversationHistory
	log      *slog.Logger
	// afterRead chỉ để test: chạy sau khi bộ nạp đã đọc hết nguồn, trước khi băm lại thư mục (chèn thay đổi dữ liệu giữa chừng).
	afterRead func()
	// ask là luồng hỏi nền. Deps của Ask là giá trị (DataVersion nằm trong đó) nên nạp lại dữ liệu không sửa tại chỗ — sẽ là data race với các
	// lượt đang chạy — mà dựng Ask mới rồi thế con trỏ; lượt đang chạy dùng nốt bản cũ. DataVersion của nó là phiên bản app biết lúc dựng / nạp:
	// với kho có sổ nạp, MỖI lượt dùng askFor(phiên bản đọc từ sổ) chứ không dùng thẳng nó (xem loadedVersion).
	ask atomic.Pointer[pipeline.Ask]
	// tools là tools.yaml của pack, đã nạp và kiểm chéo với policy và danh mục chỉ số (HOP-DONG §4.3): cấu hình hỏng thì newApp lỗi nên không có
	// app nào chạy. cmds là pipeline lệnh theo tên tool, mỗi tool một route lệnh (server.handler); rỗng khi kho không có kho phiếu (bản dựng thử
	// bằng kho bộ nhớ), khi đó không có route lệnh nào.
	tools *commands.Tools
	cmds  map[string]*commands.Pipeline
}

// newApp tải pack, bản đồ nguồn, đồng hồ; kiểm thư mục dữ liệu dùng được rồi dựng luồng hỏi trên kho st. Kho có sổ nạp: phiên bản nền của luồng hỏi
// là dòng mới nhất của sổ (đọc một lần lúc khởi động); kho không có sổ: băm thư mục trên đĩa (dữ liệu nạp thẳng từ thư mục đó).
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
	if docsOnly && len(rt.Metrics.MetricIDs()) > 0 { // pack có chỉ số mà mất sources.yaml: chặn, không phục vụ số liệu rỗng trong im lặng
		return nil, fmt.Errorf("pack %s khai chỉ số nhưng thiếu sources.yaml: %w", cfg.Pack, err)
	}
	if err != nil && !docsOnly {
		return nil, err
	}
	if docsOnly {
		log.Info("pack chỉ tài liệu (không có sources.yaml): chỉ nạp docs/", "pack", cfg.Pack)
	}
	a := &app{rt: rt, sm: sm, docsOnly: docsOnly, st: st, dataRoot: cfg.Data, model: &meteredModel{inner: &models.Extractive{}, name: "extractive"}, log: log}
	// pack phải tự bật đường tri thức (knowledge_fallback): pack chưa bật — như pack tham chiếu construction, S4 chỉ bằng luật (D-AI-02) — không gọi model
	// dù biến môi trường có đặt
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
	// D-RAG-08: S8 sinh câu bằng model CHỈ khi pack bật answer_model VÀ EAIS_ANSWER_PROVIDER đặt (biến còn lại thiếu = lỗi cấu hình, chặn lúc khởi
	// động). Thiếu một trong hai — như pack tham chiếu construction — thì trích nguyên văn, 0 lời gọi model.
	switch answer := os.Getenv("EAIS_ANSWER_PROVIDER") != ""; {
	case !cfg.Answer: // lệnh không hỏi (ingest): không dựng model, không kiểm EAIS_ANSWER_*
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
	// D-RAG-09: truy hồi lai CHỈ khi pack bật hybrid_retrieval VÀ EAIS_EMBED_PROVIDER đặt — như answer_model: .env có khoá không tự gửi tài liệu
	// của pack chưa bật ra ngoài. serveDev nhúng phần còn thiếu trước khi nghe; ingest nhúng sau khi nạp (thiếu vector thì lượt hỏi lỗi).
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
	dv, err := dataVersion(a.tenantDir()) // cũng là kiểm thư mục dữ liệu: có, là thư mục, không rỗng — serve không khởi động trên thư mục hỏng
	if err != nil {
		return nil, err
	}
	if ledgerOf(st) != nil { // phiên bản nền là của PG, KHÔNG phải của thư mục trên đĩa (thư mục có thể chưa từng được nạp: R2-01)
		ctx, cancel := context.WithTimeout(context.Background(), saveTimeout) // cùng hạn với một lần lưu vết: một truy vấn nhỏ
		defer cancel()
		if dv, err = a.loadedVersion(ctx, contracts.TenantID(a.tenantID())); err != nil {
			return nil, fmt.Errorf("không đọc được phiên bản dữ liệu từ sổ nạp của kho: %w", err)
		}
	}
	a.setAsk(dv)
	return a, nil
}

// enableHybrid dựng truy hồi lai từ biến môi trường: embedder bắt buộc; reranker khi EAIS_RERANK_PROVIDER đặt; ngưỡng theo hybridThresholds; số đoạn
// xếp lại như bộ đo (EAIS_RAG_POOL). Chỉ dựng, không gửi gì ra ngoài: nhúng ở embed (serveDev, ingest).
func (a *app) enableHybrid() error {
	th, err := hybridThresholds(a.rt.Meta.RerankThresholds) // trước kho: lệch pack ↔ model xếp lại là lỗi cấu hình, báo dù kho nào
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
	sem := &rag.Semantic{Embedder: e, MinScore: th.MinScore, ChunkFloor: th.ChunkFloor, MinRatio: th.MinRatio}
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

// hybridThresholds trả ngưỡng của đường lai (MinScore, ChunkFloor, MinRatio). Pack khai rerank_thresholds: lấy từ pack, sau khi kiểm model xếp lại
// đang cấu hình (EAIS_RERANK_MODEL khi EAIS_RERANK_PROVIDER đặt — đúng Name() của reranker) là model đã dùng chọn ngưỡng; EAIS_RAG_MIN_SCORE phải trống
// (một nguồn ngưỡng). Lệch thì lỗi và app KHÔNG khởi động. Đóng như kiểm không gian vector (thiếu vector thì lượt hỏi lỗi, không hạ về từ khoá) nhưng
// sớm hơn — lúc khởi động, vì lệch là cấu hình tĩnh: ngưỡng chọn cho model khác là ngưỡng sai, chạy tiếp hay hạ về từ khoá đều âm thầm đổi chất lượng
// câu trả lời. Pack không khai: EAIS_RAG_MIN_SCORE như cũ, không sàn từng đoạn.
func hybridThresholds(t *meta.RerankThresholds) (meta.RerankThresholds, error) {
	v := os.Getenv("EAIS_RAG_MIN_SCORE")
	if t == nil {
		var th meta.RerankThresholds
		if v != "" {
			var err error
			if th.MinScore, err = strconv.ParseFloat(v, 64); err != nil || !(th.MinScore >= 0) || math.IsInf(th.MinScore, 0) { // !(≥ 0): NaN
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
		model = os.Getenv("EAIS_RERANK_MODEL") // như ServiceFromEnv("RERANK").Model; cổng TestKhongCoDuongGoiModelThat chỉ cho ServiceFromEnv trong New<Vai>(…)
	}
	if model != t.Model {
		return *t, fmt.Errorf("pack.yaml rerank_thresholds chọn cho model xếp lại %q nhưng EAIS_RERANK_MODEL đang là %q (EAIS_RERANK_PROVIDER trống = không xếp lại): "+
			"chọn lại ngưỡng cho model này rồi sửa pack, hoặc đặt lại model cũ", t.Model, model)
	}
	return *t, nil
}

// embed nhúng chữ còn thiếu của kho tri thức tenant và xoá vector thừa (pgstore EmbedKnowledge); không làm gì khi truy hồi lai tắt.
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

// loadCommands nạp tools.yaml của pack ngay sau tenant.Load (core/tenant không biết tệp này: luồng hỏi và công cụ đo giữ nguyên hành vi nạp) và
// dựng pipeline lệnh cho từng tool. Cấu hình hỏng thì trả lỗi gom đủ thông tin: ứng dụng không khởi động (HOP-DONG §4.3, A12). Số liệu, danh mục
// thực thể và đồng hồ là của chính app (luồng hỏi cũng đọc chúng từ đó); kho phiếu là của kho (commandStoreOf).
func (a *app) loadCommands(packDir string) error {
	tools, err := commands.LoadTools(packDir, a.rt.Policy, a.rt.Metrics)
	if err != nil {
		return err
	}
	a.tools = tools
	if len(tools.Names()) == 0 { // route lệnh sẽ im lặng thành 404: nói ra lúc khởi động (soát K3, K3S-02; chú thích của LoadTools đòi vậy)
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

// commandStoreOf trả kho phiếu của st, hoặc nil khi st không có. *pgstore.Store mở được giao dịch đã đặt tenant (commands.TxBeginner) nên được bọc
// bằng kho PG của phiếu; một kho tự cài commands.Store (bản dựng thử) thì dùng thẳng. Giao diện store của app không đổi: kho bộ nhớ có sẵn của
// test vẫn là một store và đơn giản là không có lệnh.
func commandStoreOf(st store) commands.Store {
	switch s := any(st).(type) {
	case commands.Store:
		return s
	case commands.TxBeginner:
		return commands.NewPGStore(s)
	}
	return nil
}

// tenantID là tenant của pack mà app này phục vụ: MỘT tenant mỗi tiến trình.
func (a *app) tenantID() string { return a.rt.Meta.Tenant }

func (a *app) tenantDir() string { return filepath.Join(a.dataRoot, a.tenantID()) }

// setAsk dựng luồng hỏi trên kho cho phiên bản dữ liệu dv. Model SINH CÂU mặc định là model tất định (extractive): không có đường tới model
// trả tiền (docs/PROMPT-BUILD-EAIS.md §9.3; test TestKhongCoDuongGoiModelThat giữ điều đó). Hai ngoại lệ đã quyết: lớp viết lại câu hỏi
// khi EAIS_REWRITE_* được đặt (D-RAG-06) — model chỉ đề xuất câu hỏi; S8 sinh câu bằng model khi pack bật answer_model và EAIS_ANSWER_* được
// đặt (D-RAG-08, answerFallback). Dự phòng S4 bật theo pack (knowledge_fallback, D-RAG-03): dò chính kho tri thức của lượt, không gọi model.
func (a *app) setAsk(dv string) {
	d := pipeline.Deps{Directory: a.st, Facts: a.st, Knowledge: a.st, Model: a.model, DataVersion: dv, Now: a.clock,
		Rewriter: a.rewriter, History: a.history}
	if name := a.rt.KnowledgeFallback; name != "" {
		d.IntentFallback = pipeline.KnowledgeProbeFor(a.st, name, a.rt.KnowledgeMinCover)
	}
	a.ask.Store(&pipeline.Ask{RT: a.rt, Deps: d})
}

// dataVersionNow là phiên bản dữ liệu nền mà app đang nhớ (lúc dựng, hoặc lúc nạp xong gần nhất của chính app này). Vết KHÔNG lấy từ đây khi kho có
// sổ nạp: một lần nạp ở tiến trình khác (eais ingest) đổi PG mà app này không biết — xem loadedVersion.
func (a *app) dataVersionNow() string { return a.ask.Load().Deps.DataVersion }

// loadedVersion là phiên bản dữ liệu mà MỘT lượt phải ghi vào vết (R2-01). Kho có sổ nạp: phiên bản của lần nạp đã COMMIT mới nhất của tenant, đọc từ PG
// mỗi lần gọi (một truy vấn nhỏ) — nên nó đúng cả khi thư mục trên đĩa đổi, khi server trỏ nhầm thư mục, và khi PG vừa được nạp bằng CLI; chưa có lần nạp
// nào được ghi nhận thì dataVersionNone. Kho không có sổ (bộ nhớ của test): phiên bản app tự nhớ, đúng vì dữ liệu nạp thẳng từ thư mục đó. Lượt đọc phiên
// bản TRƯỚC khi chạy: lần nạp commit giữa chừng lượt vẫn có thể làm lượt đọc dữ liệu mới nhưng khai phiên bản cũ (giới hạn đã biết ở README).
func (a *app) loadedVersion(ctx context.Context, tenant contracts.TenantID) (string, error) {
	l := ledgerOf(a.st)
	if l == nil {
		return a.dataVersionNow(), nil
	}
	rec, err := l.LatestLoad(contracts.WithTenant(ctx, tenant))
	switch {
	case errors.Is(err, pgstore.ErrNotFound), err == nil && rec.DataVersion == "":
		return dataVersionNone, nil
	case err != nil:
		return "", err
	}
	return rec.DataVersion, nil
}

// askFor là luồng hỏi cho MỘT lượt: bản chép của luồng nền với phiên bản dữ liệu dv của lượt đó (Deps là giá trị, không sửa tại chỗ).
func (a *app) askFor(dv string) *pipeline.Ask {
	k := *a.ask.Load()
	k.Deps.DataVersion = dv
	return &k
}

// now là đồng hồ của lượt (dùng cho bản ghi lỗi, nơi Handle không trả Decision).
func (a *app) now() time.Time {
	if a.clock != nil {
		return a.clock().In(a.rt.Location)
	}
	return a.rt.Now()
}

// versions là ba phiên bản gắn vào bản ghi của lượt lỗi và lượt lệnh; dv là phiên bản dữ liệu của lượt đó (loadedVersion), rỗng khi không đọc được.
func (a *app) versions(dv string) traces.Versions {
	return traces.Versions{Pack: a.rt.PackVersion, Code: buildRevision(), Data: dv}
}

// parseClock đọc cờ -now. "world" cho đúng đồng hồ của đường đo WIN (ngày tham chiếu của world.yaml lúc 10:00 giờ tenant) để câu
// "hôm qua" rơi vào dữ liệu seed; rỗng là đồng hồ thật.
func parseClock(cfg config, rt *tenant.Runtime) (func() time.Time, error) {
	switch cfg.Now {
	case "":
		return nil, nil
	case "world":
		w, err := loadWorld(cfg.World)
		if err != nil {
			return nil, err
		}
		ref, err := time.ParseInLocation("2006-01-02", w.ReferenceDate, rt.Location)
		if err != nil {
			return nil, fmt.Errorf("world %s: reference_date %q: %w", cfg.World, w.ReferenceDate, err)
		}
		t := ref.Add(10 * time.Hour)
		return func() time.Time { return t }, nil
	}
	t, err := time.Parse(time.RFC3339, cfg.Now)
	if err != nil {
		return nil, fmt.Errorf("-now %q: muốn rỗng, \"world\" hoặc RFC3339: %w", cfg.Now, err)
	}
	return func() time.Time { return t }, nil
}

// tenantSlug là dạng hợp lệ của tenant khi dùng làm tên thư mục: không có "/", "..", khoảng trắng.
var tenantSlug = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

func validTenantID(id string) bool { return tenantSlug.MatchString(id) }

// dataVersion là băm nội dung MỌI tệp dưới dir: sha256 của các dòng "<đường dẫn tương đối>\x00<sha256 nội dung>" xếp tăng dần. Thêm,
// sửa, xoá hay đổi tên một tệp đều đổi nó; cùng nội dung ở thư mục khác cho cùng giá trị. Thư mục rỗng hoặc không có là lỗi: không
// nạp "không gì" rồi báo là một phiên bản.
func dataVersion(dir string) (string, error) {
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return "", contracts.Label(contracts.Infra("data_dir"), fmt.Errorf("thư mục dữ liệu %s không có hoặc không phải thư mục", dir))
	}
	var lines []string
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		lines = append(lines, filepath.ToSlash(rel)+"\x00"+hex.EncodeToString(h.Sum(nil)))
		return nil
	})
	if err != nil {
		return "", contracts.Label(contracts.Infra("data_dir"), err)
	}
	if len(lines) == 0 {
		return "", contracts.Label(contracts.Infra("data_dir"), fmt.Errorf("thư mục dữ liệu %s rỗng", dir))
	}
	sort.Strings(lines)
	h := sha256.New()
	for _, l := range lines {
		io.WriteString(h, l+"\n")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// loadIDOf là mã lần nạp: băm của (nội dung dữ liệu, phiên bản pack, phiên bản mã). Cùng ba thứ ⇒ cùng mã ⇒ nạp lại không nhân đôi
// bản ghi cách ly (SaveQuarantine bỏ qua dòng y nguyên). Đổi dữ liệu hoặc pack ⇒ mã mới, bản ghi cách ly của lần nạp cũ giữ nguyên
// làm lịch sử. Phiên bản mã nằm trong mã vì cách ly do bộ nạp quyết: mã nạp đổi cách diễn đạt lý do cho cùng khoá thì là một lần
// nạp mới, không phải xung đột "cùng mã mà khác nội dung" khoá cứng người vận hành (xem platform/pgstore/vet.go).
func loadIDOf(dataVersion, packVersion, codeVersion string) string {
	sum := sha256.Sum256([]byte(dataVersion + "\n" + packVersion + "\n" + codeVersion))
	return "load-" + hex.EncodeToString(sum[:8])
}

// ingestReport là kết quả một lần nạp.
type ingestReport struct {
	LoadID        string `json:"load_id"`
	DataVersion   string `json:"data_version"`
	PackVersion   string `json:"pack_version"`
	Observations  int    `json:"observations"`
	Documents     int    `json:"documents"` // số bản tài liệu đã nạp (kể cả bản bị cổng chất lượng giữ)
	Quarantined   int    `json:"quarantined"`
	NewQuarantine int    `json:"quarantine_new"` // bản ghi cách ly GHI MỚI; 0 khi nạp lại cùng mã
	// Held: số bản tài liệu cổng chất lượng giữ lại (chờ soát, KHÔNG được công bố ở lần nạp này); Holds: "mã@vN: lý do" của từng bản (F-018).
	Held  int      `json:"held"`
	Holds []string `json:"holds,omitempty"`
	// KeptPublished: "mã@vN: lý do của cổng" — bản cổng muốn giữ lại nhưng kho ĐANG công bố đúng nội dung đó, nên giữ nguyên công bố
	// (pgstore Load, rag.KeepPublished): cảnh báo cho người nạp, không phải lỗi.
	KeptPublished []string `json:"kept_published,omitempty"`
	Vectors       string   `json:"vectors,omitempty"` // truy hồi lai bật: không gian vector + số vector mới / xoá của lần nạp
	ElapsedMs     int64    `json:"elapsed_ms"`
}

// ingest nạp thư mục dữ liệu <dataRoot>/<tenant> của tenant mà pack này phục vụ: nguồn → quan sát + cách ly; lưu bản ghi cách ly
// (kèm lý do) rồi THAY toàn bộ dữ liệu của tenant trong kho. Lưu cách ly TRƯỚC khi thay dữ liệu: nếu thứ hai hỏng thì không có dữ
// liệu sống nào thiếu bằng chứng cách ly của nó, và chạy lại là idempotent. Dữ liệu đổi trong lúc nạp (băm trước ≠ băm sau) là lỗi —
// phiên bản ghi vào vết phải là của đúng thứ đã nạp, và với kho có sổ nạp nó được ghi cùng giao dịch thay dữ liệu (loadInto).
func (a *app) ingest(ctx context.Context) (ingestReport, error) {
	t0 := time.Now()
	tenantID, dir := a.tenantID(), a.tenantDir()
	before, err := dataVersion(dir)
	if err != nil {
		return ingestReport{}, err
	}
	var res ingestion.Result
	var directory entityresolution.MemoryDirectory
	if !a.docsOnly {
		if res, err = ingestion.Ingest(ctx, dir, a.rt, a.sm, ingestion.PdfToText{}); err != nil {
			return ingestReport{}, err
		}
		if directory, err = ingestion.LoadDirectory(dir, a.sm); err != nil {
			return ingestReport{}, err
		}
	}
	docs, err := rag.LoadMarkdown(filepath.Join(dir, "docs"), tenantID)
	if err != nil {
		return ingestReport{}, err
	}
	if a.docsOnly && len(docs) == 0 { // nạp THAY dữ liệu của tenant: pack chỉ tài liệu mà không có tài liệu nào thì kho thành rỗng
		return ingestReport{}, contracts.Errorf(contracts.FaultData, fmt.Sprintf("pack chỉ tài liệu nhưng %s không có tài liệu .md nào — không nạp, để kho cũ không bị thay bằng rỗng", filepath.Join(dir, "docs")))
	}
	if a.afterRead != nil {
		a.afterRead()
	}
	after, err := dataVersion(dir)
	if err != nil {
		return ingestReport{}, err
	}
	if after != before {
		return ingestReport{}, contracts.Errorf(contracts.FaultData, "dữ liệu nguồn đổi trong lúc nạp; chạy lại")
	}
	rep := ingestReport{LoadID: loadIDOf(before, a.rt.PackVersion, buildRevision()), DataVersion: before, PackVersion: a.rt.PackVersion,
		Observations: len(res.Observations), Documents: len(docs), Quarantined: len(res.Quarantined)}
	recs := make([]pgstore.QuarantineRecord, 0, len(res.Quarantined))
	for _, q := range res.Quarantined {
		recs = append(recs, pgstore.QuarantineRecord{Key: q.Key, Source: q.Source, Reason: q.Reason, Detail: q.Detail})
	}
	tctx := contracts.WithTenant(ctx, contracts.TenantID(tenantID))
	if rep.NewQuarantine, err = a.st.SaveQuarantine(tctx, rep.LoadID, recs); err != nil {
		return rep, err
	}
	gate := make([]string, len(docs)) // lý do giữ của cổng TRƯỚC khi nạp: kho PG trả lại đã duyệt bản đang công bố đúng nội dung đó
	for i, d := range docs {
		gate[i] = d.Hold
	}
	if err := a.loadInto(tctx, pgstore.LoadInfo{LoadID: rep.LoadID, DataVersion: before}, directory, res.Facts(), docs); err != nil {
		return rep, err
	}
	// Bản bị cổng chất lượng giữ lại vẫn được nạp (chờ soát, không phục vụ): lần nạp thành công nhưng phải nói ra, không thì tài liệu
	// biến mất khỏi câu trả lời mà không ai biết (F-018).
	for i, d := range docs {
		switch at := fmt.Sprintf("%s@v%d: ", d.ID, d.Version); {
		case d.Hold != "":
			rep.Holds = append(rep.Holds, at+d.Hold)
		case gate[i] != "":
			rep.KeptPublished = append(rep.KeptPublished, at+gate[i])
		}
	}
	if rep.Held = len(rep.Holds); rep.Held > 0 {
		a.log.Warn("cổng chất lượng giữ lại tài liệu: các bản này KHÔNG được công bố", "tenant", tenantID, "load_id", rep.LoadID,
			"held", rep.Held, "holds", strings.Join(rep.Holds, " | "))
	}
	if len(rep.KeptPublished) > 0 {
		a.log.Warn("cổng chất lượng không đạt nhưng kho đang công bố đúng nội dung này: giữ nguyên công bố", "tenant", tenantID,
			"load_id", rep.LoadID, "kept_published", strings.Join(rep.KeptPublished, " | "))
	}
	if rep.Vectors, err = a.embed(ctx); err != nil { // dữ liệu đã thay: nạp lại cùng mã là an toàn và chỉ nhúng phần còn thiếu
		return rep, err
	}
	a.setAsk(before)
	rep.ElapsedMs = time.Since(t0).Milliseconds()
	return rep, nil
}

// loadInto thay toàn bộ dữ liệu của tenant trong kho. Kho có sổ nạp ghi phiên bản của lần nạp CÙNG giao dịch với dữ liệu (dữ liệu và phiên bản cùng commit hoặc
// cùng huỷ); kho không có sổ chỉ thay dữ liệu.
func (a *app) loadInto(ctx context.Context, info pgstore.LoadInfo, entities []entityresolution.Entity, facts []sourceoftruth.Fact, docs []rag.Document) error {
	if l := ledgerOf(a.st); l != nil {
		return l.LoadWithVersion(ctx, info, entities, facts, docs)
	}
	return a.st.Load(ctx, entities, facts, docs)
}

// meteredModel bọc gateway để đếm lời gọi và token THEO LƯỢT (không theo tiến trình): bộ đếm nằm trong ngữ cảnh của lượt, nên các
// lượt song song không lẫn vào nhau. Usage của lượt ghi vào kho vết sau khi lượt chạy xong.
type meteredModel struct {
	inner models.Gateway
	name  string
}

type usageKey struct{}

// usageAcc cộng dồn lời gọi model của MỘT lượt.
type usageAcc struct {
	mu     sync.Mutex
	calls  int
	tokens contracts.Usage
}

func (m *meteredModel) Generate(ctx context.Context, req models.Request) (contracts.Draft, error) {
	d, err := m.inner.Generate(ctx, req)
	if _, own := m.inner.(answerFallback); !own { // answerFallback tự đếm: chỉ lời gọi thật sự gửi tới model, không đếm câu trích
		countUsage(ctx, d.Usage)
	}
	return d, err
}

// countUsage cộng MỘT lời gọi model và token của nó vào usage của lượt trong ctx.
func countUsage(ctx context.Context, u contracts.Usage) {
	if acc, ok := ctx.Value(usageKey{}).(*usageAcc); ok {
		acc.mu.Lock()
		acc.calls++ // lời gọi lỗi cũng tính: tiền (nếu có) đã tiêu
		acc.tokens.InputTokens += u.InputTokens
		acc.tokens.OutputTokens += u.OutputTokens
		acc.tokens.CacheRead += u.CacheRead
		acc.tokens.CacheWrite += u.CacheWrite
		acc.mu.Unlock()
	}
}

// answerBudget là trần của MỘT lời gọi model sinh câu (kể cả thử lại); answerReserve là phần hạn lượt chừa cho các bước sau S8 (trích dự phòng, S9,
// S10). Lời gọi chỉ được dùng tới hạn của lượt trừ answerReserve: câu nhiều ý gọi S8 một lần mỗi ý, cộng lớp viết lại, tổng vẫn không vượt hạn lượt —
// ý nào tới lượt mà hạn còn lại không đủ thì không gọi model (dự phòng ngay, không tính lời gọi).
const (
	answerBudget  = 600 * time.Second // 02/11 (chủ dự án): chờ cổng LLM tới 10 phút — câu cần suy luận sâu; bên chat chờ callback nên không nghẽn
	answerReserve = 3 * time.Second
)

// answerFallback là S8 bằng model (D-RAG-08), chỉ route RAG thuần (pipeline gọi S8 khi S7 còn đoạn — trừ chế độ kiến thức nghề, xem cuối). Phần tài liệu của
// câu HYBRID không ra model: trích nguyên văn như khi pack không bật. Lượt RAG trích nguyên văn (dự phòng) — lỗi bên thứ ba không làm hỏng lượt — khi
// model lỗi (hết giờ, 4xx / 5xx, phản hồi rỗng / không đọc được), trả bản nháp SAI KHUÔN (văn xuôi, thiếu answer, không gắn được bằng chứng đã đưa:
// validation.Bound), hạn lượt không đủ, hay câu hỏi mang chuỗi giống bí mật (traces.Sanitize — không gửi ra ngoài, như lớp viết lại). Từ chối đúng
// khuôn (Refused) là câu trả lời của model, giữ. Usage của lượt chỉ tính lời gọi thật sự gửi tới model. Đường 2 của D-RAG-08 — không tài liệu nào
// trả lời được thì trả lời chung bằng model — chỉ có khi pack chọn answer_mode bang_chung_va_kien_thuc_nghe: pipeline gọi S8 không kèm bằng chứng (ý
// kiến thức nghề có nhãn); pack không chọn thì câu đó vẫn ra mẫu câu "không có".
type answerFallback struct {
	model  models.Gateway
	budget time.Duration
	log    *slog.Logger
}

func (f answerFallback) Generate(ctx context.Context, req models.Request) (contracts.Draft, error) {
	if req.Hybrid { // câu có vế số liệu nghiệp vụ: không ra model (D-RAG-08) — trích như khi pack không bật, không phải dự phòng
		return (&models.Extractive{}).Generate(ctx, req)
	}
	budget := f.budget
	if dl, ok := ctx.Deadline(); ok {
		budget = min(budget, time.Until(dl)-answerReserve)
	}
	var reason string
	switch {
	case req.Secret || traces.Sanitize(req.Question) != req.Question: // như lớp viết lại (D-RAG-06): cờ của pipeline (câu gốc + câu đã chuẩn hoá); xét lại Question làm lưới thứ hai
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
	// Bản nháp trích mang Verbatim nên câu giao dùng mẫu thường; tên model ghi lý do vào vết S8 ("do model extractive (dự phòng — …) diễn đạt").
	x, err := (&models.Extractive{}).Generate(ctx, req)
	x.Model += " (dự phòng — " + reason + ")"
	return x, err
}

// unusable là lý do không dùng được bản nháp model trả ("" = dùng được), và ghi log lý do đó. Log không chứa chữ model viết.
func (f answerFallback) unusable(d contracts.Draft, err error, ev []contracts.Evidence) string {
	if err != nil {
		fault, msg := traces.SanitizeError(err)
		if fault == contracts.FaultCode { // 4xx khác 429 / 402 / 403 (401 / 404…): khoá, model hay điểm cuối sai — lỗi cấu hình, mọi lượt sẽ như vậy
			f.log.Error("model sinh câu bị từ chối: lỗi CẤU HÌNH — kiểm EAIS_ANSWER_* (khoá / model / điểm cuối); lượt này trích nguyên văn", "fault", fault, "lỗi", msg)
		} else if contracts.IsThirdParty(err) && !contracts.Retryable(err) { // 402 / 403: tài khoản nhà cung cấp bị từ chối — kéo dài, mọi lượt sẽ như vậy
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

// rewriteTurns là số lượt mỗi hội thoại mà lịch sử giữ. shortcut: lịch sử trong bộ nhớ một tiến trình (mất khi khởi động lại, không chia sẻ giữa
// các bản chạy), chuyển sang PG khi chạy nhiều bản.
const rewriteTurns = 3 // = số lượt trước lớp viết lại dùng (pipeline)

// meteredRewriter đếm lời gọi viết lại câu hỏi vào usage của lượt, như meteredModel: lời gọi lỗi cũng tính.
type meteredRewriter struct{ inner pipeline.QueryRewriter }

func (m meteredRewriter) Rewrite(ctx context.Context, req pipeline.RewriteRequest) (pipeline.RewriteResult, error) {
	r, err := m.inner.Rewrite(ctx, req)
	if acc, ok := ctx.Value(usageKey{}).(*usageAcc); ok {
		acc.mu.Lock()
		acc.calls++
		acc.tokens.InputTokens += r.Usage.InputTokens
		acc.tokens.OutputTokens += r.Usage.OutputTokens
		acc.mu.Unlock()
	}
	return r, err
}

// record là bản ghi usage của lượt traceID (calls = 0 khi route không cần model — ghi đúng như vậy).
func (a *usageAcc) record(traceID, model string) pgstore.UsageRecord {
	a.mu.Lock()
	defer a.mu.Unlock()
	return pgstore.UsageRecord{TraceID: traceID, Model: model, Calls: a.calls, Tokens: a.tokens}
}
