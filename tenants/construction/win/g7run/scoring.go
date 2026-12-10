package main

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/evals"
	"github.com/luannt2002/enterprise-ai-control-layer/evals/baseline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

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
