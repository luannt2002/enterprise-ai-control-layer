package main

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/evals"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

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
