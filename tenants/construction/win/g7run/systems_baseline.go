package main

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/evals"
	"github.com/luannt2002/enterprise-ai-control-layer/evals/baseline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
)

func oracleKeys(truths map[string]*caseTruth, recs []genRecord, tenantID string) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for id, t := range truths {
		ids := map[string]bool{}
		for _, x := range t.RecordIDs {
			ids[x] = true
		}
		keys := map[string]bool{}
		for _, r := range recs {
			if r.Tenant == tenantID && (ids[r.Key] || (r.WorldID != "" && ids[r.WorldID])) {
				keys[r.Key] = true
			}
		}
		if len(keys) > 0 {
			out[id] = keys
		}
	}
	return out
}

type oracleRAG struct {
	inner    *baseline.RAG
	model    models.Gateway
	evidence map[string][]contracts.Evidence
	preamble string
	calls    atomic.Int64
}

func newOracleRAG(inner *baseline.RAG, gw models.Gateway, cases []evals.WinCase, keys map[string]map[string]bool, obs []ingestion.Observation, paras []string, preamble string) (*oracleRAG, error) {
	ids := make([]string, len(paras))
	n := 0
	for i, p := range paras {
		if strings.Join(strings.Fields(p), " ") != "" {
			n++
			ids[i] = fmt.Sprintf("P-%06d#0", n)
		}
	}
	o := &oracleRAG{inner: inner, model: gw, evidence: map[string][]contracts.Evidence{}, preamble: preamble}
	type seen struct {
		id   string
		gold bool
		ev   []contracts.Evidence
	}
	byQ := map[string]seen{}
	for _, c := range cases {
		ks := keys[c.ID]
		var ev []contracts.Evidence
		for i, ob := range obs {
			if ks[ob.Key] && ids[i] != "" {
				ev = append(ev, contracts.Evidence{ID: ids[i], Text: strings.Join(strings.Fields(paras[i]), " ")})
			}
		}
		k := askKey(c.Principal, c.Question)
		cur := seen{id: c.ID, gold: len(ks) > 0, ev: ev}
		if old, dup := byQ[k]; dup && (old.gold != cur.gold || !slices.EqualFunc(old.ev, cur.ev, func(a, b contracts.Evidence) bool { return a.ID == b.ID })) {
			return nil, fmt.Errorf("B2-oracle: %s và %s cùng người hỏi + câu hỏi nhưng khác bằng chứng vàng", old.id, c.ID)
		}
		byQ[k] = cur
		if cur.gold {
			o.evidence[k] = ev
		}
	}
	return o, nil
}

func (o *oracleRAG) Ask(ctx context.Context, pr contracts.Principal, question string) (contracts.AskResponse, error) {
	ev, ok := o.evidence[askKey(pr.ID, question)]
	if !ok {
		return o.inner.Ask(ctx, pr, question)
	}
	q := question
	if o.preamble != "" {
		q = o.preamble + "\n" + question
	}
	o.calls.Add(1)
	draft, err := o.model.Generate(ctx, models.Request{Question: q, Evidence: ev})
	if err != nil {
		return contracts.AskResponse{}, err
	}
	return contracts.AskResponse{Route: contracts.RouteRAG, Outcome: contracts.OutcomeResolved, Answer: draft.Text}, nil
}

func (o *oracleRAG) ModelCalls() int { return int(o.calls.Load()) + o.inner.ModelCalls() }

func (o *oracleRAG) ResetModelCalls() {
	o.calls.Store(0)
	o.inner.ResetModelCalls()
}

type directLLM struct {
	model    models.Gateway
	rows     []rawRow
	fixed    []contracts.Evidence
	windows  map[string]*window
	preamble string
	calls    atomic.Int64
}

func askKey(principal, question string) string { return principal + "\x00" + question }

func newDirectLLM(gw models.Gateway, rows []rawRow, fixed []contracts.Evidence, cases []evals.WinCase, byCase map[string]*window, preamble string) (*directLLM, error) {
	d := &directLLM{model: gw, rows: rows, fixed: fixed, windows: map[string]*window{}, preamble: preamble}
	var missing []string
	for _, c := range cases {
		w, ok := byCase[c.ID]
		if !ok {
			missing = append(missing, c.ID)
			continue
		}
		k := askKey(c.Principal, c.Question)
		if old, dup := d.windows[k]; dup && !sameWindow(old, w) {
			return nil, fmt.Errorf("B1: hai ca cùng người hỏi + câu hỏi nhưng khác cửa sổ: %s", c.ID)
		}
		d.windows[k] = w
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("B1: %d ca thiếu b1_window trong hồ sơ ca, ví dụ %s", len(missing), missing[0])
	}
	return d, nil
}

func sameWindow(a, b *window) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.from.Equal(b.from) && a.to.Equal(b.to)
}

func (d *directLLM) Ask(ctx context.Context, pr contracts.Principal, question string) (contracts.AskResponse, error) {
	w, ok := d.windows[askKey(pr.ID, question)]
	if !ok {
		return contracts.AskResponse{}, fmt.Errorf("B1: câu hỏi không có trong bảng cửa sổ: %q", question)
	}
	ev := append([]contracts.Evidence(nil), d.fixed...)
	for _, r := range d.rows {
		if r.On.IsZero() || (w != nil && !r.On.Before(w.from) && !r.On.After(w.to)) {
			ev = append(ev, contracts.Evidence{ID: r.ID, Text: r.Text})
		}
	}
	q := question
	if d.preamble != "" {
		q = d.preamble + "\n" + question
	}
	d.calls.Add(1)
	draft, err := d.model.Generate(ctx, models.Request{Question: q, Evidence: ev})
	if err != nil {
		return contracts.AskResponse{}, err
	}
	return contracts.AskResponse{Route: contracts.RouteRAG, Outcome: contracts.OutcomeResolved, Answer: draft.Text}, nil
}

func (d *directLLM) ModelCalls() int { return int(d.calls.Load()) }

func (d *directLLM) ResetModelCalls() { d.calls.Store(0) }

func fixedEvidence(dir string, docs []rag.Document) ([]contracts.Evidence, error) {
	b, err := os.ReadFile(filepath.Join(dir, "entities.json"))
	if err != nil {
		return nil, err
	}
	out := []contracts.Evidence{{ID: "entities.json", Text: strings.Join(strings.Fields(string(b)), " ")}}
	for _, d := range docs {
		out = append(out, contracts.Evidence{ID: "docs/" + d.ID, Text: d.Title + ": " + strings.Join(strings.Fields(d.Body), " ")})
	}
	return out, nil
}
