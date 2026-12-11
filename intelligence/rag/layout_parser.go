package rag

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
)

const (
	defaultLayoutParserTimeout = 30 * time.Second
	maxLayoutResponseBytes     = 16 << 20
)

type LayoutParser interface {
	ParseLayout(ctx context.Context, filename string, data []byte) (string, error)
}

type HTTPLayoutParser struct {
	Endpoint string
	APIKey   string
	Client   *http.Client
}

type layoutParseRequest struct {
	Filename      string `json:"filename"`
	ContentBase64 string `json:"content_base64"`
}

func (p *HTTPLayoutParser) ParseLayout(ctx context.Context, filename string, data []byte) (string, error) {
	if p == nil || strings.TrimSpace(p.Endpoint) == "" {
		return "", fmt.Errorf("layout_parser: missing endpoint")
	}
	if len(data) == 0 {
		return "", fmt.Errorf("layout_parser: empty input")
	}
	body, err := json.Marshal(layoutParseRequest{
		Filename:      filepath.Base(filename),
		ContentBase64: base64.StdEncoding.EncodeToString(data),
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.Endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if key := strings.TrimSpace(p.APIKey); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: defaultLayoutParserTimeout}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("layout_parser: request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxLayoutResponseBytes+1))
	if err != nil {
		return "", fmt.Errorf("layout_parser: read response: %w", err)
	}
	if len(raw) > maxLayoutResponseBytes {
		return "", fmt.Errorf("layout_parser: response exceeds %d byte limit", maxLayoutResponseBytes)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("layout_parser: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	md, err := ParseJSON(raw)
	if err != nil {
		return "", fmt.Errorf("layout_parser: invalid response payload: %w", err)
	}
	sanitized, _ := SanitizeIngestText(md)
	if sanitized == "" {
		return "", fmt.Errorf("layout_parser: empty markdown output")
	}
	return sanitized, nil
}

type TieredParser struct {
	LocalPDF      func(path string) (string, error)
	Sidecar       LayoutParser
	ExcludeSheets []string
}

func (p *TieredParser) Parse(ctx context.Context, filename string, data []byte) (string, IngestDryRunReport, error) {
	title := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	var (
		md       string
		localErr error
	)
	if strings.EqualFold(filepath.Ext(filename), ".xlsx") && len(p.ExcludeSheets) > 0 {
		md, localErr = parseXLSXBytesWithExclude(filename, data, p.ExcludeSheets)
	} else {
		md, localErr = ConvertBytesToMarkdownWithPDF(filename, data, p.LocalPDF)
	}
	if localErr == nil {
		rep := IngestDryRun(Document{ID: title, Title: title, Body: md})
		if rep.Status != IngestRed || p.Sidecar == nil {
			return md, rep, nil
		}
	}
	if p.Sidecar == nil {
		return "", IngestDryRunReport{Status: IngestRed}, localErr
	}
	sidecarMD, sidecarErr := p.Sidecar.ParseLayout(ctx, filename, data)
	if sidecarErr != nil {
		if localErr != nil {
			return "", IngestDryRunReport{Status: IngestRed}, fmt.Errorf("local failed (%v); sidecar failed (%w)", localErr, sidecarErr)
		}
		rep := IngestDryRun(Document{ID: title, Title: title, Body: md})
		return md, rep, nil
	}
	rep := IngestDryRun(Document{ID: title, Title: title, Body: sidecarMD})
	return sidecarMD, rep, nil
}

func parseXLSXBytesWithExclude(filename string, data []byte, excludeSheets []string) (string, error) {
	tmp, err := os.CreateTemp("", "eais-xlsx-*"+filepath.Ext(filename))
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	return ingestion.ParseXLSXFile(tmpPath, excludeSheets)
}
