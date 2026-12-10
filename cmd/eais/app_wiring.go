package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/execution/commands"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/pgstore"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

func commandStoreOf(st store) commands.Store {
	switch s := any(st).(type) {
	case commands.Store:
		return s
	case commands.TxBeginner:
		return commands.NewPGStore(s)
	}
	return nil
}

func (a *app) tenantID() string { return a.rt.Meta.Tenant }

func (a *app) tenantDir() string { return filepath.Join(a.dataRoot, a.tenantID()) }

func (a *app) setAsk(dv string) {
	d := pipeline.Deps{Directory: a.st, Facts: a.st, Knowledge: a.st, Model: a.model, DataVersion: dv, Now: a.clock,
		Rewriter: a.rewriter, History: a.history}
	if name := a.rt.KnowledgeFallback; name != "" {
		d.IntentFallback = pipeline.KnowledgeProbeFor(a.st, name, a.rt.KnowledgeMinCover)
	}
	a.ask.Store(&pipeline.Ask{RT: a.rt, Deps: d})
}

func (a *app) dataVersionNow() string { return a.ask.Load().Deps.DataVersion }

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

func (a *app) askFor(dv string) *pipeline.Ask {
	k := *a.ask.Load()
	k.Deps.DataVersion = dv
	return &k
}

func (a *app) now() time.Time {
	if a.clock != nil {
		return a.clock().In(a.rt.Location)
	}
	return a.rt.Now()
}

func (a *app) versions(dv string) traces.Versions {
	return traces.Versions{Pack: a.rt.PackVersion, Code: buildRevision(), Data: dv}
}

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

var tenantSlug = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

func validTenantID(id string) bool { return tenantSlug.MatchString(id) }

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

func loadIDOf(dataVersion, packVersion, codeVersion string) string {
	sum := sha256.Sum256([]byte(dataVersion + "\n" + packVersion + "\n" + codeVersion))
	return "load-" + hex.EncodeToString(sum[:8])
}

type ingestReport struct {
	LoadID        string `json:"load_id"`
	DataVersion   string `json:"data_version"`
	PackVersion   string `json:"pack_version"`
	Observations  int    `json:"observations"`
	Documents     int    `json:"documents"`
	Quarantined   int    `json:"quarantined"`
	NewQuarantine int    `json:"quarantine_new"`

	Held  int      `json:"held"`
	Holds []string `json:"holds,omitempty"`

	KeptPublished []string `json:"kept_published,omitempty"`
	Vectors       string   `json:"vectors,omitempty"`
	ElapsedMs     int64    `json:"elapsed_ms"`
}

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
	if a.docsOnly && len(docs) == 0 {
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
	gate := make([]string, len(docs))
	for i, d := range docs {
		gate[i] = d.Hold
	}
	if err := a.loadInto(tctx, pgstore.LoadInfo{LoadID: rep.LoadID, DataVersion: before}, directory, res.Facts(), docs); err != nil {
		return rep, err
	}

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
	if rep.Vectors, err = a.embed(ctx); err != nil {
		return rep, err
	}
	a.setAsk(before)
	rep.ElapsedMs = time.Since(t0).Milliseconds()
	return rep, nil
}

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
	if acc, ok := ctx.Value(usageKey{}).(*usageAcc); ok {
		acc.mu.Lock()
		acc.calls++
		acc.tokens.InputTokens += r.Usage.InputTokens
		acc.tokens.OutputTokens += r.Usage.OutputTokens
		acc.mu.Unlock()
	}
	return r, err
}

func (a *usageAcc) record(traceID, model string) pgstore.UsageRecord {
	a.mu.Lock()
	defer a.mu.Unlock()
	return pgstore.UsageRecord{TraceID: traceID, Model: model, Calls: a.calls, Tokens: a.tokens}
}
