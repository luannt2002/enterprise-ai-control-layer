package main

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"go.yaml.in/yaml/v3"
	"golang.org/x/text/unicode/norm"
	"os"
	"strings"
	"sync/atomic"
	"unicode/utf8"
)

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

func (e eaisAsker) ModelCalls() int { return int(e.gw.n.Load()) }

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
