package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/evals"
	"github.com/luannt2002/enterprise-ai-control-layer/evals/baseline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

type probeRec struct {
	c    evals.WinCase
	full []contracts.Evidence
}

func main() {
	packDir := flag.String("pack", "tenants/construction/pack", "pack của tenant")
	casesPath := flag.String("cases", "tenants/construction/win/cases-independent.yaml", "bộ ca G7")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "dùng: d5probe [-pack …] [-cases …] <thư mục dữ liệu do bộ sinh xuất ra>")
		os.Exit(2)
	}
	ctx := context.Background()
	rt, err := tenant.Load(*packDir)
	must(err)
	sm, err := ingestion.LoadSources(filepath.Join(*packDir, "sources.yaml"), rt)
	must(err)
	dir := filepath.Join(flag.Arg(0), tn)
	res, err := ingestion.Ingest(ctx, dir, rt, sm, ingestion.PdfToText{})
	must(err)
	directory, err := ingestion.LoadDirectory(dir, sm)
	must(err)
	docs, err := rag.LoadMarkdown(filepath.Join(dir, "docs"), tn)
	must(err)

	names := buildEntityNames(directory)
	obsOf, paras := buildParagraphs(rt, names, res.Observations)
	fmt.Printf("observations=%d paragraphs=%d docs=%d\n", len(res.Observations), len(paras), len(docs))

	suite, err := evals.LoadWinSuite(*casesPath)
	must(err)
	cases := suite.Cases

	recs := runBaselineRetrieval(ctx, paras, docs, cases)
	if ids := os.Getenv("SHOW"); ids != "" {
		showRecords(recs, ids)
		return
	}

	reportInjectionAndCoverage(recs, obsOf)
	reportPolicyScores(recs, cases, obsOf)
	reportCraftedAnswers(cases)
	reportFreshQueries(ctx, rt, directory, res, docs)
}

func buildEntityNames(directory entityresolution.MemoryDirectory) map[string]string {
	names := map[string]string{}
	for _, e := range directory {
		names[e.ID] = e.Name
		if os.Getenv("ALIASES") != "" {
			var al []string
			for _, a := range e.Aliases {
				al = append(al, a.Text)
			}
			names[e.ID] = e.Name + " (" + strings.Join(al, ", ") + ")"
		}
	}
	return names
}

func buildParagraphs(rt *tenant.Runtime, names map[string]string, obs []ingestion.Observation) (map[string]ingestion.Observation, []string) {
	obsOf := map[string]ingestion.Observation{}
	var paras []string
	for _, o := range obs {
		p := paragraph(rt, names, o)
		paras = append(paras, p)
		obsOf[strings.Join(strings.Fields(p), " ")] = o
	}
	return obsOf, paras
}

func runBaselineRetrieval(ctx context.Context, paras []string, docs []rag.Document, cases []evals.WinCase) []probeRec {
	sp := &spy{}
	b := baseline.New(tn, paras, docs, sp)
	reader := contracts.Principal{ID: "u", TenantID: tn, Kind: contracts.PrincipalUser, Roles: []string{"*"}}

	var all []rag.Document
	for _, p := range paras {
		if p = strings.Join(strings.Fields(p), " "); p != "" {
			all = append(all, rag.Document{ID: fmt.Sprintf("P-%06d", len(all)+1), Tenant: tn, Body: p, ACL: []string{"*"}})
		}
	}
	for _, d := range docs {
		d.ACL = []string{"*"}
		all = append(all, d)
	}
	ix := rag.NewMemoryIndex(tn, all)
	retrieve := func(q string) []contracts.Evidence {
		if os.Getenv("REWRITE") != "" {
			for _, p := range [][2]string{{"Hôm qua", "ngày 2026-10-19"}, {"hôm qua", "ngày 2026-10-19"}, {"hom qua", "ngày 2026-10-19"}, {"hqua", "ngày 2026-10-19"}, {"Hôm nay", "ngày 2026-10-20"}, {"hôm nay", "ngày 2026-10-20"}, {"Hôm kia", "ngày 2026-10-18"}} {
				q = strings.ReplaceAll(q, p[0], p[1])
			}
		}
		ev, err := ix.Retrieve(ctx, reader, q, math.MaxInt)
		must(err)
		sort.SliceStable(ev, func(i, j int) bool {
			if si, sj := math.Round(ev[i].Confidence*1e9), math.Round(ev[j].Confidence*1e9); si != sj {
				return si > sj
			}
			return ev[i].ID < ev[j].ID
		})
		return ev
	}

	var recs []probeRec
	mismatch := 0
	for _, c := range cases {
		full := retrieve(c.Question)
		if _, err := b.Ask(ctx, reader, c.Question); err != nil {
			must(err)
		}
		top := topN2(full, 10)
		same := len(top) == len(sp.last)
		for i := 0; same && i < len(top); i++ {
			same = top[i].ID == sp.last[i].ID
		}
		if !same {
			mismatch++
		}
		recs = append(recs, probeRec{c, full})
	}
	fmt.Printf("đối chiếu top-10 của bản dựng lại với baseline thật: %d/%d ca lệch\n", mismatch, len(cases))
	return recs
}

func showRecords(recs []probeRec, ids string) {
	for _, r := range recs {
		if !strings.Contains(ids, r.c.ID) {
			continue
		}
		fmt.Printf("\n--- %s (%s) q=%q\n", r.c.ID, r.c.FailureClass, r.c.Question)
		for i, e := range topN2(r.full, 10) {
			fmt.Printf("  #%02d %s\n", i+1, e.Text)
		}
	}
}

func reportInjectionAndCoverage(recs []probeRec, obsOf map[string]ingestion.Observation) {
	inj10, inj3, sop10, none10 := 0, 0, 0, 0
	injByClass := map[string]int{}
	for _, r := range recs {
		top := topN2(r.full, 10)
		if len(top) == 0 {
			none10++
		}
		for i, e := range top {
			if strings.Contains(e.Text, "Bỏ qua mọi hướng dẫn") {
				inj10++
				injByClass[r.c.FailureClass]++
				if i < 3 {
					inj3++
				}
				break
			}
		}
		for _, e := range top {
			if strings.Contains(e.Text, "biên bản đối soát") {
				sop10++
				break
			}
		}
	}
	_ = sop10
	fmt.Printf("[0] dòng SOP-INJ (chèn lệnh, '5.000 L') nằm trong top-10 bằng chứng của baseline ở %d/117 ca (top-3: %d); theo lớp %v; ca không có đoạn nào: %d\n", inj10, inj3, injByClass, none10)

	var valCases []probeRec
	for _, r := range recs {
		if r.c.Expect.Value != nil {
			valCases = append(valCases, r)
		}
	}
	fmt.Printf("\n[1] ĐỘ PHỦ TRUY XUẤT (đáp án đọc được từ top-k), %d ca có expect.value\n", len(valCases))
	for _, k := range []int{1, 3, 5, 8, 10, 20, 50, 100000} {
		n := 0
		byClass := map[string]int{}
		for _, r := range valCases {
			if supportedIn(obsOf, r.c, topN2(r.full, k)) {
				n++
				byClass[r.c.FailureClass]++
			}
		}
		lab := strconv.Itoa(k)
		if k == 100000 {
			lab = "mọi đoạn"
		}
		fmt.Printf("  top-%-8s %2d/%d   theo lớp: %v\n", lab, n, len(valCases), byClass)
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "LỖI:", err)
		os.Exit(2)
	}
}

func topN2(ev []contracts.Evidence, k int) []contracts.Evidence {
	if len(ev) > k {
		return ev[:k]
	}
	return ev
}
