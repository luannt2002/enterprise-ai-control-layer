package rag

import (
	"context"
	"encoding/csv"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"go.yaml.in/yaml/v3"
)

type Source interface {
	Load(ctx context.Context, tenant string) ([]Document, error)
}

type SourceFunc func(ctx context.Context, tenant string) ([]Document, error)

func (f SourceFunc) Load(ctx context.Context, tenant string) ([]Document, error) {
	return f(ctx, tenant)
}

type SourceSpec struct {
	Kind string `yaml:"kind"`

	Path string `yaml:"path"`

	DSNEnv string `yaml:"dsn_env"`
	Query  string `yaml:"query"`

	ACL           []string `yaml:"acl"`
	Version       int      `yaml:"version"`
	Status        string   `yaml:"status"`
	EffectiveFrom string   `yaml:"effective_from"`
	EffectiveTo   string   `yaml:"effective_to"`
	Scope         []string `yaml:"scope"`

	Headings      []HeadingRule `yaml:"tieu_de"`
	ExcludeSheets []string      `yaml:"exclude_sheets"`

	Title string `yaml:"ten"`
}

type HeadingRule struct {
	Pattern string `yaml:"mau"`
	Level   int    `yaml:"cap"`
}

func headingRules(rules []HeadingRule) ([]*regexp.Regexp, error) {
	out := make([]*regexp.Regexp, len(rules))
	for i, r := range rules {
		re, err := regexp.Compile(r.Pattern)
		if err != nil || r.Pattern == "" {
			return nil, fmt.Errorf("tieu_de #%d: mẫu %q không dùng được (%v)", i+1, r.Pattern, err)
		}
		if r.Level < 1 || r.Level > 5 {
			return nil, fmt.Errorf("tieu_de #%d: cấp %d phải trong 1..5", i+1, r.Level)
		}
		out[i] = re
	}
	return out, nil
}

func markHeadings(body string, rules []HeadingRule, res []*regexp.Regexp) string {
	if len(rules) == 0 {
		return body
	}
	lines := strings.Split(body, "\n")
	for i, l := range lines {
		t := strings.TrimSpace(l)
		for k, re := range res {
			if t != "" && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "|") && re.MatchString(t) {
				lines[i] = strings.Repeat("#", rules[k].Level+1) + " " + t
				break
			}
		}
	}
	return strings.Join(lines, "\n")
}

type SourceFactory func(spec SourceSpec, baseDir string) (Source, error)

type SourceKinds map[string]SourceFactory

func FileKinds(pdfText func(path string) (string, error)) SourceKinds {
	return SourceKinds{"markdown": markdownSource, "files": filesSource(pdfText)}
}

func LoadSourceSpecs(path string) ([]SourceSpec, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg struct {
		Sources []SourceSpec `yaml:"sources"`
	}
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(cfg.Sources) == 0 {
		return nil, fmt.Errorf("%s: không có nguồn nào", path)
	}
	return cfg.Sources, nil
}

func Collect(ctx context.Context, specs []SourceSpec, kinds SourceKinds, tenant, baseDir string) ([]Document, error) {
	var out []Document
	from := map[string]string{}
	versioned := map[string]bool{}
	acls := map[string][]string{}
	for i, spec := range specs {
		build, ok := kinds[spec.Kind]
		if !ok {
			return nil, fmt.Errorf("nguồn #%d: kind %q chưa hỗ trợ (có: %s)", i+1, spec.Kind, strings.Join(slices.Sorted(maps.Keys(kinds)), ", "))
		}
		src, err := build(spec, baseDir)
		if err != nil {
			return nil, fmt.Errorf("nguồn #%d (%s): %w", i+1, spec.Kind, err)
		}
		docs, err := src.Load(ctx, tenant)
		if err != nil {
			return nil, fmt.Errorf("nguồn #%d (%s): %w", i+1, spec.Kind, err)
		}
		where := fmt.Sprintf("nguồn #%d (%s)", i+1, spec.Kind)
		for _, d := range docs {
			if err := validDoc(d); err != nil {
				return nil, fmt.Errorf("%s: tài liệu %s: %w", where, d.ID, err)
			}
			key := fmt.Sprintf("%s@%d", d.ID, d.Version)
			if prev, dup := from[key]; dup {
				return nil, fmt.Errorf("%s và %s cùng có tài liệu %s bản %d", prev, where, d.ID, d.Version)
			}
			from[key] = where
			if legacy, ok := versioned[d.ID]; ok && legacy != (d.Version == 0) {
				return nil, fmt.Errorf("%s: tài liệu %s vừa có bản không phiên bản vừa có bản khai phiên bản", where, d.ID)
			}
			versioned[d.ID] = d.Version == 0
			acl := slices.Sorted(slices.Values(d.ACL))
			if prev, ok := acls[d.ID]; ok && !slices.Equal(prev, acl) {
				return nil, fmt.Errorf("%s: các bản của tài liệu %s khai quyền khác nhau (%v và %v) — mọi bản của một mã dùng chung quyền", where, d.ID, prev, acl)
			}
			acls[d.ID] = acl
			d.Tenant = tenant
			out = append(out, d)
		}
	}
	qualityGate(out)
	return out, nil
}

func validDoc(d Document) error {
	if strings.TrimSpace(d.ID) == "" {
		return fmt.Errorf("thiếu mã")
	}
	if d.Version < 0 {
		return fmt.Errorf("bản %d âm", d.Version)
	}
	switch d.Status {
	case "", StatusApproved, StatusDraft, StatusNeedsReview, StatusSuperseded:
	default:
		return fmt.Errorf("trạng thái %q không hợp lệ", d.Status)
	}
	if (d.Version == 0) != (d.Status == "") {
		return fmt.Errorf("bản %d với trạng thái %q: tài liệu khai phiên bản phải có trạng thái và ngược lại", d.Version, d.Status)
	}
	for _, s := range []string{d.EffectiveFrom, d.EffectiveTo} {
		if s != "" && !validDate(s) {
			return fmt.Errorf("ngày %q phải có dạng %s", s, dateLayout)
		}
	}
	if d.EffectiveFrom != "" && d.EffectiveTo != "" && d.EffectiveTo <= d.EffectiveFrom {
		return fmt.Errorf("hết hiệu lực (%s) không sau ngày bắt đầu (%s)", d.EffectiveTo, d.EffectiveFrom)
	}
	return nil
}

func markdownSource(spec SourceSpec, baseDir string) (Source, error) {
	if spec.Path == "" {
		return nil, fmt.Errorf("thiếu path")
	}
	if spec.hasDefaults() || spec.DSNEnv != "" || spec.Query != "" {
		return nil, fmt.Errorf("kind markdown lấy quyền / phiên bản từ acl.json và phần đầu tệp — bỏ các trường khác path")
	}
	dir := resolve(baseDir, spec.Path)
	res, err := headingRules(spec.Headings)
	if err != nil {
		return nil, err
	}

	return SourceFunc(func(_ context.Context, tenant string) ([]Document, error) {
		docs, err := loadMarkdown(dir, tenant)
		for i := range docs {
			docs[i].Body = markHeadings(docs[i].Body, spec.Headings, res)
		}
		return docs, err
	}), nil
}

func filesSource(pdfText func(string) (string, error)) SourceFactory {
	readText := func(p string) (string, error) {
		b, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		if err := RejectBinaryText(b, strings.ToLower(filepath.Ext(p))); err != nil {
			return "", err
		}
		return string(b), nil
	}
	readers := map[string]func(string) (string, error){
		".md":   readText,
		".txt":  readText,
		".csv":  csvAsTable,
		".docx": ingestion.ParseDOCXFile,
	}
	if pdfText != nil {
		readers[".pdf"] = pdfText
	}
	return func(spec SourceSpec, baseDir string) (Source, error) {
		if spec.Path == "" || len(spec.ACL) == 0 {
			return nil, fmt.Errorf("kind files cần path (mẫu glob) và acl (vai được đọc)")
		}
		res, err := headingRules(spec.Headings)
		if err != nil {
			return nil, err
		}
		pattern := spec.Path
		if !filepath.IsAbs(pattern) {
			pattern = filepath.Join(globEscape.Replace(baseDir), pattern)
		}
		localReaders := maps.Clone(readers)
		localReaders[".xlsx"] = func(p string) (string, error) {
			return ingestion.ParseXLSXFile(p, spec.ExcludeSheets)
		}
		return SourceFunc(func(_ context.Context, tenant string) ([]Document, error) {
			paths, err := filepath.Glob(pattern)
			if err != nil {
				return nil, err
			}
			if len(paths) == 0 {
				return nil, fmt.Errorf("mẫu %s không khớp tệp nào", spec.Path)
			}
			if spec.Title != "" && len(paths) != 1 {
				return nil, fmt.Errorf("ten khai cho một tài liệu mà mẫu %s khớp %d tệp", spec.Path, len(paths))
			}
			slices.Sort(paths)
			out := make([]Document, 0, len(paths))
			for _, p := range paths {
				ext := strings.ToLower(filepath.Ext(p))
				read, ok := localReaders[ext]
				if !ok {
					return nil, fmt.Errorf("%s: đuôi tệp chưa hỗ trợ (có: %s)", p, strings.Join(slices.Sorted(maps.Keys(localReaders)), ", "))
				}
				text, err := read(p)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", p, err)
				}
				var dropped []string
				if ext == ".pdf" {
					text, dropped = pdfClean(text, res)
				}

				d, fm, err := parseDocText(p, text, tenant, ext == ".md" || ext == ".docx" || ext == ".xlsx", spec.Title == "" || ext == ".md" || ext == ".csv" || ext == ".xlsx")
				if err != nil {
					return nil, err
				}
				if spec.Title != "" {
					d.Title = spec.Title
				}
				d.Dropped = dropped
				if !fm {
					d.Version, d.Status, d.EffectiveFrom, d.EffectiveTo, d.Scope = spec.Version, spec.Status, spec.EffectiveFrom, spec.EffectiveTo, spec.Scope
				}
				if ext != ".csv" && ext != ".xlsx" {
					d.Body = markHeadings(d.Body, spec.Headings, res)
				}
				d.ACL = spec.ACL
				out = append(out, d)
			}
			return out, nil
		}), nil
	}
}

var csvCellReplacer = strings.NewReplacer("|", "\\|", "\n", " ", "\r", " ")

func csvAsTable(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord, r.LazyQuotes = -1, true
	rows, err := r.ReadAll()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("# " + strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)) + "\n")
	width := 0
	for _, row := range rows {
		width = max(width, len(row))
	}
	if len(rows) > 0 && len(rows[0]) > 0 {
		rows[0][0] = strings.TrimPrefix(rows[0][0], "\ufeff")
	}
	for i, row := range rows {
		if i > 0 && !slices.ContainsFunc(row, func(c string) bool { return strings.Trim(c, " \t:-") != "" }) {
			continue
		}
		cells := make([]string, width)
		for j := range cells {
			if j < len(row) {
				cells[j] = strings.TrimSpace(csvCellReplacer.Replace(row[j]))
			}
		}
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
		if i == 0 {
			b.WriteString(strings.Repeat("|---", width) + "|\n")
		}
	}
	return b.String(), nil
}

func (s SourceSpec) hasDefaults() bool {
	return len(s.ACL) > 0 || s.Version != 0 || s.Status != "" || s.EffectiveFrom != "" || s.EffectiveTo != "" || len(s.Scope) > 0 || s.Title != ""
}

var globEscape = strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`)

func resolve(baseDir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(baseDir, p)
}
