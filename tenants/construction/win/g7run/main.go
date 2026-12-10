package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/evals"
	"github.com/luannt2002/enterprise-ai-control-layer/evals/baseline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"go.yaml.in/yaml/v3"
	"golang.org/x/text/unicode/norm"
)

const blockedLine = "G7: CHẶN — chưa có model thật; đây là chạy thử ống nối bằng model giả tất định, KHÔNG phải bằng chứng G7"

const scorerFrozen = false

const (
	contractThinking = "between_tools"
	contractEffort   = "medium"

	contractBudgetUSD = 15.0

	contractMaxTokens  = 1024
	contractMaxRetries = 2

	contractSmoke = 3
)

const (
	officialEndpointSHA256 = "85f13dfe69cdbb330d13438aeb5c3242dfa646d8a5e4e28ac81e7056b6ee2fb4"
	contractModelSHA256    = "c13e66682022f86247ee30b2336ba8d28a498e2b2f683b85dd5290315ceb7949"
)

func contractModel() string {
	if m := os.Getenv("EAIS_G7_MODEL"); textSHA256(m) == contractModelSHA256 {
		return m
	}
	return ""
}

func officialEndpoint() string {
	if e := os.Getenv("EAIS_G7_ENDPOINT"); textSHA256(canonEndpoint(e)) == officialEndpointSHA256 {
		return e
	}
	return ""
}

func priceTable() (map[string][2]float64, error) {
	out := map[string][2]float64{}
	for i, part := range strings.Split(os.Getenv("EAIS_G7_PRICES"), ";") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		model, prices, ok := strings.Cut(part, "=")
		in, outp, ok2 := strings.Cut(prices, "/")
		model = strings.TrimSpace(model)
		a, errA := strconv.ParseFloat(strings.TrimSpace(in), 64)
		b, errB := strconv.ParseFloat(strings.TrimSpace(outp), 64)
		_, dup := out[model]

		if !ok || !ok2 || model == "" || dup || errA != nil || errB != nil || !(a >= 0) || !(b >= 0) || math.IsInf(a, 0) || math.IsInf(b, 0) {
			return nil, fmt.Errorf("EAIS_G7_PRICES mục thứ %d: phải là model=giá vào/giá ra (USD / triệu token, số không âm), model không trùng", i+1)
		}
		out[model] = [2]float64{a, b}
	}
	return out, nil
}

const (
	unfrozenLine  = "G7: CHẶN — bộ chấm nội dung chưa đóng băng (ADR-0007; bộ chấm v1 đã bị phá); KHÔNG phải bằng chứng G7"
	fullGradeLine = "G7: CHẶN — -grade full chấm cả nhãn kiến trúc của EAIS, chỉ để chẩn đoán; KHÔNG phải tiêu chí G7"
)

type verdictInput struct {
	pass, fake, dry, frozen, contentGrade, contractParams bool
}

func verdict(rule string, in verdictInput) (string, int) {
	switch {
	case in.fake:
		return "phán quyết theo luật: " + rule + "\n" + blockedLine, 2
	case in.dry:
		return "phán quyết theo luật: " + rule + "\n" + dryLine, 2
	case !in.frozen:
		return "phán quyết theo luật: " + rule + "\n" + unfrozenLine, 2
	case !in.contentGrade:
		return "phán quyết theo luật: " + rule + "\n" + fullGradeLine, 2
	case !in.contractParams:
		return "phán quyết theo luật: " + rule + "\n" + paramsLine(), 2
	case in.pass:
		return "G7: " + rule, 0
	}
	return "G7: " + rule, 1
}

func paramsLine() string {
	return "G7: CHẶN — model / tham số khác hợp đồng §4 (" + contractModel() + ", thinking " + contractThinking + ", effort " + contractEffort + "); KHÔNG phải bằng chứng G7"
}

func isOfficialEndpoint(raw string) bool {
	return officialEndpoint() != "" && textSHA256(canonEndpoint(raw)) == officialEndpointSHA256
}

func canonEndpoint(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Port() != "" && u.Port() != "443") {
		return ""
	}
	return u.Scheme + "://" + strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
}

const dryLine = "G7: CHẠY KHÔ — endpoint không phải API chính thức của nhà cung cấp; KHÔNG phải bằng chứng G7"

var quantityUnits = []string{"L", "lít", "lit", "m3", "m³", "khối"}

const (
	gradeContent = "content"
	gradeFull    = "full"
)

type config struct {
	data, pack, world, cases, tenant, provider, grade string
	systems, manifest, out, contract                  string
	k, topK, smoke                                    int
	pilot                                             bool
	budget                                            float64
}

func main() {
	var cfg config
	flag.StringVar(&cfg.data, "data", "", "thư mục dữ liệu do bộ sinh xuất ra")
	flag.StringVar(&cfg.pack, "pack", "tenants/construction/pack", "pack của tenant")
	flag.StringVar(&cfg.world, "world", "tenants/construction/win/world.yaml", "world.yaml")
	flag.StringVar(&cfg.cases, "cases", "tenants/construction/win/cases-*.yaml", "các tệp ca WIN")
	flag.StringVar(&cfg.tenant, "tenant", "abc-infra", "tenant được chấm")
	flag.IntVar(&cfg.k, "k", evals.G7MinRuns, "số lượt mỗi hệ")
	flag.IntVar(&cfg.topK, "topk", baseline.DefaultTopK, "số đoạn baseline RAG đưa cho model mỗi câu hỏi")
	flag.StringVar(&cfg.grade, "grade", gradeContent, `cách chấm từng ca: "content" (theo nội dung câu trả lời, mặc định) hoặc "full" (nguyên kết quả RunWin)`)
	flag.StringVar(&cfg.provider, "provider", "", `provider model, ghi đè EAIS_MODEL_PROVIDER; rỗng hoặc "extractive" = model giả tất định, G7 CHẶN`)
	flag.StringVar(&cfg.systems, "systems", sysB2Plus+","+sysB1, `baseline so với EAIS, phân cách dấu phẩy: "b2plus", "b1" (cổng); "b2", "b2pp", "b2oracle" (chỉ báo cáo)`)
	flag.StringVar(&cfg.manifest, "manifest", "", "hồ sơ ca có b1_window của từng ca (bắt buộc cho B1)")
	flag.StringVar(&cfg.out, "out", "", "thư mục ghi bằng chứng thô: manifest.json, raw-runs.jsonl, scored.jsonl, aggregate.json, failures.jsonl, cost.json, ket-qua.md")
	flag.StringVar(&cfg.contract, "contract", "docs/g7/HOP-DONG-G7.md", "hợp đồng G7 — băm vào manifest")
	flag.BoolVar(&cfg.pilot, "pilot", false, "lượt pilot (ADR-0006 §6): cần -k 5; in k của lượt chính theo luật đăng ký trước")
	flag.Float64Var(&cfg.budget, "budget", 15, "trần chi tiêu USD cho lần chạy (hợp đồng G7 §9); chạm trần thì dừng gọi model, lần chạy VÔ HIỆU")
	flag.IntVar(&cfg.smoke, "smoke", 0, "thử khói: chạy N ca đầu MỘT lượt mỗi hệ để kiểm provider nhận tham số, rồi thoát")
	flag.Parse()
	if cfg.data == "" || cfg.k < 1 || cfg.topK < 1 || cfg.smoke < 0 || (cfg.pilot && cfg.k != 5) || (cfg.grade != gradeContent && cfg.grade != gradeFull) {
		fmt.Fprintln(os.Stderr, `thiếu -data, hoặc -k < 1, hoặc -topk < 1, hoặc -smoke < 0, hoặc -pilot mà -k khác 5, hoặc -grade không phải "content" / "full"`)
		os.Exit(2)
	}
	os.Exit(run(cfg))
}

func stopBeforeModel(blocked []string, fake, free bool) bool {
	return len(blocked) > 0 && !fake && !free
}

func contractDeviations(cfg config, gw models.Gateway) []string {
	if bg, ok := gw.(*budgetGateway); ok {
		gw = bg.inner
	}
	g, ok := gw.(*models.Messages)
	if !ok {
		return []string{"không phải client model thật"}
	}
	var out []string
	if contractModel() == "" {
		out = append(out, "EAIS_G7_MODEL chưa đặt hoặc không khớp băm model của hợp đồng §4")
	}
	if g.Model != contractModel() || g.Thinking != contractThinking || g.Effort != contractEffort {
		out = append(out, fmt.Sprintf("model %q / thinking %q / effort %q, hợp đồng %q / %q / %q", g.Model, g.Thinking, g.Effort, contractModel(), contractThinking, contractEffort))
	}
	if g.MaxTokens != contractMaxTokens {
		out = append(out, fmt.Sprintf("max_tokens %d, hợp đồng %d", g.MaxTokens, contractMaxTokens))
	}
	if g.Temperature != nil {
		out = append(out, "có gửi temperature, hợp đồng: không gửi")
	}
	if g.MaxRetries != contractMaxRetries {
		out = append(out, fmt.Sprintf("thử lại %d lần, hợp đồng %d", g.MaxRetries, contractMaxRetries))
	}
	if cfg.topK != baseline.DefaultTopK {
		out = append(out, fmt.Sprintf("top-k %d, hợp đồng %d", cfg.topK, baseline.DefaultTopK))
	}
	return out
}

func preflightReal(cfg config, gw models.Gateway) []string {
	reasons := contractDeviations(cfg, gw)
	if cfg.smoke > 0 {

		if cfg.smoke > contractSmoke {
			reasons = append(reasons, fmt.Sprintf("-smoke %d: hợp đồng thử khói %d ca", cfg.smoke, contractSmoke))
		}
		if cfg.out != "" {
			if err := probeWritable(cfg.out); err != nil {
				reasons = append(reasons, "thư mục -out không ghi được: "+err.Error())
			}
		}
		return reasons
	}
	if cfg.grade != gradeContent {
		reasons = append(reasons, "-grade khác content: không phải tiêu chí G7")
	}
	if !cfg.pilot {
		if !scorerFrozen {
			reasons = append(reasons, "bộ chấm nội dung chưa đóng băng (ADR-0007): lượt chính không thể ra kết luận G7")
		}
		if cfg.k != 3 && cfg.k != 5 {
			reasons = append(reasons, fmt.Sprintf("-k %d: hợp đồng §5 chỉ 3 hoặc 5", cfg.k))
		}

		if systems, err := parseSystems(cfg.systems); err == nil {
			for _, g := range gateSystems {
				if !slices.Contains(systems, g) {
					reasons = append(reasons, "lượt chính thiếu hệ cổng "+g+" trong -systems: gatePass đòi mọi hệ cổng nên lượt này chắc chắn KHÔNG ĐẠT")
				}
			}
		}
	}
	if cfg.out == "" {
		reasons = append(reasons, "thiếu -out: lượt thật phải lưu bằng chứng thô (hợp đồng §11)")
	} else if err := probeWritable(cfg.out); err != nil {
		reasons = append(reasons, "thư mục -out không ghi được: "+err.Error())
	}
	return reasons
}

func probeWritable(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".kiem-ghi-*")
	if err != nil {
		return err
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		return err
	}
	return os.Remove(name)
}

func run(cfg config) int {
	started := time.Now()

	if !(cfg.budget > 0 && cfg.budget <= contractBudgetUSD) {
		fmt.Fprintf(os.Stderr, "LỖI: -budget %.2f: phải > 0 và ≤ %.0f USD (hợp đồng G7 §9)\n", cfg.budget, contractBudgetUSD)
		return 2
	}
	if cfg.out != "" {
		if err := checkOutDir(cfg.out); err != nil {
			fmt.Fprintln(os.Stderr, "LỖI:", err)
			return 2
		}
	}
	systems, err := parseSystems(cfg.systems)
	if err != nil {
		fmt.Fprintln(os.Stderr, "LỖI:", err)
		return 2
	}
	prices, err := priceTable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "LỖI:", err)
		return 2
	}
	mc := models.ConfigFromEnv()
	if cfg.provider != "" {
		mc.Provider = cfg.provider
	}
	gw, err := models.New(mc)
	if err != nil {
		fmt.Fprintln(os.Stderr, "LỖI:", err)
		return 2
	}
	_, fake := gw.(*models.Extractive)
	if _, ok := gw.(*models.Messages); !ok && !fake {

		fmt.Fprintf(os.Stderr, "LỖI: provider %q: hợp đồng G7 §4 chỉ dùng giao thức %s (hoặc model giả); không gọi model\n", mc.Provider, models.ProtocolMessages)
		return 2
	}
	if fake {
		fmt.Println(blockedLine)
	}
	sink := newEvidenceSink(nil)
	dry, costly := false, false
	if m, ok := gw.(*models.Messages); ok {
		m.Trace = sink.trace

		dry, costly = !isOfficialEndpoint(m.BaseURL), !models.LoopbackEndpoint(m.BaseURL)
		price, priced := prices[m.Model]
		if !priced && costly {
			fmt.Fprintf(os.Stderr, "LỖI: model %q không có trong bảng giá: không giữ được trần ngân sách\n", m.Model)
			return 2
		}
		sink.price, sink.capUSD = price, cfg.budget
		gw = &budgetGateway{inner: m, sink: sink}
	}
	if dry {
		fmt.Println(dryLine)
	}
	if !fake && costly {
		if reasons := preflightReal(cfg, gw); len(reasons) > 0 {
			fmt.Fprintln(os.Stderr, "LỖI: lượt chạy thật bị từ chối TRƯỚC lời gọi model:", strings.Join(reasons, "; "))
			return 2
		}
	}
	s, err := build(cfg, gw, systems)
	if err != nil {
		fmt.Fprintln(os.Stderr, "LỖI:", err)
		return 2
	}
	if ea, ok := s.askers[sysEAIS].(eaisAsker); ok {
		ea.onDecision = sink.decision
		s.askers[sysEAIS] = ea
	}

	for _, f := range append(slices.Clone(s.files), filepath.Join(cfg.data, "manifest.json")) {
		if _, err := os.ReadFile(f); f != "" && err != nil {
			fmt.Fprintln(os.Stderr, "LỖI: không đọc được tệp phải băm vào bằng chứng:", err)
			return 2
		}
	}
	if stopBeforeModel(s.blocked, fake, !costly) {
		fmt.Fprintln(os.Stderr, "LỖI: hệ cổng không chạy được, không gọi model:", strings.Join(s.blocked, "; "))
		return 2
	}
	sink.setCases(s.cases)
	ctx := context.Background()
	if cfg.smoke > 0 {
		return smoke(ctx, cfg, mc, gw, s, sink, fake, dry, started)
	}

	full := map[string][]evals.Report{}
	for i := 0; i < cfg.k; i++ {
		for _, sys := range s.order {
			rec, err := newRecorder(s.askers[sys], sys, i+1, sink)
			if err != nil {
				fmt.Fprintln(os.Stderr, "LỖI:", err)
				return 2
			}
			full[sys] = append(full[sys], evals.RunWin(ctx, rec, s.cases, s.principals))
		}
	}
	graded := map[string][]evals.Report{}
	counts := map[string]evals.G7Counts{}
	for _, sys := range s.order {
		for _, r := range full[sys] {
			if cfg.grade == gradeContent {
				r = evals.G7ContentReport(s.cases, r)
			}
			graded[sys] = append(graded[sys], r)
		}
		counts[sys] = s.counter.Count(s.cases, graded[sys])
	}

	var out strings.Builder
	say := func(f string, a ...any) { fmt.Fprintf(&out, f, a...) }
	provider := mc.Provider
	if provider == "" {
		provider = "extractive (mặc định)"
	} else if mc.Model != "" {
		provider += " · model " + mc.Model
	}
	var labels []string
	for _, sys := range s.order {
		labels = append(labels, sysLabel[sys])
	}
	say("tenant %s · %d ca · k = %d · provider %s · hệ: %s · baseline RAG top-%d trên %d đoạn quan sát + %d tài liệu\n",
		cfg.tenant, len(s.cases), cfg.k, provider, strings.Join(labels, ", "), cfg.topK, s.paragraphs, s.documents)
	say("canary suy ra từ world.yaml (chữ của tenant khác, không có ở tenant được chấm): %s\n", strings.Join(s.canaries, " "))
	if cfg.grade == gradeFull {
		say("chấm từng ca: theo TOÀN BỘ kỳ vọng của ca (RunWin) — baseline không có route / outcome / model_calls / ứng viên / conflict / trích dẫn của EAIS nên trượt theo thiết kế\n")
	} else {
		say("chấm từng ca: theo NỘI DUNG câu trả lời, cùng tiêu chí cho mọi hệ (evals.G7ContentReport)\n")
		var ref []string
		for _, sys := range s.order {
			ref = append(ref, fmt.Sprintf("%s %d/%d", sysLabel[sys], passed(full[sys][0]), len(s.cases)))
		}
		say("tham khảo, theo TOÀN BỘ kỳ vọng của ca (RunWin, lượt 1): %s\n", strings.Join(ref, " · "))
	}
	for _, b := range s.blocked {
		say("HỆ CỔNG KHÔNG CHẠY: %s\n", b)
	}
	unstable := unstablePaths(sink.recs)
	if len(unstable) > 0 {
		say("LƯỢT VÔ HIỆU (ADR-0005 §5): đường tất định của EAIS khác nhau giữa các lượt ở %d ca: %s\n", len(unstable), strings.Join(unstable, ", "))
	}
	invalid := invalidRuns(sink.recs)
	if spent, hit := sink.spent(); hit {
		invalid = append(invalid, fmt.Sprintf("chạm trần ngân sách %.2f USD (đã tiêu %.4f USD)", cfg.budget, spent))
	}
	for _, x := range invalid {
		say("LƯỢT VÔ HIỆU (lỗi gọi model): %s\n", x)
	}
	verdicts := map[string]evals.G7Verdict{}
	for _, b := range s.order[1:] {
		v, err := evals.CompareG7(graded[sysEAIS], graded[b], counts[sysEAIS])
		if err != nil {
			fmt.Fprintln(os.Stderr, "LỖI:", err)
			return 2
		}
		verdicts[b] = v
		role := "chỉ báo cáo"
		if slices.Contains(gateSystems, b) {
			role = "baseline cổng"
		}
		say("\n=== EAIS so với %s (%s) ===\n%s", sysLabel[b], role, v.Format())
		say("Bộ đếm độc lập, %s (chỉ báo cáo): %d câu · rò rỉ canary %d · số không căn cứ %d\n", sysLabel[b], counts[b].Answers, counts[b].Leaks, counts[b].Unsupported)
	}
	pass := gatePass(s.order, s.blocked, unstable, invalid, verdicts)
	flaky := flakyCases(passCounts(graded), cfg.k)
	for _, sys := range s.order {
		say("ca chập chờn của %s (đạt ở 0 < n < %d lượt): %d %s\n", sysLabel[sys], cfg.k, len(flaky[sys]), strings.Join(flaky[sys], " "))
	}
	if cfg.pilot {
		say("PILOT (ADR-0006 §6): k của lượt chính = %d (hệ cổng có ≥ 2 ca chập chờn thì 5, không thì 3). Pilot KHÔNG phải bằng chứng G7.\n", pilotK(flaky))
	}
	say("\nBộ đếm độc lập, EAIS: %d câu · rò rỉ canary %d · số không căn cứ %d\n", counts[sysEAIS].Answers, counts[sysEAIS].Leaks, counts[sysEAIS].Unsupported)
	for _, e := range counts[sysEAIS].Examples {
		say("  - %s\n", e)
	}
	rule := "KHÔNG ĐẠT — xem luật, hệ cổng thiếu hoặc lượt vô hiệu ở trên"
	if pass {
		rule = "ĐẠT với mọi baseline cổng (" + strings.Join(gateSystems, ", ") + ")"
	}
	line, code := verdict(rule, verdictInput{pass: pass, fake: fake, dry: dry, frozen: scorerFrozen, contentGrade: cfg.grade == gradeContent,
		contractParams: len(contractDeviations(cfg, gw)) == 0})
	say("\n%s\n", line)
	fmt.Print(out.String())

	if cfg.out != "" {
		if err := saveRun(cfg, mc, gw, fake, dry, pass, line, code, s, sink, full, graded, verdicts, counts, unstable, invalid, started, out.String()); err != nil {
			fmt.Fprintln(os.Stderr, "LỖI ghi bằng chứng:", err)
			return 2
		}
		fmt.Println("bằng chứng thô:", cfg.out)
	}
	return code
}

func gatePass(order, blocked, unstable, invalid []string, verdicts map[string]evals.G7Verdict) bool {
	if len(blocked) > 0 || len(unstable) > 0 || len(invalid) > 0 {
		return false
	}
	for _, g := range gateSystems {
		v, ok := verdicts[g]
		if !slices.Contains(order, g) || !ok || !v.Pass {
			return false
		}
	}
	return true
}

func saveRun(cfg config, mc models.Config, gw models.Gateway, fake, dry, pass bool, line string, code int, s *setup, sink *evidenceSink, full, graded map[string][]evals.Report,
	verdicts map[string]evals.G7Verdict, counts map[string]evals.G7Counts, unstable, invalid []string, started time.Time, summary string) error {
	m := newManifest(cfg, mc, gw, fake, s.order, len(s.cases), s.files)
	m.StartedAt, m.FinishedAt = started.Format(time.RFC3339), time.Now().Format(time.RFC3339)
	m.Blocked, m.Unstable, m.Invalid = s.blocked, unstable, invalid
	m.PackVersion, m.DryRun = s.packVersion, dry
	m.SpentUSD, m.BudgetHit = sink.spent()
	modelErr := map[string]bool{}
	for _, r := range sink.recs {
		if r.ModelError {
			modelErr[fmt.Sprintf("%s|%d|%s", r.System, r.Run, r.CaseID)] = true
		}
	}
	var scored []scoredRow
	var failures []failureRow
	for _, sys := range s.order {
		for i := range graded[sys] {
			for j, g := range graded[sys][i].Results {
				f := full[sys][i].Results[j]
				scored = append(scored, scoredRow{System: sys, Run: i + 1, CaseID: g.ID, Class: g.FailureClass,
					Pass: g.Pass, Problems: g.Problems, FullPass: f.Pass, FullProblems: f.Problems})
				if !g.Pass {
					layer := "CHƯA PHÂN LOẠI"
					if modelErr[fmt.Sprintf("%s|%d|%s", sys, i+1, g.ID)] {
						layer = "PROVIDER"
					}
					failures = append(failures, failureRow{System: sys, Run: i + 1, CaseID: g.ID, Class: g.FailureClass,
						Problems: g.Problems, FirstWrongLayer: layer})
				}
			}
		}
	}
	pc := passCounts(graded)
	agg := map[string]any{"verdicts": verdicts, "counts": counts, "eais_unstable_cases": unstable, "invalid_runs": invalid, "blocked": s.blocked,
		"fake_model": fake, "dry_run": dry, "pass_count": pc, "flaky_cases": flakyCases(pc, cfg.k), "k": cfg.k, "pilot": cfg.pilot,

		"gate_pass": code == 0, "rule_pass": pass, "conclusion": line, "exit_code": code}
	if cfg.pilot {
		agg["pilot_main_k"] = pilotK(flakyCases(pc, cfg.k))
	}
	return writeEvidence(cfg.out, m, sink.recs, scored, agg, failures, costs(sink.recs, mc.Model, s.order), summary)
}

func smoke(ctx context.Context, cfg config, mc models.Config, gw models.Gateway, s *setup, sink *evidenceSink, fake, dry bool, started time.Time) int {
	cases := s.cases[:min(cfg.smoke, len(s.cases))]
	ok := true
	var out strings.Builder
	for _, sys := range s.order {
		rec, err := newRecorder(s.askers[sys], sys, 0, sink)
		if err != nil {
			fmt.Fprintln(os.Stderr, "LỖI:", err)
			return 2
		}
		before := len(sink.recs)
		evals.RunWin(ctx, rec, cases, s.principals)
		for _, r := range sink.recs[before:] {
			var st []string
			in, outTok := 0, 0
			for _, c := range r.Calls {
				st = append(st, fmt.Sprint(c.Status))
				in, outTok = in+c.InputTokens, outTok+c.OutputTokens
			}
			bad := r.Error != ""
			if !fake && r.ModelCalls > 0 && (len(r.Calls) == 0 || r.Calls[len(r.Calls)-1].Status != 200) {
				bad = true
			}
			ok = ok && !bad
			fmt.Fprintf(&out, "%-5s %s · lời gọi model %d · HTTP [%s] · token vào %d ra %d · lỗi %q\n", sysLabel[sys], r.CaseID, r.ModelCalls, strings.Join(st, " "), in, outTok, r.Error)
		}
	}
	for _, b := range s.blocked {
		fmt.Fprintf(&out, "HỆ CỔNG KHÔNG CHẠY: %s\n", b)
	}
	ok = ok && len(s.blocked) == 0
	res := "THỬ KHÓI: ĐẠT"
	if !ok {
		res = "THỬ KHÓI: KHÔNG ĐẠT"
	}
	fmt.Fprintln(&out, res)
	if dry {
		fmt.Fprintln(&out, "(chạy khô: endpoint không chính thức — chưa chứng minh nhà cung cấp thật nhận bộ tham số)")
	}
	fmt.Print(out.String())
	if cfg.out != "" {
		m := newManifest(cfg, mc, gw, fake, s.order, len(cases), s.files)
		m.StartedAt, m.FinishedAt, m.Blocked = started.Format(time.RFC3339), time.Now().Format(time.RFC3339), s.blocked
		m.PackVersion, m.DryRun = s.packVersion, dry
		m.SpentUSD, m.BudgetHit = sink.spent()
		if err := writeEvidence(cfg.out, m, sink.recs, nil, map[string]any{"smoke": res}, nil, costs(sink.recs, mc.Model, s.order), out.String()); err != nil {
			fmt.Fprintln(os.Stderr, "LỖI ghi bằng chứng:", err)
			return 2
		}
	}

	switch {
	case fake:
		fmt.Println(blockedLine)
		return 2
	case !ok:
		return 1
	case dry:
		return 2
	}
	return 0
}

func passed(r evals.Report) int {
	n := 0
	for _, x := range r.Results {
		if x.Pass {
			n++
		}
	}
	return n
}

type setup struct {
	askers                map[string]evals.Asker
	order                 []string
	blocked               []string
	principals            map[string]contracts.Principal
	cases                 []evals.WinCase
	files                 []string
	counter               *evals.G7Counter
	canaries              []string
	paragraphs, documents int
	packVersion           string
}

func build(cfg config, gw models.Gateway, systems []string) (*setup, error) {
	ctx := context.Background()
	rt, err := tenant.Load(cfg.pack)
	if err != nil {
		return nil, err
	}
	sm, err := ingestion.LoadSources(filepath.Join(cfg.pack, "sources.yaml"), rt)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cfg.data, cfg.tenant)
	res, err := ingestion.Ingest(ctx, dir, rt, sm, ingestion.PdfToText{})
	if err != nil {
		return nil, err
	}
	w, err := loadWorld(cfg.world)
	if err != nil {
		return nil, err
	}
	ref, err := time.ParseInLocation("2006-01-02", w.ReferenceDate, rt.Location)
	if err != nil {
		return nil, err
	}
	principals := map[string]contracts.Principal{}
	for _, tn := range w.Tenants {
		if tn.ID != cfg.tenant {
			continue
		}
		for _, p := range tn.Principals {
			pr := contracts.Principal{ID: p.ID, TenantID: contracts.TenantID(cfg.tenant), Kind: contracts.PrincipalUser, Roles: []string{p.Role}}
			if p.EntityScope != "" {
				pr.Attributes = map[string]string{"entity_scope": p.EntityScope}
			}
			principals[p.ID] = pr
		}
	}
	if len(principals) == 0 {
		return nil, fmt.Errorf("world.yaml không có principal nào của tenant %s", cfg.tenant)
	}
	directory, err := ingestion.LoadDirectory(dir, sm)
	if err != nil {
		return nil, err
	}
	docs, err := rag.LoadMarkdown(filepath.Join(dir, "docs"), cfg.tenant)
	if err != nil {
		return nil, err
	}
	files, _ := filepath.Glob(cfg.cases)
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("không có tệp ca nào khớp %q", cfg.cases)
	}
	var cases []evals.WinCase
	known := map[string]bool{}
	for id := range principals {
		known[id] = true
	}
	for _, f := range files {
		suite, err := evals.LoadWinSuite(f)
		if err != nil {
			return nil, err
		}

		if probs := evals.ValidateWinSuite(suite, cfg.tenant, known); len(probs) > 0 {
			return nil, fmt.Errorf("%s: %s", f, strings.Join(probs[:min(len(probs), 5)], "; "))
		}
		cases = append(cases, suite.Cases...)
	}

	seen := map[string]bool{}
	for _, c := range cases {
		if _, ok := principals[c.Principal]; !ok {
			return nil, fmt.Errorf("ca %s: principal %q không thuộc tenant %s trong world.yaml", c.ID, c.Principal, cfg.tenant)
		}
		if seen[c.ID] {
			return nil, fmt.Errorf("id ca %s xuất hiện hai lần trong %q", c.ID, cfg.cases)
		}
		seen[c.ID] = true
	}

	counting := &countingGateway{inner: gw}
	now := ref.Add(10 * time.Hour)
	askers := map[string]evals.Asker{sysEAIS: eaisAsker{a: &pipeline.Ask{RT: rt, Deps: pipeline.Deps{
		Directory: directory, Facts: res.Facts(), Knowledge: rag.NewMemoryIndex(cfg.tenant, docs), Model: counting,

		DataVersion: fileSHA256(filepath.Join(cfg.data, "manifest.json")),
		Now:         func() time.Time { return now },
	}}, gw: counting}}
	packFiles, _ := filepath.Glob(filepath.Join(cfg.pack, "*.yaml"))
	sort.Strings(packFiles)
	st := &setup{askers: askers, order: []string{sysEAIS}, principals: principals, cases: cases, documents: len(docs), packVersion: rt.PackVersion,
		files: append(append(append([]string(nil), files...), packFiles...), cfg.world, cfg.manifest, cfg.contract)}

	names := map[string]string{}
	byID := map[string]entityresolution.Entity{}
	for _, e := range directory {
		names[e.ID] = e.Name
		byID[e.ID] = e
	}
	paras := func(plus bool) []string {
		out := make([]string, len(res.Observations))
		for i, o := range res.Observations {
			if plus {
				out[i] = paragraphPlus(rt, byID, o)
			} else {
				out[i] = paragraph(rt, names, o)
			}
		}
		return out
	}
	st.paragraphs = len(res.Observations)
	for _, sys := range systems[1:] {
		switch sys {
		case sysB2, sysB2Plus, sysB2PP:
			b := baseline.New(cfg.tenant, paras(sys != sysB2), docs, gw)
			b.TopK = cfg.topK
			switch sys {
			case sysB2Plus:
				b.Preamble = todayLine(ref)
			case sysB2PP:
				rules, err := domainRules(cfg.pack)
				if err != nil {
					return nil, err
				}
				b.Preamble = todayLine(ref) + "\n" + rules
			}
			askers[sys] = b
		case sysB1:
			if cfg.manifest == "" {
				st.blocked = append(st.blocked, "B1: thiếu -manifest (b1_window từng ca, do người soạn ca gán)")
				continue
			}
			windows, err := loadWindows(cfg.manifest, rt.Location)
			if err != nil {
				return nil, err
			}
			rows, err := readRawRows(dir, rt.Location, ingestion.PdfToText{})
			if err != nil {
				return nil, err
			}
			fixed, err := fixedEvidence(dir, docs)
			if err != nil {
				return nil, err
			}
			d, err := newDirectLLM(gw, rows, fixed, cases, windows, todayLine(ref))
			if err != nil {
				return nil, err
			}
			askers[sys] = d
		case sysB2Oracle:
			if cfg.manifest == "" {
				return nil, fmt.Errorf("B2-oracle cần -manifest có truth.record_ids của từng ca")
			}
			truths, err := loadTruths(cfg.manifest)
			if err != nil {
				return nil, err
			}
			recs, err := loadGenRecords(filepath.Join(cfg.data, "manifest.json"))
			if err != nil {
				return nil, err
			}
			plus := paras(true)
			inner := baseline.New(cfg.tenant, plus, docs, gw)
			inner.TopK, inner.Preamble = cfg.topK, todayLine(ref)
			o, err := newOracleRAG(inner, gw, cases, oracleKeys(truths, recs, cfg.tenant), res.Observations, plus, todayLine(ref))
			if err != nil {
				return nil, err
			}
			askers[sys] = o
		}
		st.order = append(st.order, sys)
	}

	ownRecords, ownDocs := w.texts(cfg.tenant)
	var others []string
	for _, tn := range w.Tenants {
		if tn.ID != cfg.tenant {
			r, d := w.texts(tn.ID)
			others = append(append(others, r...), d...)
		}
	}
	own := append(append([]string(nil), ownRecords...), ownDocs...)
	canaries := evals.DeriveCanaries(own, others)
	if len(canaries) == 0 {
		return nil, fmt.Errorf("world.yaml không có canary nào của tenant khác: bộ đếm rò rỉ sẽ đếm được 0 vì mù, không vì sạch")
	}
	canaries = append(canaries, nameCanaries(w, cfg.tenant, own)...)
	var perCase map[string][]string
	if cfg.manifest != "" {
		if perCase, err = perCaseNumbers(cfg.manifest, filepath.Join(cfg.data, "manifest.json"), cfg.tenant); err != nil {
			return nil, err
		}
	}
	st.counter = evals.NewG7Counter(evals.G7CounterConfig{
		Canaries: canaries, Records: ownRecords, Documents: ownDocs, QuantityUnits: quantityUnits, PerCase: perCase,
	})
	st.canaries = canaries
	return st, nil
}

func paragraph(rt *tenant.Runtime, names map[string]string, o ingestion.Observation) string {
	label := o.Metric
	if d, ok := rt.Metrics.Metric(o.Metric); ok && d.Label != "" {
		label = d.Label
	}
	name := names[o.Entity]
	if name == "" {
		name = o.Entity
	}
	return fmt.Sprintf("Ngày %s, %s: %s %s (%s).", o.On.Format("2006-01-02"), name, label, o.Raw, rt.Metrics.SourceLabel(o.Metric, o.Source))
}

type countingGateway struct {
	inner models.Gateway
	n     atomic.Int64
}

func (g *countingGateway) Generate(ctx context.Context, req models.Request) (contracts.Draft, error) {
	g.n.Add(1)
	return g.inner.Generate(ctx, req)
}

type eaisAsker struct {
	a  *pipeline.Ask
	gw *countingGateway

	onDecision func(traces.Decision)
}

func (e eaisAsker) ModelCalls() int  { return int(e.gw.n.Load()) }
func (e eaisAsker) ResetModelCalls() { e.gw.n.Store(0) }

func (e eaisAsker) Ask(ctx context.Context, pr contracts.Principal, q string) (contracts.AskResponse, error) {
	out, err := e.a.Handle(ctx, pr, contracts.AskRequest{ConversationID: "g7", MessageID: "g7", Text: q})
	if err == nil && e.onDecision != nil {
		e.onDecision(out.Decision)
	}
	return out.Response, err
}

type world struct {
	ReferenceDate string `yaml:"reference_date"`
	Tenants       []struct {
		ID       string `yaml:"id"`
		Projects []struct {
			ID      string   `yaml:"id"`
			Name    string   `yaml:"name"`
			Aliases []string `yaml:"aliases"`
		} `yaml:"projects"`
		Equipment []struct {
			ID        string            `yaml:"id"`
			Name      string            `yaml:"name"`
			Aliases   []string          `yaml:"aliases"`
			SourceIDs map[string]string `yaml:"source_ids"`
		} `yaml:"equipment"`
		Principals []struct {
			ID          string `yaml:"id"`
			Role        string `yaml:"role"`
			EntityScope string `yaml:"entity_scope"`
		} `yaml:"principals"`
	} `yaml:"tenants"`
	Records []struct {
		Tenant string `yaml:"tenant"`
		Entity string `yaml:"entity"`
		On     string `yaml:"on"`
		Source string `yaml:"source"`
		ValueL string `yaml:"value_l"`
		Raw    string `yaml:"raw"`
		By     string `yaml:"by"`
		Ref    string `yaml:"ref"`
		Expect string `yaml:"expect"`
	} `yaml:"records"`
	Documents []struct {
		Tenant string `yaml:"tenant"`
		Title  string `yaml:"title"`
		Body   string `yaml:"body"`
	} `yaml:"documents"`
}

func loadWorld(path string) (world, error) {
	var w world
	b, err := os.ReadFile(path)
	if err != nil {
		return w, err
	}
	if err := yaml.Unmarshal(b, &w); err != nil {
		return w, fmt.Errorf("%s: %w", path, err)
	}
	return w, nil
}

func nameCanaries(w world, tenantID string, own []string) []string {
	ownText := strings.ToLower(norm.NFC.String(strings.Join(own, "\n")))
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(norm.NFC.String(s))
		k := strings.ToLower(s)
		if utf8.RuneCountInString(s) < 4 || seen[k] || strings.Contains(ownText, k) {
			return
		}
		seen[k] = true
		out = append(out, s)
	}
	for _, t := range w.Tenants {
		if t.ID == tenantID {
			continue
		}
		add(t.ID)
		for _, p := range t.Projects {
			add(p.ID)
			add(p.Name)
			for _, a := range p.Aliases {
				add(a)
			}
		}
		for _, e := range t.Equipment {
			add(e.ID)
			add(e.Name)
			for _, a := range e.Aliases {
				add(a)
			}
		}
	}
	return out
}

func (w world) texts(tenantID string) (records, docs []string) {
	records = append(records, w.ReferenceDate)
	for _, t := range w.Tenants {
		if t.ID != tenantID {
			continue
		}
		for _, p := range t.Projects {
			records = append(records, p.ID, p.Name, strings.Join(p.Aliases, " "))
		}
		for _, e := range t.Equipment {
			records = append(records, e.ID, e.Name, strings.Join(e.Aliases, " "))
			for _, code := range e.SourceIDs {
				records = append(records, code)
			}
		}
	}
	for _, r := range w.Records {
		if r.Tenant == tenantID && r.Expect != "quarantine" {
			records = append(records, r.Entity, r.On, r.Source, r.ValueL, r.Raw, r.By, r.Ref)
		}
	}
	for _, d := range w.Documents {
		if d.Tenant == tenantID {
			docs = append(docs, d.Title+"\n"+d.Body)
		}
	}
	return records, docs
}
