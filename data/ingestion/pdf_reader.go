package ingestion

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const (
	DefaultPDFTimeout = 30 * time.Second
	maxPDFOutputBytes = 32 << 20
)

type TextExtractor interface {
	PDFText(path string) (string, error)
}

type ContextTextExtractor interface {
	PDFTextContext(ctx context.Context, path string) (string, error)
}

type PdfToText struct {
	Timeout time.Duration
}

func (p PdfToText) PDFTextContext(ctx context.Context, path string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	timeout := p.Timeout
	if timeout <= 0 {
		timeout = DefaultPDFTimeout
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(cctx, "pdftotext", "-layout", "-enc", "UTF-8", "--", path, "-")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", contracts.Label(contracts.Infra("pdftotext"), fmt.Errorf("pdftotext %s: %w", path, err))
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return "", contracts.Label(contracts.Infra("pdftotext"), fmt.Errorf("pdftotext %s: %w", path, err))
	}
	out, readErr := io.ReadAll(io.LimitReader(stdout, maxPDFOutputBytes+1))
	waitErr := cmd.Wait()
	if readErr != nil {
		return "", contracts.Label(contracts.Infra("pdftotext"), fmt.Errorf("pdftotext %s: %w", path, readErr))
	}
	if int64(len(out)) > maxPDFOutputBytes {
		return "", contracts.Errorf(contracts.FaultData, fmt.Sprintf("pdftotext %s vượt giới hạn dung lượng đầu ra", path))
	}
	if waitErr != nil {
		return "", contracts.Label(contracts.Infra("pdftotext"), fmt.Errorf("pdftotext %s: %w (%s)", path, waitErr, strings.TrimSpace(stderr.String())))
	}
	return string(out), nil
}

func (p PdfToText) PDFText(path string) (string, error) {
	return p.PDFTextContext(context.Background(), path)
}

var pdfLine = regexp.MustCompile(`^\s*(\d+)\.\s+(.+?)\s*$`)

func readPDFLines(ctx context.Context, path string, f FileSpec, x TextExtractor) ([]map[string]string, error) {
	if x == nil {
		return nil, contracts.Errorf(contracts.FaultCode, "thiếu TextExtractor cho nguồn pdf_lines")
	}
	if err := checkFileSize(path, f.MaxBytes); err != nil {
		return nil, err
	}
	var (
		txt string
		err error
	)
	if cx, ok := x.(ContextTextExtractor); ok {
		txt, err = cx.PDFTextContext(ctx, path)
	} else {
		txt, err = x.PDFText(path)
	}
	if err != nil {
		return nil, err
	}
	re := pdfLine
	if f.LinePattern != "" {
		compiled, err := regexp.Compile(f.LinePattern)
		if err != nil {
			return nil, contracts.Errorf(contracts.FaultData, fmt.Sprintf("line_pattern không hợp lệ: %v", err))
		}
		re = compiled
	}
	headerBudget := f.HeaderLines
	if headerBudget <= 0 {
		headerBudget = 1
	}
	var out []map[string]string
	nonEmptySeen := 0
	for i, l := range strings.Split(txt, "\n") {
		text := strings.TrimSpace(l)
		if text == "" {
			continue
		}
		nonEmptySeen++
		if m := re.FindStringSubmatch(l); len(m) >= 3 {
			out = append(out, map[string]string{"record_id": m[1], "text": m[2]})
			headerBudget = 0
		} else if headerBudget > 0 {
			headerBudget--
		} else {
			out = append(out, map[string]string{
				"record_id": "L" + strconv.Itoa(i+1),
				"text":      text,
				rowProblem:  fmt.Sprintf("dòng %q không theo mẫu \"<n>. <chữ>\" của báo cáo ngày", text),
			})
		}
	}
	if nonEmptySeen == 0 {
		return nil, contracts.Errorf(contracts.FaultData, "PDF không có chữ nào (bản scan chưa có lớp chữ?)")
	}
	return out, nil
}
