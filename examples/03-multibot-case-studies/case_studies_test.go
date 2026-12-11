package multibotcases_test

import (
	"context"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

type caseStudySource struct {
	ID       string
	Category string
	URL      string
	WantKind string
}

var publicCaseStudies = []caseStudySource{
	{"doc_03", "CS03-BrandGuideline", "https://docs.google.com/document/d/17197b63qkfClkTSetWTc_rZyN61bnnf7vQdWKcCqb18/edit?usp=sharing", rag.GoogleKindDoc},
	{"doc_04", "CS03-ProcessDoc", "https://docs.google.com/document/d/1ANWdkUzLtnes16ykIgqTttuD15XDuo-YJaATO5Evo94/edit?tab=t.0#heading=h.oc33oxfrvcd2", rag.GoogleKindDoc},
	{"doc_07", "CS03-ProductZaloBot", "https://docs.google.com/document/d/1dwJoVWKEtaDDtFVajyzRzJZKWVdRcEvLwCgXJoQr9hY/edit?tab=t.0#heading=h.4k44q9xkrk2x", rag.GoogleKindDoc},
	{"doc_08", "CS04-SLATable30", "https://docs.google.com/document/d/1w7nxq1FP_ICqOOSfrLTO0HHmGeOhwYjG/edit", rag.GoogleKindDoc},
	{"doc_10", "CS02-Catalog", "https://docs.google.com/spreadsheets/d/1-bN64DAXW1ShhPUuz9kRQ3zFdQQQPp2pHIjnPrFqUCo/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_13", "CS06-BotScriptFlood", "https://docs.google.com/spreadsheets/d/12SYTh8EFovkzNkYrjyDRhkCsGIL19RETXi1vLpbpsos/edit?gid=470786865#gid=470786865", rag.GoogleKindSheet},
	{"doc_14", "CS06-FeatureSpec", "https://docs.google.com/spreadsheets/d/12ng6WDydipgwxYsTL3R6PCuuAfcsJqUrIEt5DLFbao0/edit?gid=1017231042#gid=1017231042", rag.GoogleKindSheet},
	{"doc_15", "CS02-Products", "https://docs.google.com/spreadsheets/d/15iqfnK9WCI7lWWXpsrJ5Yn2rm-vnFggqvXwPnXqjMrM/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_16", "CS06-TinySheet", "https://docs.google.com/spreadsheets/d/16iXukg8LLo16vdKcsk5zv7xB9HEBHlnZUNNrGDcH8Zk/edit?gid=29184322#gid=29184322", rag.GoogleKindSheet},
	{"doc_17", "CS02-Inventory", "https://docs.google.com/spreadsheets/d/18sDh8pzR2GvTrTH79V_sveJl5jEZVmqrU5Tbd2Wn7G8/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_20", "CS02-Catalog2", "https://docs.google.com/spreadsheets/d/1CHx9XOwT5f7BcqWFSZzKF2WGVvfljbNfOrYNtXnve1s/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_21", "CS02-Catalog3", "https://docs.google.com/spreadsheets/d/1EExyLwCfPAhffEtbW8Xiv4fdBCyPkt9mDy2_mQkE49s/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_22", "CS06-RequestsLarge", "https://docs.google.com/spreadsheets/d/1FG4GFz9WKjun-ztn7o828e_S6bW1EUxBkK9LIro5L8E/edit?gid=473436559#gid=473436559", rag.GoogleKindSheet},
	{"doc_24", "CS01-ShortSheet", "https://docs.google.com/spreadsheets/d/1KL1ELDEJtPo1azy-V9cGXDlV3MgZCFx_Tea0GfdqyMQ/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_25", "CS01-SpaCatalog82", "https://docs.google.com/spreadsheets/d/1OrxC0uPkC66ioM1_5ER1XTRzBrACaZAVQE-hdMctwyU/edit?gid=749628067#gid=749628067", rag.GoogleKindSheet},
	{"doc_26", "CS01-ShortList", "https://docs.google.com/spreadsheets/d/1TlXuW7UJQ1WrOyZxS3ZQDZ5GR5YtqhB02JnqeR0ZN2s/edit?gid=263010860#gid=263010860", rag.GoogleKindSheet},
	{"doc_27", "CS02-Services", "https://docs.google.com/spreadsheets/d/1Ttx_A0bztHxjeUtX0SYjzICbctD7CASdWHgWq2ymL_A/edit?gid=758488312#gid=758488312", rag.GoogleKindSheet},
	{"doc_29", "CS01-BangGiaSpa", "https://docs.google.com/spreadsheets/d/1YReM0tEpl8EMKqwV734R8IbzEufesX7u5RkkrRQGrhU/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_30", "CS02-Catalog4", "https://docs.google.com/spreadsheets/d/1ZeQWLmlRR17o5hPmQ6eLKnpTOE35SaAZ7bP29EaYqu4/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_31", "CS05-FAQFlood", "https://docs.google.com/spreadsheets/d/1bGxoDhW3BLWfpJ9k4RRAgLpmX-fMBZhVYhFRhzuTb5s/edit?gid=311110033#gid=311110033", rag.GoogleKindSheet},
	{"doc_32", "CS05-FAQDetails", "https://docs.google.com/spreadsheets/d/1bGxoDhW3BLWfpJ9k4RRAgLpmX-fMBZhVYhFRhzuTb5s/edit?gid=378435165#gid=378435165", rag.GoogleKindSheet},
	{"doc_36", "CS02-Catalog5", "https://docs.google.com/spreadsheets/d/1gRCX9TXltpAfE37UWqG-vPoBqcVBxYtxtVjchlL6u0Q/edit?usp=sharing", rag.GoogleKindSheet},
	{"doc_37", "CS02-Catalog6", "https://docs.google.com/spreadsheets/d/1gwrR5lMHC7r38SX4oAgsNdfCAXhkNCe80YEhW7x3X6I/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_38", "CS03-LongCells", "https://docs.google.com/spreadsheets/d/1nXKGzNc4Q4vHOKpcaxI5a0V9PNAzd9s7z2GFBE1Tacg/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_39", "CS05-VehicleFAQFlood", "https://docs.google.com/spreadsheets/d/1nmD4uTr5U0OgqMGKLdjfu6Z06mWuVsflXRFEbacFerE/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_40", "CS06-QATestCasesFlood", "https://docs.google.com/spreadsheets/d/1oi_Z4shWJqHrW9FKk1g5duXo4B2591ryCit_h73gEHA/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_41", "CS03-LongTextSheet", "https://docs.google.com/spreadsheets/d/1picnypTYev-rCxMddcxu-SdGMwgucpIUHnUkhnuRdO8/edit?gid=1891404376#gid=1891404376", rag.GoogleKindSheet},
	{"doc_42", "CS02-LargeSheet", "https://docs.google.com/spreadsheets/d/1qV-fbiCuh1kLDi-wMC0OPgzs6odND4YOVNO3em3S39E/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_43", "CS02-FashionCatalog", "https://docs.google.com/spreadsheets/d/1uH0XKz4XqJM9AqC8ous9U_IHiF4k2fYuM7wt2Sdkjbg/edit?gid=0#gid=0", rag.GoogleKindSheet},
	{"doc_44", "CS02-PricingSheet", "https://docs.google.com/spreadsheets/d/1xPDHMb_jtZq4dM5aTFWQ6EBEqGkRJg-tD2e8oxQbh8s/edit?hl=vi", rag.GoogleKindSheet},
}

func TestCaseStudyCatalogURLResolution(t *testing.T) {
	if len(publicCaseStudies) != 30 {
		t.Fatalf("expected 30 public case studies, got %d", len(publicCaseStudies))
	}
	for _, cs := range publicCaseStudies {
		u, kind, err := rag.BuildGoogleExportURL(cs.URL)
		if err != nil || kind != cs.WantKind || u == "" {
			t.Fatalf("%s (%s): BuildGoogleExportURL failed: u=%q kind=%q err=%v", cs.ID, cs.Category, u, kind, err)
		}
	}
}

func TestLiveMultiBotCaseStudiesIngestion(t *testing.T) {
	if os.Getenv("EAIS_LIVE_CASES") != "1" {
		t.Skip("set EAIS_LIVE_CASES=1 to run live download & ingestion across all 30 public case studies")
	}
	client := &http.Client{Timeout: 15 * time.Second}
	parser := &rag.TieredParser{}
	ctxer := &rag.AutoContextualizer{}

	for _, cs := range publicCaseStudies {
		t.Run(cs.ID+"_"+cs.Category, func(t *testing.T) {
			expURL, kind, err := rag.BuildGoogleExportURL(cs.URL)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := client.Get(expURL)
			if err != nil {
				t.Fatalf("HTTP GET failed: %v", err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("HTTP %d for %s", resp.StatusCode, cs.ID)
			}
			raw, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
			if err != nil {
				t.Fatal(err)
			}
			ext := ".docx"
			if kind == rag.GoogleKindSheet {
				ext = ".csv"
			}
			md, rep, err := parser.Parse(context.Background(), cs.ID+ext, raw)
			if err != nil {
				t.Fatalf("TieredParser failed: %v", err)
			}
			doc := ctxer.Enrich(context.Background(), rag.Document{ID: cs.ID, Title: cs.ID, Body: md})
			if doc.Summary != "" {
				rep = rag.IngestDryRun(doc)
			}
			if rep.Status == rag.IngestRed || rep.TotalChunks == 0 || rep.LowQualityChunks > 0 {
				t.Fatalf("unexpected degraded dry-run: %+v", rep)
			}
			t.Logf("[%s] %s chunks=%d cov=%.2f flood=%d tiny=%d", cs.ID, rep.Status, rep.TotalChunks, rep.Coverage, rep.FloodCellsCleaned, rep.TinyChunks)
		})
	}
}
