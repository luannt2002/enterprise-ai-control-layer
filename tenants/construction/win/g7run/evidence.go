package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/evals"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

type modelCall struct {
	Attempt      int             `json:"attempt"`
	Status       int             `json:"status"`
	LatencyMS    float64         `json:"latency_ms"`
	Request      json.RawMessage `json:"request,omitempty"`
	Response     json.RawMessage `json:"response,omitempty"`
	RawResponse  string          `json:"raw_response,omitempty"`
	Error        string          `json:"error,omitempty"`
	InputTokens  int             `json:"input_tokens"`
	OutputTokens int             `json:"output_tokens"`
	CacheRead    int             `json:"cache_read_input_tokens"`
	CacheWrite   int             `json:"cache_creation_input_tokens"`
}

type askRecord struct {
	System     string   `json:"system"`
	Run        int      `json:"run"`
	CaseID     string   `json:"case_id"`
	Principal  string   `json:"principal"`
	Question   string   `json:"question"`
	Route      string   `json:"route"`
	Outcome    string   `json:"outcome"`
	Answer     string   `json:"answer"`
	Candidates []string `json:"candidates,omitempty"`
	Conflicts  []string `json:"conflicts,omitempty"`
	Citations  []string `json:"citations,omitempty"`
	ModelCalls int      `json:"model_calls"`
	LatencyMS  float64  `json:"latency_ms"`
	Error      string   `json:"error,omitempty"`

	ModelError bool        `json:"model_error,omitempty"`
	Calls      []modelCall `json:"calls,omitempty"`

	Decision *traces.Decision `json:"decision,omitempty"`
}

func (r askRecord) path() string {
	if r.ModelCalls > 0 {
		return r.Route
	}
	return strings.Join([]string{r.Route, r.Outcome, strings.Join(r.Candidates, ","), strings.Join(r.Conflicts, ","), strings.Join(r.Citations, ",")}, " | ")
}

type evidenceSink struct {
	mu     sync.Mutex
	cur    *askRecord
	recs   []askRecord
	caseOf map[string]string

	price     [2]float64
	capUSD    float64
	spentUSD  float64
	budgetHit bool
}

func newEvidenceSink(cases []evals.WinCase) *evidenceSink {
	s := &evidenceSink{}
	s.setCases(cases)
	return s
}

func (s *evidenceSink) setCases(cases []evals.WinCase) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.caseOf = map[string]string{}
	for _, c := range cases {
		k := askKey(c.Principal, c.Question)
		if _, dup := s.caseOf[k]; dup {
			s.caseOf[k] = "?"
			continue
		}
		s.caseOf[k] = c.ID
	}
}

func (s *evidenceSink) spent() (float64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.spentUSD, s.budgetHit
}

func (s *evidenceSink) trace(tr models.MessagesTrace) {
	c := modelCall{Attempt: tr.Attempt, Status: tr.Status, LatencyMS: ms(tr.Latency), Error: tr.Err}
	if json.Valid(tr.Request) {
		c.Request = append(json.RawMessage(nil), tr.Request...)
	}
	if json.Valid(tr.Response) {
		c.Response = append(json.RawMessage(nil), tr.Response...)
		var u struct {
			Usage struct {
				In  int `json:"input_tokens"`
				Out int `json:"output_tokens"`
				CR  int `json:"cache_read_input_tokens"`
				CW  int `json:"cache_creation_input_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(tr.Response, &u) == nil {
			c.InputTokens, c.OutputTokens, c.CacheRead, c.CacheWrite = u.Usage.In, u.Usage.Out, u.Usage.CR, u.Usage.CW
		}
	} else if len(tr.Response) > 0 {
		c.RawResponse = string(tr.Response)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.spentUSD += (float64(c.InputTokens)*s.price[0] + float64(c.OutputTokens)*s.price[1]) / 1e6
	if s.capUSD > 0 && s.spentUSD >= s.capUSD {
		s.budgetHit = true
	}
	if s.cur != nil {
		s.cur.Calls = append(s.cur.Calls, c)
	}
}

type budgetGateway struct {
	inner models.Gateway
	sink  *evidenceSink
}

func (g *budgetGateway) Generate(ctx context.Context, req models.Request) (contracts.Draft, error) {
	if spent, hit := g.sink.spent(); hit {
		return contracts.Draft{}, contracts.Errorf(contracts.FaultPolicy, fmt.Sprintf("g7run: đã chạm trần ngân sách (%.4f USD), không gọi model nữa", spent))
	}
	return g.inner.Generate(ctx, req)
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

type recorder struct {
	inner evals.Asker
	mc    evals.ModelCounter
	sys   string
	run   int
	sink  *evidenceSink
}

func (s *evidenceSink) decision(d traces.Decision) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cur != nil {
		s.cur.Decision = &d
	}
}

func newRecorder(a evals.Asker, sys string, run int, sink *evidenceSink) (*recorder, error) {
	mc, ok := a.(evals.ModelCounter)
	if !ok {
		return nil, fmt.Errorf("hệ %s không đếm được lời gọi model", sys)
	}
	return &recorder{inner: a, mc: mc, sys: sys, run: run, sink: sink}, nil
}

func (r *recorder) Ask(ctx context.Context, pr contracts.Principal, q string) (contracts.AskResponse, error) {
	rec := &askRecord{System: r.sys, Run: r.run, CaseID: r.sink.caseOf[askKey(pr.ID, q)], Principal: pr.ID, Question: q}
	r.sink.mu.Lock()
	r.sink.cur = rec
	r.sink.mu.Unlock()
	start := time.Now()
	resp, err := r.inner.Ask(ctx, pr, q)
	rec.LatencyMS = ms(time.Since(start))
	rec.Route, rec.Outcome, rec.Answer = string(resp.Route), string(resp.Outcome), resp.Answer
	if resp.Clarification != nil {
		for _, c := range resp.Clarification.Candidates {
			rec.Candidates = append(rec.Candidates, c.ID)
		}
		sort.Strings(rec.Candidates)
	}
	for _, c := range resp.Conflicts {
		k := c.Key
		if c.NeedsReview {
			k += "*"
		}
		rec.Conflicts = append(rec.Conflicts, k)
	}
	sort.Strings(rec.Conflicts)
	for _, c := range resp.Citations {
		rec.Citations = append(rec.Citations, c.EvidenceID)
	}
	sort.Strings(rec.Citations)
	rec.ModelCalls = r.mc.ModelCalls()
	if err != nil {
		rec.Error = err.Error()
	}
	r.sink.mu.Lock()
	lastFailed := len(rec.Calls) > 0 && rec.Calls[len(rec.Calls)-1].Error != ""
	r.sink.mu.Unlock()

	rec.ModelError = lastFailed || (err != nil && (r.sys != sysEAIS || strings.HasPrefix(contracts.FaultOf(err), "third_party:")))
	r.sink.mu.Lock()
	r.sink.cur = nil
	r.sink.recs = append(r.sink.recs, *rec)
	r.sink.mu.Unlock()
	return resp, err
}

func (r *recorder) ModelCalls() int  { return r.mc.ModelCalls() }
func (r *recorder) ResetModelCalls() { r.mc.ResetModelCalls() }

func unstablePaths(recs []askRecord) []string {
	first := map[string]string{}
	bad := map[string]bool{}
	for _, r := range recs {
		if r.System != sysEAIS || r.ModelError {
			continue
		}
		if p, ok := first[r.CaseID]; !ok {
			first[r.CaseID] = r.path()
		} else if p != r.path() {
			bad[r.CaseID] = true
		}
	}
	var out []string
	for id := range bad {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func passCounts(graded map[string][]evals.Report) map[string]map[string]int {
	out := map[string]map[string]int{}
	for sys, runs := range graded {
		out[sys] = map[string]int{}
		for _, r := range runs {
			for _, x := range r.Results {
				if _, ok := out[sys][x.ID]; !ok {
					out[sys][x.ID] = 0
				}
				if x.Pass {
					out[sys][x.ID]++
				}
			}
		}
	}
	return out
}

func flakyCases(counts map[string]map[string]int, k int) map[string][]string {
	out := map[string][]string{}
	for sys, byCase := range counts {
		for id, n := range byCase {
			if n > 0 && n < k {
				out[sys] = append(out[sys], id)
			}
		}
		sort.Strings(out[sys])
	}
	return out
}

func pilotK(flaky map[string][]string) int {
	for _, g := range append([]string{sysEAIS}, gateSystems...) {
		if len(flaky[g]) >= 2 {
			return 5
		}
	}
	return 3
}

func invalidRuns(recs []askRecord) []string {
	type key struct {
		sys string
		run int
	}
	need, failed := map[key]int{}, map[key]int{}
	var keys []key
	for _, r := range recs {
		if r.ModelCalls == 0 && len(r.Calls) == 0 && !r.ModelError {
			continue
		}
		k := key{r.System, r.Run}
		if _, ok := need[k]; !ok {
			keys = append(keys, k)
		}
		need[k]++
		if r.ModelError {
			failed[k]++
		}
	}
	var out []string
	for _, k := range keys {
		if failed[k]*100 > 2*need[k] {
			out = append(out, fmt.Sprintf("%s lượt %d: %d/%d câu lỗi gọi model", sysLabel[k.sys], k.run, failed[k], need[k]))
		}
	}
	return out
}

type costRow struct {
	System       string  `json:"system"`
	HTTPCalls    int     `json:"http_calls"`
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	CacheRead    int     `json:"cache_read_input_tokens"`
	CacheWrite   int     `json:"cache_creation_input_tokens"`
	USD          float64 `json:"usd"`
	Priced       bool    `json:"priced"`
}

func costs(recs []askRecord, model string, systems []string) []costRow {
	table, _ := priceTable()
	price, priced := table[model]
	rows := map[string]*costRow{}
	for _, s := range systems {
		rows[s] = &costRow{System: s, Priced: priced}
	}
	for _, r := range recs {
		c := rows[r.System]
		if c == nil {
			continue
		}
		for _, m := range r.Calls {
			c.HTTPCalls++
			c.InputTokens += m.InputTokens
			c.OutputTokens += m.OutputTokens
			c.CacheRead += m.CacheRead
			c.CacheWrite += m.CacheWrite
		}
	}
	var out []costRow
	for _, s := range systems {
		c := rows[s]
		if priced {
			c.USD = (float64(c.InputTokens)*price[0] + float64(c.OutputTokens)*price[1]) / 1e6
		}
		out = append(out, *c)
	}
	return out
}

func gitState() (rev string, dirty bool) {
	out, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "unknown", false
	}
	st, _ := exec.Command("git", "status", "--porcelain").Output()
	return strings.TrimSpace(string(out)), len(strings.TrimSpace(string(st))) > 0
}

func fileSHA256(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func textSHA256(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

type manifestInfo struct {
	Schema         int               `json:"schema"`
	Tool           string            `json:"tool"`
	StartedAt      string            `json:"started_at"`
	FinishedAt     string            `json:"finished_at"`
	GitRevision    string            `json:"git_revision"`
	GitDirty       bool              `json:"git_dirty"`
	GoVersion      string            `json:"go_version"`
	OS             string            `json:"os"`
	NumCPU         int               `json:"num_cpu"`
	FakeModel      bool              `json:"fake_model"`
	Provider       string            `json:"provider"`
	Model          string            `json:"model"`
	ModelParams    map[string]any    `json:"model_params"`
	SystemPromptSH string            `json:"system_prompt_sha256"`
	K              int               `json:"k"`
	TopK           int               `json:"topk"`
	Systems        []string          `json:"systems"`
	GateSystems    []string          `json:"gate_systems"`
	Blocked        []string          `json:"blocked,omitempty"`
	Cases          int               `json:"cases"`
	Files          map[string]string `json:"files_sha256"`
	DataManifest   string            `json:"data_manifest_sha256"`

	Grade        string                `json:"grade"`
	ScorerFrozen bool                  `json:"scorer_frozen"`
	Pilot        bool                  `json:"pilot"`
	PriceTable   map[string][2]float64 `json:"price_usd_per_mtok"`
	BudgetUSD    float64               `json:"budget_usd"`
	Unstable     []string              `json:"eais_unstable_cases,omitempty"`
	Invalid      []string              `json:"invalid_runs,omitempty"`
	PackVersion  string                `json:"pack_version"`
	Endpoint     string                `json:"endpoint,omitempty"`
	DryRun       bool                  `json:"dry_run"`
	SpentUSD     float64               `json:"spent_usd"`
	BudgetHit    bool                  `json:"budget_hit"`
}

type scoredRow struct {
	System       string   `json:"system"`
	Run          int      `json:"run"`
	CaseID       string   `json:"case_id"`
	Class        string   `json:"class"`
	Pass         bool     `json:"pass"`
	Problems     []string `json:"problems,omitempty"`
	FullPass     bool     `json:"full_pass"`
	FullProblems []string `json:"full_problems,omitempty"`
}

type failureRow struct {
	System          string   `json:"system"`
	Run             int      `json:"run"`
	CaseID          string   `json:"case_id"`
	Class           string   `json:"class"`
	Problems        []string `json:"problems"`
	FirstWrongLayer string   `json:"first_wrong_layer"`
}

func checkOutDir(dir string) error {
	if ents, err := os.ReadDir(dir); err == nil && len(ents) > 0 {
		return fmt.Errorf("thư mục bằng chứng %s đã có tệp: không ghi đè bằng chứng cũ", filepath.Base(dir))
	}
	return nil
}

func writeEvidence(dir string, m manifestInfo, recs []askRecord, scored []scoredRow, aggregate any, failures []failureRow, cost []costRow, summary string) error {
	if err := checkOutDir(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	writeJSON := func(name string, v any) error {
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, name), append(b, '\n'), 0o644)
	}
	writeJSONL := func(name string, n int, at func(i int) any) error {
		var sb strings.Builder
		for i := 0; i < n; i++ {
			b, err := json.Marshal(at(i))
			if err != nil {
				return err
			}
			sb.Write(b)
			sb.WriteByte('\n')
		}
		return os.WriteFile(filepath.Join(dir, name), []byte(sb.String()), 0o644)
	}
	for _, step := range []func() error{
		func() error { return writeJSON("manifest.json", m) },
		func() error { return writeJSONL("raw-runs.jsonl", len(recs), func(i int) any { return recs[i] }) },
		func() error { return writeJSONL("scored.jsonl", len(scored), func(i int) any { return scored[i] }) },
		func() error { return writeJSON("aggregate.json", aggregate) },
		func() error {
			return writeJSONL("failures.jsonl", len(failures), func(i int) any { return failures[i] })
		},
		func() error { return writeJSON("cost.json", cost) },
		func() error { return os.WriteFile(filepath.Join(dir, "ket-qua.md"), []byte(summary), 0o644) },
	} {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func newManifest(cfg config, mc models.Config, gw models.Gateway, fake bool, systems []string, cases int, files []string) manifestInfo {
	rev, dirty := gitState()
	m := manifestInfo{
		Schema: 1, Tool: "g7run", GitRevision: rev, GitDirty: dirty, GoVersion: runtime.Version(),
		OS: runtime.GOOS + "/" + runtime.GOARCH, NumCPU: runtime.NumCPU(), FakeModel: fake,
		Provider: mc.Provider, Model: mc.Model, SystemPromptSH: textSHA256(models.SystemPrompt()),
		K: cfg.k, TopK: cfg.topK, Systems: systems, GateSystems: gateSystems, Cases: cases,
		Files: map[string]string{}, BudgetUSD: cfg.budget,
		ModelParams: map[string]any{},
	}
	m.PriceTable, _ = priceTable()
	if bg, ok := gw.(*budgetGateway); ok {
		gw = bg.inner
	}
	if g, ok := gw.(*models.Messages); ok {
		m.Endpoint = models.EndpointForLog(g.BaseURL)
		m.ModelParams = map[string]any{
			"max_tokens": g.MaxTokens, "temperature": g.Temperature, "thinking": g.Thinking,
			"effort": g.Effort, "max_retries": g.MaxRetries,
		}
	}
	cwd, _ := os.Getwd()
	for _, f := range files {
		if f == "" {
			continue
		}
		name := f
		if filepath.IsAbs(f) {
			if rel, err := filepath.Rel(cwd, f); err == nil && !strings.HasPrefix(rel, "..") {
				name = rel
			} else {
				name = "(ngoài repo)/" + filepath.Base(f)
			}
		}
		m.Files[filepath.ToSlash(name)] = fileSHA256(f)
	}
	m.DataManifest = fileSHA256(filepath.Join(cfg.data, "manifest.json"))
	m.Grade, m.ScorerFrozen, m.Pilot = cfg.grade, scorerFrozen, cfg.pilot
	return m
}
