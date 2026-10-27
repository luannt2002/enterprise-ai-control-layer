package ingestion

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/xuri/excelize/v2"
)

// TextExtractor trích chữ từ PDF.
type TextExtractor interface {
	PDFText(path string) (string, error)
}

// PdfToText dùng `pdftotext` (poppler). Đo 20/10/2026: thư viện Go thuần đọc sai dấu tiếng Việt
// trong PDF nhúng font TrueType, pdftotext đọc đúng (ADR-0001 D4).
type PdfToText struct{}

// PDFText trả chữ của cả tệp, giữ bố cục dòng.
func (PdfToText) PDFText(path string) (string, error) {
	out, err := exec.Command("pdftotext", "-layout", "-enc", "UTF-8", path, "-").Output()
	if err != nil {
		return "", contracts.Label(contracts.Infra("pdftotext"), fmt.Errorf("pdftotext %s: %w", path, err))
	}
	return string(out), nil
}

// readRows đọc mọi bản ghi của một tệp thành bảng cột → giá trị (chuỗi).
func readRows(path string, f FileSpec, x TextExtractor) ([]map[string]string, error) {
	switch f.Format {
	case "csv":
		return readCSV(path)
	case "xlsx":
		return readXLSX(path, f.Sheet)
	case "json":
		return readJSON(path)
	case "jsonl":
		return readJSONL(path)
	case "pdf_lines":
		return readPDFLines(path, x)
	}
	return nil, fmt.Errorf("định dạng %q không hỗ trợ", f.Format)
}

// rowProblem là cột ảo mang lý do một hàng / dòng không đọc trọn được (ô thừa ngoài tiêu đề, dòng PDF sai mẫu): bộ nạp đưa bản ghi đó vào
// cách ly kèm lý do, không cắt bớt hay bỏ im lặng. Byte NUL đứng đầu nên không trùng tên cột nào của tệp.
const rowProblem = "\x00row_problem"

func table(header []string, rows [][]string) []map[string]string {
	var out []map[string]string
	for _, r := range rows {
		m := make(map[string]string, len(header))
		for i, h := range header {
			if i < len(r) {
				m[strings.TrimSpace(h)] = r[i]
			} else {
				m[strings.TrimSpace(h)] = "" // ô cuối trống: excelize/CSV cắt bớt — vẫn là một ô rỗng
			}
		}
		// ô có chữ ngoài các cột của tiêu đề: "4,1" không đặt trong ngoặc kép thành hai ô, lấy ô đầu là 4 L — cách ly, không cắt im lặng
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

func readCSV(path string) ([]map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(bytes.NewReader(b))
	r.FieldsPerRecord = -1
	recs, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 { // không cả dòng tiêu đề: tệp hỏng hay xuất dở, không phải "nguồn không có bản ghi"
		return nil, contracts.Errorf(contracts.FaultData, "tệp rỗng, không có dòng tiêu đề")
	}
	return table(recs[0], recs[1:]), nil
}

func readXLSX(path, sheet string) ([]map[string]string, error) {
	f, err := excelize.OpenFile(path)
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

func readJSON(path string) ([]map[string]string, error) {
	b, err := os.ReadFile(path)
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

func readJSONL(path string) ([]map[string]string, error) {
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

// pdfLine là một dòng bản ghi của báo cáo ngày: "<n>. <chữ>".
var pdfLine = regexp.MustCompile(`^\s*(\d+)\.\s+(.+?)\s*$`)

// readPDFLines trả mỗi dòng bản ghi thành {record_id: n, text: chữ}. Dòng không rỗng khác mẫu (trừ dòng tiêu đề đứng đầu) thành bản ghi
// mang rowProblem, khoá "L<thứ tự dòng>" như unit_key của hợp đồng 0a (§2.4) — trước đây bị bỏ im lặng ("máy 03 thêm 500 L" thiếu số thứ tự).
func readPDFLines(path string, x TextExtractor) ([]map[string]string, error) {
	txt, err := x.PDFText(path)
	if err != nil {
		return nil, err
	}
	var out []map[string]string
	started := false // đã qua dòng không rỗng đầu tiên: dòng đó là tiêu đề "Báo cáo ngày …" khi nó không phải dòng bản ghi
	for i, l := range strings.Split(txt, "\n") {
		text := strings.TrimSpace(l)
		if text == "" {
			continue
		}
		if m := pdfLine.FindStringSubmatch(l); m != nil {
			out = append(out, map[string]string{"record_id": m[1], "text": m[2]})
		} else if started {
			out = append(out, map[string]string{"record_id": "L" + strconv.Itoa(i+1), "text": text,
				rowProblem: fmt.Sprintf("dòng %q không theo mẫu \"<n>. <chữ>\" của báo cáo ngày", text)})
		}
		started = true
	}
	if !started { // PDF scan chưa có lớp chữ, hay tệp hỏng: không phải "báo cáo không có dòng nào"
		return nil, contracts.Errorf(contracts.FaultData, "PDF không có chữ nào (bản scan chưa có lớp chữ?)")
	}
	return out, nil
}
