package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/xuri/excelize/v2"
	"go.yaml.in/yaml/v3"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	sysEAIS   = "eais"
	sysB1     = "b1"
	sysB2Plus = "b2plus"
	sysB2     = "b2"
	sysB2PP   = "b2pp"

	sysB2Oracle = "b2oracle"
)

var sysLabel = map[string]string{sysEAIS: "EAIS", sysB1: "B1", sysB2Plus: "B2+", sysB2: "B2", sysB2PP: "B2″", sysB2Oracle: "B2-oracle"}

var gateSystems = []string{sysB2Plus, sysB1}

func parseSystems(s string) ([]string, error) {
	out := []string{sysEAIS}
	seen := map[string]bool{sysEAIS: true}
	for _, x := range strings.Split(s, ",") {
		x = strings.TrimSpace(x)
		if x == "" || seen[x] {
			continue
		}
		if _, ok := sysLabel[x]; !ok {
			return nil, fmt.Errorf("hệ %q không có; dùng: %s, %s, %s, %s, %s", x, sysB2Plus, sysB1, sysB2, sysB2PP, sysB2Oracle)
		}
		seen[x] = true
		out = append(out, x)
	}
	return out, nil
}

func todayLine(ref time.Time) string {
	return fmt.Sprintf("Hôm nay là ngày %s (giờ Việt Nam).", ref.Format("02/01/2006"))
}

func entityInfo(byID map[string]entityresolution.Entity, id string) string {
	e, ok := byID[id]
	if !ok {
		return id
	}
	var parts []string
	if p, ok := byID[e.Parent]; ok {
		parts = append(parts, fmt.Sprintf("dự án %s (%s%s)", p.Name, p.ID, aliasList(p.Aliases, "; ")))
	} else if e.Parent != "" {
		parts = append(parts, "dự án "+e.Parent)
	}
	var manual, codes []string
	for _, a := range e.Aliases {
		if a.Source == "" || a.Source == "manual" || a.Source == "master" {
			manual = append(manual, a.Text)
		} else {
			codes = append(codes, a.Source+" "+a.Text)
		}
	}
	sort.Strings(codes)
	if len(manual) > 0 {
		parts = append(parts, "bí danh: "+strings.Join(manual, ", "))
	}
	if len(codes) > 0 {
		parts = append(parts, "mã theo nguồn: "+strings.Join(codes, ", "))
	}
	name := e.Name
	if name == "" {
		name = e.ID
	}
	if len(parts) == 0 {
		return fmt.Sprintf("%s (%s)", name, e.ID)
	}
	return fmt.Sprintf("%s (%s; %s)", name, e.ID, strings.Join(parts, "; "))
}

func aliasList(as []entityresolution.Alias, sep string) string {
	var xs []string
	for _, a := range as {
		xs = append(xs, a.Text)
	}
	if len(xs) == 0 {
		return ""
	}
	return sep + "bí danh: " + strings.Join(xs, ", ")
}

func paragraphPlus(rt *tenant.Runtime, byID map[string]entityresolution.Entity, o ingestion.Observation) string {
	label := o.Metric
	if d, ok := rt.Metrics.Metric(o.Metric); ok && d.Label != "" {
		label = d.Label
	}
	return fmt.Sprintf("Ngày %s, %s: %s %s (%s).", o.On.Format("2006-01-02"), entityInfo(byID, o.Entity), label, o.Raw, rt.Metrics.SourceLabel(o.Metric, o.Source))
}

func domainRules(packDir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(packDir, "metrics.yaml"))
	if err != nil {
		return "", err
	}
	var f struct {
		Metrics []struct {
			ID        string `yaml:"id"`
			Label     string `yaml:"label"`
			Unit      string `yaml:"unit"`
			Tolerance string `yaml:"tolerance"`
			Sources   []struct {
				Type      string `yaml:"type"`
				Authority int    `yaml:"authority"`
				Label     string `yaml:"label"`
			} `yaml:"sources"`
		} `yaml:"metrics"`
	}
	if err := yaml.Unmarshal(b, &f); err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.WriteString("Luật nghiệp vụ của doanh nghiệp này:\n")
	sb.WriteString("- Mỗi chỉ số dưới đây là một thứ khác nhau; chỉ so các nguồn của CÙNG một chỉ số. Chênh lệch giữa hai chỉ số không phải xung đột nguồn.\n")
	for _, m := range f.Metrics {
		byRank := map[int][]string{}
		var ranks []int
		for _, s := range m.Sources {
			if _, ok := byRank[s.Authority]; !ok {
				ranks = append(ranks, s.Authority)
			}
			byRank[s.Authority] = append(byRank[s.Authority], s.Label)
		}
		sort.Ints(ranks)
		var order []string
		for _, r := range ranks {
			order = append(order, fmt.Sprintf("%s (hạng %d)", strings.Join(byRank[r], ", "), r))
		}
		fmt.Fprintf(&sb, "- %s (đơn vị %s): nguồn theo thẩm quyền, hạng nhỏ mạnh hơn: %s.", m.Label, m.Unit, strings.Join(order, "; "))
		if m.Tolerance != "" {
			fmt.Fprintf(&sb, " Dung sai %s %s: nguồn hạng thấp lệch nguồn hạng cao hơn quá dung sai thì vẫn dùng số của nguồn hạng cao nhất và nêu xung đột; hai nguồn cùng hạng lệch quá dung sai thì không chọn số nào, cần người duyệt.", m.Tolerance, m.Unit)
		}
		sb.WriteString("\n")
	}
	return strings.TrimRight(sb.String(), "\n"), nil
}

type rawRow struct {
	ID   string
	On   time.Time
	Text string
}

type rawSpec struct {
	path, format, sheet, dateField string
}

var rawSpecs = []rawSpec{
	{"warehouse.csv", "csv", "", "issue_date"},
	{"warehouse.json", "json", "", "issue_date"},
	{"warehouse.xlsx", "xlsx", "PhieuXuat", "issue_date"},
	{"excel_summary.xlsx", "xlsx", "TongHop", "date"},
	{"erp.json", "json", "", "posting_date"},
	{"sensor.csv", "csv", "", "date"},
	{"invoices.csv", "csv", "", "date"},
	{"messages.jsonl", "jsonl", "", "sent_at"},
}

func readRawRows(dir string, loc *time.Location, pdf ingestion.TextExtractor) ([]rawRow, error) {
	var out []rawRow
	for _, s := range rawSpecs {
		p := filepath.Join(dir, s.path)
		if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
			continue
		}
		recs, err := readTable(p, s)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.path, err)
		}
		for i, r := range recs {
			out = append(out, rawRow{ID: fmt.Sprintf("%s#%d", s.path, i+1), On: rawDate(r.fields[s.dateField], loc), Text: s.path + " | " + r.text})
		}
	}
	reports, _ := filepath.Glob(filepath.Join(dir, "reports", "*.pdf"))
	sort.Strings(reports)
	for _, p := range reports {
		txt, err := pdf.PDFText(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		day := strings.TrimSuffix(filepath.Base(p), ".pdf")
		rel := "reports/" + filepath.Base(p)
		out = append(out, rawRow{ID: rel, On: rawDate(day, loc), Text: rel + " | " + strings.Join(strings.Fields(txt), " ")})
	}
	return out, nil
}

type rawRecord struct {
	fields map[string]string
	text   string
}

func readTable(path string, s rawSpec) ([]rawRecord, error) {
	switch s.format {
	case "csv":
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r := csv.NewReader(f)
		r.FieldsPerRecord = -1
		rows, err := r.ReadAll()
		if err != nil {
			return nil, err
		}
		return tableRecords(rows), nil
	case "xlsx":
		f, err := excelize.OpenFile(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		rows, err := f.GetRows(s.sheet)
		if err != nil {
			return nil, err
		}
		return tableRecords(rows), nil
	case "json":
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var objs []map[string]any
		if err := json.Unmarshal(b, &objs); err != nil {
			return nil, err
		}
		var out []rawRecord
		for _, o := range objs {
			out = append(out, objectRecord(o))
		}
		return out, nil
	case "jsonl":
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		var out []rawRecord
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			var o map[string]any
			if err := json.Unmarshal([]byte(line), &o); err != nil {
				out = append(out, rawRecord{fields: map[string]string{}, text: line})
				continue
			}
			out = append(out, objectRecord(o))
		}
		return out, sc.Err()
	}
	return nil, fmt.Errorf("định dạng %q không hỗ trợ", s.format)
}
