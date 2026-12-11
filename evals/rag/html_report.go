package ragcases

import (
	"encoding/json"
	"io"
	"sort"
	"strings"
	"time"

	irag "github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	inspectorui "github.com/luannt2002/enterprise-ai-control-layer/ui/inspector"
)

const reportPayloadPlaceholder = "__EAIS_REPORT_JSON__"

type DocumentEvalEntry struct {
	Name       string                   `json:"name"`
	Format     string                   `json:"format"`
	RawBytes   int                      `json:"raw_bytes"`
	ParseError string                   `json:"parse_error,omitempty"`
	Inspect    irag.IngestInspectReport `json:"inspect"`
}

type QueryEvalEntry struct {
	Category      string  `json:"category,omitempty"`
	Query         string  `json:"query"`
	ExpandedQuery string  `json:"expanded_query,omitempty"`
	Path          string  `json:"path,omitempty"`
	TopScore      float64 `json:"top_score"`
	MinScore      float64 `json:"min_score"`
	HitAt4        float64 `json:"hit_at_4"`
	RecallAt5     float64 `json:"recall_at_5"`
	MRR           float64 `json:"mrr"`
	NDCG          float64 `json:"ndcg"`
	Outcome       string  `json:"outcome,omitempty"`
	S9Passed      bool    `json:"s9_passed"`
	TotalMs       int64   `json:"total_ms"`
}

type CategoryScore struct {
	Category  string  `json:"category"`
	Count     int     `json:"count"`
	HitAt4    float64 `json:"hit_at_4"`
	RecallAt5 float64 `json:"recall_at_5"`
	MRR       float64 `json:"mrr"`
	NDCG      float64 `json:"ndcg"`
}

type ABComparison struct {
	BeforePass  int     `json:"before_pass"`
	AfterPass   int     `json:"after_pass"`
	TotalCases  int     `json:"total_cases"`
	PValue      float64 `json:"p_value"`
	Significant bool    `json:"significant"`
}

type BatchSummary struct {
	TotalDocs         int             `json:"total_docs"`
	GreenDocs         int             `json:"green_docs"`
	YellowDocs        int             `json:"yellow_docs"`
	RedDocs           int             `json:"red_docs"`
	AuditPassedDocs   int             `json:"audit_passed_docs"`
	AvgAuditScore     float64         `json:"avg_audit_score"`
	TotalChunks       int             `json:"total_chunks"`
	TinyChunks        int             `json:"tiny_chunks"`
	LowQualityChunks  int             `json:"low_quality_chunks"`
	FloodCellsCleaned int             `json:"flood_cells_cleaned"`
	AvgCoverage       float64         `json:"avg_coverage"`
	AvgHitAt4         float64         `json:"avg_hit_at_4"`
	AvgRecallAt5      float64         `json:"avg_recall_at_5"`
	AvgMRR            float64         `json:"avg_mrr"`
	AvgNDCG           float64         `json:"avg_ndcg"`
	S9PassRate        float64         `json:"s9_pass_rate"`
	ByCategory        []CategoryScore `json:"by_category,omitempty"`
}

type BatchEvalReport struct {
	Title       string              `json:"title"`
	GeneratedAt string              `json:"generated_at"`
	Summary     BatchSummary        `json:"summary"`
	Documents   []DocumentEvalEntry `json:"documents"`
	Queries     []QueryEvalEntry    `json:"queries,omitempty"`
	AB          *ABComparison       `json:"ab,omitempty"`
}

func ComputeBatchSummary(docs []DocumentEvalEntry, queries []QueryEvalEntry) BatchSummary {
	var sum BatchSummary
	sum.TotalDocs = len(docs)
	var covSum, auditSum float64
	for _, d := range docs {
		auditSum += float64(d.Inspect.Audit.Scores.Overall)
		if d.Inspect.Audit.Verdict == irag.VerdictPass {
			sum.AuditPassedDocs++
		}
		if d.ParseError != "" || d.Inspect.DryRun.Status == irag.IngestRed {
			sum.RedDocs++
			continue
		}
		switch d.Inspect.DryRun.Status {
		case irag.IngestGreen:
			sum.GreenDocs++
		case irag.IngestYellow:
			sum.YellowDocs++
		default:
			sum.RedDocs++
		}
		sum.TotalChunks += d.Inspect.Scorecard.TotalChunks
		sum.TinyChunks += d.Inspect.Scorecard.TinyChunks
		sum.LowQualityChunks += d.Inspect.Scorecard.LowQualityChunks
		sum.FloodCellsCleaned += d.Inspect.Scorecard.FloodCellsCleaned
		covSum += d.Inspect.Scorecard.Coverage
	}
	if sum.TotalDocs > 0 {
		sum.AvgCoverage = covSum / float64(sum.TotalDocs)
		sum.AvgAuditScore = auditSum / float64(sum.TotalDocs)
	}
	if len(queries) > 0 {
		var h4, r5, mrr, ndcg float64
		var s9Pass int
		cats := make(map[string]*CategoryScore)
		for _, q := range queries {
			h4 += q.HitAt4
			r5 += q.RecallAt5
			mrr += q.MRR
			ndcg += q.NDCG
			if q.S9Passed {
				s9Pass++
			}
			cat := strings.TrimSpace(q.Category)
			if cat == "" {
				cat = "general"
			}
			cs := cats[cat]
			if cs == nil {
				cs = &CategoryScore{Category: cat}
				cats[cat] = cs
			}
			cs.Count++
			cs.HitAt4 += q.HitAt4
			cs.RecallAt5 += q.RecallAt5
			cs.MRR += q.MRR
			cs.NDCG += q.NDCG
		}
		n := float64(len(queries))
		sum.AvgHitAt4 = h4 / n
		sum.AvgRecallAt5 = r5 / n
		sum.AvgMRR = mrr / n
		sum.AvgNDCG = ndcg / n
		sum.S9PassRate = float64(s9Pass) / n
		keys := make([]string, 0, len(cats))
		for k := range cats {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			cs := cats[k]
			cn := float64(cs.Count)
			cs.HitAt4 /= cn
			cs.RecallAt5 /= cn
			cs.MRR /= cn
			cs.NDCG /= cn
			sum.ByCategory = append(sum.ByCategory, *cs)
		}
	}
	return sum
}

func RenderHTMLReport(w io.Writer, report BatchEvalReport) error {
	if report.GeneratedAt == "" {
		report.GeneratedAt = time.Now().UTC().Format(time.RFC3339)
	}
	if report.Title == "" {
		report.Title = "EAIS 5-Stage RAG & Control Evaluation Report"
	}
	if report.Summary.TotalDocs == 0 && (len(report.Documents) > 0 || len(report.Queries) > 0) {
		report.Summary = ComputeBatchSummary(report.Documents, report.Queries)
	}
	raw, err := json.Marshal(report)
	if err != nil {
		return err
	}
	safeJSON := strings.ReplaceAll(string(raw), "</", `<\/`)
	safeJSON = strings.ReplaceAll(safeJSON, "\u2028", `\u2028`)
	safeJSON = strings.ReplaceAll(safeJSON, "\u2029", `\u2029`)
	rendered := strings.Replace(inspectorui.EvalReportHTML, reportPayloadPlaceholder, safeJSON, 1)
	_, err = io.WriteString(w, rendered)
	return err
}
