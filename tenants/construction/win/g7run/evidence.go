package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/evals"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"sort"
	"strings"
	"sync"
	"time"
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

func (r *recorder) ModelCalls() int { return r.mc.ModelCalls() }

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
