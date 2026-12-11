package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	evalrag "github.com/luannt2002/enterprise-ai-control-layer/evals/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	irag "github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

type releaseReportPayload struct {
	ReadyForProd bool                         `json:"ready_for_prod"`
	Summary      evalrag.BatchSummary         `json:"summary"`
	Verdicts     []evalrag.ReleaseGateVerdict `json:"verdicts"`
	Certificates []string                     `json:"certificates"`
}

func cmdVerifyRelease(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fsFlags := newFlags("verify-release", stderr)
	inputPath := fsFlags.String("input", "", "tệp hoặc thư mục tài liệu đầu vào (bắt buộc)")
	probesPath := fsFlags.String("probes", "", "tệp JSON chứa danh sách SemanticProbe")
	packDir := fsFlags.String("pack", "", "thư mục tenant pack (tùy chọn cho chế độ -live)")
	live := fsFlags.Bool("live", false, "bật gọi Embedder/Reranker/Answerer thật từ biến môi trường")
	roleName := fsFlags.String("role", "admin", "vai trò principal dùng khi chạy verify-release")
	outHTML := fsFlags.String("out", "verify-release.html", "đường dẫn xuất báo cáo HTML")
	outJSON := fsFlags.String("json", "", "đường dẫn tùy chọn xuất báo cáo JSON + SHA-256 certificate")
	minPass := fsFlags.Float64("min-pass-rate", 0.95, "tỷ lệ đạt tối thiểu [0..1]")
	minScore := fsFlags.Int("min-avg-score", 90, "điểm 5-step trung bình tối thiểu [0..100]")
	zeroRed := fsFlags.Bool("require-zero-red", true, "chặn phát hành nếu có tài liệu RED")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(*inputPath) == "" || fsFlags.NArg() != 0 {
		fmt.Fprintln(stderr, "verify-release: cần -input <file-or-dir>, không có đối số thừa")
		return 2
	}

	files, err := collectEvalFiles(*inputPath)
	if err != nil {
		fmt.Fprintln(stderr, "verify-release:", err)
		return 1
	}
	if len(files) == 0 {
		fmt.Fprintln(stderr, "verify-release: không tìm thấy tài liệu hỗ trợ nào trong", *inputPath)
		return 1
	}

	var customProbes []evalrag.SemanticProbe
	if strings.TrimSpace(*probesPath) != "" {
		customProbes, err = loadSemanticProbes(*probesPath)
		if err != nil {
			fmt.Fprintln(stderr, "verify-release:", err)
			return 1
		}
	}

	deps, tenantID, err := buildReleaseGateDeps(*live, *packDir)
	if err != nil {
		fmt.Fprintln(stderr, "verify-release:", err)
		return 1
	}

	ecfg, _ := LoadEnterpriseRAGConfig(os.Getenv)
	pdfReader := ingestion.PdfToText{}
	parser := BuildTieredParser(ecfg, func(p string) (string, error) {
		return pdfReader.PDFTextContext(ctx, p)
	})
	ctxer := BuildAutoContextualizer(nil)

	pr := contracts.Principal{
		ID:       "release-gate",
		Kind:     contracts.PrincipalUser,
		TenantID: contracts.TenantID(tenantID),
		Roles:    []string{*roleName},
	}
	policy := evalrag.ReleaseGatePolicy{
		MinPassRate:    *minPass,
		MinAvgScore:    *minScore,
		RequireZeroRed: *zeroRed,
	}

	entries := make([]evalrag.DocumentEvalEntry, 0, len(files))
	verdicts := make([]evalrag.ReleaseGateVerdict, 0, len(files))
	var allQueries []evalrag.QueryEvalEntry
	var certs []string
	readyAll := true

	for _, fp := range files {
		entry, doc := evaluateForRelease(ctx, fp, tenantID, *roleName, parser, ctxer)
		entries = append(entries, entry)
		probes := customProbes
		if len(probes) == 0 {
			probes = defaultSmokeProbes(doc)
		}
		v := evalrag.RunSemanticReleaseGateWithDeps(ctx, pr, doc, probes, policy, deps)
		verdicts = append(verdicts, v)
		allQueries = append(allQueries, v.QueryEntries...)
		for _, rep := range v.Reports {
			certs = append(certs, rep.CertificateHash)
		}
		if !v.ReadyForProd {
			readyAll = false
		}
	}

	summary := evalrag.ComputeBatchSummary(entries, allQueries)
	report := evalrag.BatchEvalReport{
		Title:     "EAIS 5-Step Release Verification",
		Summary:   summary,
		Documents: entries,
		Queries:   allQueries,
	}
	if err := writeHTMLReportFile(*outHTML, report); err != nil {
		fmt.Fprintln(stderr, "verify-release: lỗi ghi HTML:", err)
		return 1
	}
	if strings.TrimSpace(*outJSON) != "" {
		raw, err := json.MarshalIndent(releaseReportPayload{
			ReadyForProd: readyAll,
			Summary:      summary,
			Verdicts:     verdicts,
			Certificates: certs,
		}, "", "  ")
		if err != nil {
			fmt.Fprintln(stderr, "verify-release: lỗi tạo JSON:", err)
			return 1
		}
		if err := os.WriteFile(*outJSON, raw, 0o600); err != nil {
			fmt.Fprintln(stderr, "verify-release: lỗi ghi JSON:", err)
			return 1
		}
	}

	fmt.Fprintf(stdout, "VERIFY RELEASE: ready=%v docs=%d queries=%d certs=%d html=%s\n",
		readyAll, len(entries), len(allQueries), len(certs), *outHTML)
	if !readyAll {
		return 1
	}
	return 0
}

func loadSemanticProbes(path string) ([]evalrag.SemanticProbe, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("đọc probes %s: %w", path, err)
	}
	var probes []evalrag.SemanticProbe
	if err := json.Unmarshal(raw, &probes); err != nil {
		return nil, fmt.Errorf("parse probes %s: %w", path, err)
	}
	if len(probes) == 0 {
		return nil, fmt.Errorf("probes %s rỗng", path)
	}
	return probes, nil
}

func defaultSmokeProbes(doc irag.Document) []evalrag.SemanticProbe {
	q := doc.Title
	if strings.TrimSpace(q) == "" {
		q = doc.ID
	}
	return []evalrag.SemanticProbe{
		{Category: "heading", Query: q},
	}
}

func evaluateForRelease(ctx context.Context, path, tenantID, roleName string, parser *irag.TieredParser, ctxer *irag.AutoContextualizer) (evalrag.DocumentEvalEntry, irag.Document) {
	entry := evaluateSingleFile(ctx, path, parser, ctxer, 80)
	raw, err := os.ReadFile(path)
	body := ""
	if err == nil {
		if md, _, perr := parser.Parse(ctx, path, raw); perr == nil {
			body = md
		}
	}
	acl := []string{"*"}
	if strings.TrimSpace(roleName) != "" {
		acl = []string{roleName}
	}
	doc := irag.Document{
		ID:     entry.Inspect.DocumentID,
		Title:  entry.Name,
		Tenant: tenantID,
		ACL:    acl,
		Body:   body,
	}
	if ctxer != nil && doc.Body != "" {
		doc = ctxer.Enrich(ctx, doc)
	}
	return entry, doc
}

func buildReleaseGateDeps(live bool, packDir string) (evalrag.SemanticGateDeps, string, error) {
	tenantID := "release"
	if !live {
		return evalrag.SemanticGateDeps{}, tenantID, nil
	}
	embedder, err := models.NewEmbedder(models.ServiceFromEnv("EMBED"))
	if err != nil {
		return evalrag.SemanticGateDeps{}, "", fmt.Errorf("live embedder: %w", err)
	}
	var reranker irag.Reranker
	if os.Getenv("EAIS_RERANK_PROVIDER") != "" {
		rr, err := models.NewReranker(models.ServiceFromEnv("RERANK"))
		if err != nil {
			return evalrag.SemanticGateDeps{}, "", fmt.Errorf("live reranker: %w", err)
		}
		reranker = rr
	}
	answerer, err := models.NewAnswerer(models.ServiceFromEnv("ANSWER"))
	if err != nil {
		return evalrag.SemanticGateDeps{}, "", fmt.Errorf("live answerer: %w", err)
	}
	var rt *tenant.Runtime
	if strings.TrimSpace(packDir) != "" {
		loaded, err := tenant.Load(packDir)
		if err != nil {
			return evalrag.SemanticGateDeps{}, "", fmt.Errorf("load pack %s: %w", packDir, err)
		}
		rt = loaded
		tenantID = loaded.Meta.Tenant
	}
	deps := evalrag.SemanticGateDeps{
		Embedder:   embedder,
		Reranker:   reranker,
		Calibrator: irag.RelativePeakCalibrator{MinRawPeak: 0.005},
	}
	if rt != nil {
		dlp, err := validation.NewDLPGuard(rt.Meta.DLPProfile, nil)
		if err != nil {
			return evalrag.SemanticGateDeps{}, "", err
		}
		loc, _ := time.LoadLocation(rt.Meta.Timezone)
		deps.AnswerRunner = func(ctx context.Context, ix *irag.MemoryIndex, pr contracts.Principal, query string) (evalrag.AnswerVerificationResult, error) {
			t0 := time.Now()
			ask := &pipeline.Ask{
				RT: rt,
				Deps: pipeline.Deps{
					Knowledge: ix,
					Model:     answerer,
					DLP:       dlp,
					Now:       func() time.Time { return time.Now().In(loc) },
				},
			}
			out, err := ask.Handle(contracts.WithTenant(ctx, pr.TenantID), pr, contracts.AskRequest{
				ConversationID: "verify-release",
				MessageID:      "probe",
				Text:           query,
			})
			if err != nil {
				return evalrag.AnswerVerificationResult{Outcome: "SYSTEM_FAILURE", LatencyMs: time.Since(t0).Milliseconds()}, err
			}
			var viols []string
			for _, v := range out.Response.Verdict.Violations {
				viols = append(viols, v.Code)
			}
			mappedOutcome := string(out.Response.Outcome)
			if out.Response.Outcome == contracts.OutcomeResolved {
				mappedOutcome = "ANSWERED"
			}
			return evalrag.AnswerVerificationResult{
				Outcome:      mappedOutcome,
				AnswerText:   out.Response.Answer,
				S9Violations: viols,
				LatencyMs:    time.Since(t0).Milliseconds(),
			}, nil
		}
	}
	return deps, tenantID, nil
}
