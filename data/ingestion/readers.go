package ingestion

import (
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/xuri/excelize/v2"
)

const DefaultMaxFileBytes int64 = 50 * 1024 * 1024

type FormatReader func(ctx context.Context, path string, f FileSpec, x TextExtractor) ([]map[string]string, error)

type ReaderRegistry struct {
	mu      sync.RWMutex
	readers map[string]FormatReader
}

func NewReaderRegistry() *ReaderRegistry {
	return &ReaderRegistry{readers: map[string]FormatReader{}}
}

func (reg *ReaderRegistry) Register(format string, r FormatReader) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	reg.readers[strings.TrimSpace(strings.ToLower(format))] = r
}

func (reg *ReaderRegistry) Has(format string) bool {
	reg.mu.RLock()
	defer reg.mu.RUnlock()
	_, ok := reg.readers[strings.TrimSpace(strings.ToLower(format))]
	return ok
}

func (reg *ReaderRegistry) Read(ctx context.Context, path string, f FileSpec, x TextExtractor) ([]map[string]string, error) {
	reg.mu.RLock()
	r, ok := reg.readers[strings.TrimSpace(strings.ToLower(f.Format))]
	reg.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("định dạng %q không hỗ trợ", f.Format)
	}
	return r(ctx, path, f, x)
}

var DefaultReaderRegistry = newDefaultReaderRegistry()

func newDefaultReaderRegistry() *ReaderRegistry {
	reg := NewReaderRegistry()
	reg.Register("csv", func(_ context.Context, path string, f FileSpec, _ TextExtractor) ([]map[string]string, error) {
		return readCSV(path, f.MaxBytes)
	})
	reg.Register("xlsx", func(_ context.Context, path string, f FileSpec, _ TextExtractor) ([]map[string]string, error) {
		return readXLSX(path, f.Sheet, f.MaxBytes)
	})
	reg.Register("json", func(_ context.Context, path string, f FileSpec, _ TextExtractor) ([]map[string]string, error) {
		return readJSON(path, f.MaxBytes)
	})
	reg.Register("jsonl", func(_ context.Context, path string, f FileSpec, _ TextExtractor) ([]map[string]string, error) {
		return readJSONL(path, f.MaxBytes)
	})
	reg.Register("pdf_lines", func(ctx context.Context, path string, f FileSpec, x TextExtractor) ([]map[string]string, error) {
		return readPDFLines(ctx, path, f, x)
	})
	return reg
}

func effectiveMaxBytes(maxBytes int64) int64 {
	if maxBytes > 0 {
		return maxBytes
	}
	return DefaultMaxFileBytes
}

func checkFileSize(path string, maxBytes int64) error {
	limit := effectiveMaxBytes(maxBytes)
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() > limit {
		return contracts.Errorf(contracts.FaultData, fmt.Sprintf("tệp vượt quá giới hạn dung lượng (%d > %d bytes)", info.Size(), limit))
	}
	return nil
}

func readFileBounded(path string, maxBytes int64) ([]byte, error) {
	limit := effectiveMaxBytes(maxBytes)
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	b, err := io.ReadAll(io.LimitReader(fh, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, contracts.Errorf(contracts.FaultData, fmt.Sprintf("tệp vượt quá giới hạn dung lượng (%d bytes)", limit))
	}
	return b, nil
}

const rowProblem = "\x00row_problem"

func table(header []string, rows [][]string) []map[string]string {
	out := make([]map[string]string, 0, len(rows))
	for _, r := range rows {
		m := make(map[string]string, len(header))
		for i, h := range header {
			key := strings.TrimSpace(h)
			if i < len(r) {
				m[key] = r[i]
			} else {
				m[key] = ""
			}
		}
		var extra []string
		for _, x := range r[min(len(r), len(header)):] {
			if strings.TrimSpace(x) != "" {
				extra = append(extra, x)
			}
		}
		if len(extra) > 0 {
			m[rowProblem] = fmt.Sprintf("hàng có %d ô, tiêu đề có %d cột: ô thừa %q", len(r), len(header), extra)
		}
		out = append(out, m)
	}
	return out
}

func readCSV(path string, maxBytes int64) ([]map[string]string, error) {
	b, err := readFileBounded(path, maxBytes)
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(bytes.NewReader(b))
	r.FieldsPerRecord = -1
	recs, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 {
		return nil, contracts.Errorf(contracts.FaultData, "tệp rỗng, không có dòng tiêu đề")
	}
	return table(recs[0], recs[1:]), nil
}

func fillVerticalMerges(f *excelize.File, sheet string, rows [][]string) {
	merges, err := f.GetMergeCells(sheet)
	if err != nil || len(merges) == 0 {
		return
	}
	for _, mc := range merges {
		val := strings.TrimSpace(mc.GetCellValue())
		if val == "" {
			continue
		}
		sc, sr, err1 := excelize.CellNameToCoordinates(mc.GetStartAxis())
		ec, er, err2 := excelize.CellNameToCoordinates(mc.GetEndAxis())
		if err1 != nil || err2 != nil || er <= sr {
			continue
		}
		for rIdx := sr - 1; rIdx <= er-1 && rIdx < len(rows); rIdx++ {
			for cIdx := sc - 1; cIdx <= ec-1; cIdx++ {
				for len(rows[rIdx]) <= cIdx {
					rows[rIdx] = append(rows[rIdx], "")
				}
				if strings.TrimSpace(rows[rIdx][cIdx]) == "" {
					rows[rIdx][cIdx] = val
				}
			}
		}
	}
}

func readXLSX(path, sheet string, maxBytes int64) ([]map[string]string, error) {
	if err := checkFileSize(path, maxBytes); err != nil {
		return nil, err
	}
	limit := maxBytes
	if limit <= 0 {
		limit = DefaultMaxFileBytes
	}
	unzipLimit := limit * 4
	f, err := excelize.OpenFile(path, excelize.Options{
		UnzipSizeLimit:    unzipLimit,
		UnzipXMLSizeLimit: unzipLimit,
	})
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, contracts.Errorf(contracts.FaultData, "trang "+sheet+" rỗng, không có dòng tiêu đề")
	}
	fillVerticalMerges(f, sheet, rows)
	return table(rows[0], rows[1:]), nil
}

func stringify(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		return strconv.FormatBool(t)
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

func objects(raw []map[string]any) []map[string]string {
	out := make([]map[string]string, 0, len(raw))
	for _, o := range raw {
		m := make(map[string]string, len(o))
		for k, v := range o {
			m[k] = stringify(v)
		}
		out = append(out, m)
	}
	return out
}

func readJSON(path string, maxBytes int64) ([]map[string]string, error) {
	b, err := readFileBounded(path, maxBytes)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var raw []map[string]any
	if err := dec.Decode(&raw); err != nil {
		return nil, err
	}
	return objects(raw), nil
}

func readJSONL(path string, maxBytes int64) ([]map[string]string, error) {
	if err := checkFileSize(path, maxBytes); err != nil {
		return nil, err
	}
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	var raw []map[string]any
	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		dec := json.NewDecoder(strings.NewReader(line))
		dec.UseNumber()
		var o map[string]any
		if err := dec.Decode(&o); err != nil {
			return nil, fmt.Errorf("dòng %d: %w", n, err)
		}
		raw = append(raw, o)
	}
	return objects(raw), sc.Err()
}
