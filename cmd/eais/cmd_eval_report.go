package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	evalrag "github.com/luannt2002/enterprise-ai-control-layer/evals/rag"
	irag "github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

var evalReportSupportedExts = map[string]bool{
	".csv": true, ".tsv": true, ".xlsx": true, ".docx": true,
	".pptx": true, ".pdf": true, ".json": true, ".jsonl": true,
	".html": true, ".htm": true, ".md": true, ".txt": true,
	".yaml": true, ".yml": true, ".xml": true,
}

func cmdEvalReport(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fsFlags := newFlags("eval-report", stderr)
	inputPath := fsFlags.String("input", "", "tệp hoặc thư mục tài liệu đầu vào (bắt buộc)")
	outHTML := fsFlags.String("out", "eval-report.html", "đường dẫn xuất báo cáo HTML tương tác")
	outJSON := fsFlags.String("json", "", "đường dẫn tùy chọn xuất báo cáo JSON cho CI")
	title := fsFlags.String("title", "EAIS 5-Stage RAG Evaluation Report", "tiêu đề báo cáo")
	maxChunks := fsFlags.Int("max-chunks", 80, "số chunk chi tiết tối đa lưu cho mỗi tài liệu")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(*inputPath) == "" || fsFlags.NArg() != 0 {
		fmt.Fprintln(stderr, "eval-report: cần -input <file-or-dir>, không có đối số thừa")
		return 2
	}

	files, err := collectEvalFiles(*inputPath)
	if err != nil {
		fmt.Fprintln(stderr, "eval-report:", err)
		return 1
	}
	if len(files) == 0 {
		fmt.Fprintln(stderr, "eval-report: không tìm thấy tài liệu hỗ trợ nào trong", *inputPath)
		return 1
	}

	ecfg, _ := LoadEnterpriseRAGConfig(os.Getenv)
	pdfReader := ingestion.PdfToText{}
	parser := BuildTieredParser(ecfg, func(p string) (string, error) {
		return pdfReader.PDFTextContext(ctx, p)
	})
	ctxer := BuildAutoContextualizer(nil)

	entries := make([]evalrag.DocumentEvalEntry, 0, len(files))
	for _, fp := range files {
		entries = append(entries, evaluateSingleFile(ctx, fp, parser, ctxer, *maxChunks))
	}

	report := evalrag.BatchEvalReport{
		Title:     *title,
		Summary:   evalrag.ComputeBatchSummary(entries, nil),
		Documents: entries,
	}

	if err := writeHTMLReportFile(*outHTML, report); err != nil {
		fmt.Fprintln(stderr, "eval-report: lỗi ghi HTML:", err)
		return 1
	}
	if strings.TrimSpace(*outJSON) != "" {
		raw, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			fmt.Fprintln(stderr, "eval-report: lỗi tạo JSON:", err)
			return 1
		}
		if err := os.WriteFile(*outJSON, raw, 0o600); err != nil {
			fmt.Fprintln(stderr, "eval-report: lỗi ghi JSON:", err)
			return 1
		}
	}

	s := report.Summary
	fmt.Fprintf(stdout, "EVAL REPORT (%d docs): GREEN=%d YELLOW=%d RED=%d | chunks=%d tiny=%d low_qual=%d flood=%d avg_cov=%.1f%%\nHTML: %s\n",
		s.TotalDocs, s.GreenDocs, s.YellowDocs, s.RedDocs, s.TotalChunks, s.TinyChunks, s.LowQualityChunks, s.FloodCellsCleaned, s.AvgCoverage*100, *outHTML)
	return 0
}

func collectEvalFiles(root string) ([]string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{root}, nil
	}
	var out []string
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && p != root {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if evalReportSupportedExts[ext] {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

func evaluateSingleFile(ctx context.Context, path string, parser *irag.TieredParser, ctxer *irag.AutoContextualizer, maxChunks int) evalrag.DocumentEvalEntry {
	name := filepath.Base(path)
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	entry := evalrag.DocumentEvalEntry{
		Name:   name,
		Format: ext,
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		entry.ParseError = err.Error()
		return entry
	}
	entry.RawBytes = len(raw)
	md, _, err := parser.Parse(ctx, name, raw)
	if err != nil {
		entry.ParseError = err.Error()
		return entry
	}
	doc := irag.Document{
		ID:     sanitizeDocStem(name),
		Title:  name,
		Tenant: "eval",
		ACL:    []string{"*"},
		Body:   md,
	}
	if ctxer != nil {
		doc = ctxer.Enrich(ctx, doc)
	}
	entry.Inspect = irag.InspectDocument(doc, maxChunks)
	return entry
}

func writeHTMLReportFile(outPath string, report evalrag.BatchEvalReport) error {
	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := evalrag.RenderHTMLReport(f, report); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
