package eais_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var tenantRoots = map[string]bool{"tenants": true, "examples": true, "case-studies": true}

func sharedGoFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata" || tenantRoots[path] || path == "docs/sources") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			files = append(files, filepath.ToSlash(path))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("duyệt repo: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("không thấy tệp .go dùng chung nào: cổng rỗng không phải xanh")
	}
	return files
}

var tenantMarkers = []string{"abc-infra", "xyz-sports", "construction", "sports", "workgpt", "chat-commerce"}

func TestSharedCodeHasNoTenantLiterals(t *testing.T) {
	var hits []string
	for _, path := range sharedGoFiles(t) {
		hits = append(hits, tenantLiterals(t, path)...)
	}
	for _, h := range hits {
		t.Errorf("mã dùng chung mang tên tenant: %s", h)
	}
}

func tenantLiterals(t *testing.T, path string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("đọc %s: %v", path, err)
	}
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}
		for _, m := range tenantMarkers {
			if strings.Contains(strings.ToLower(s), m) {
				out = append(out, fset.Position(lit.Pos()).String()+" "+lit.Value)
			}
		}
		return true
	})
	return out
}

var domainWord = regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{M}\p{N}])(projects?|equipment|fuel|nhiên liệu|dầu|lít|khối|thiết bị|dự án|chuyến|xe|prj-\d+|ex-\d+)(?:$|[^\p{L}\p{M}\p{N}])`)

var domainWholeLiteral = []string{"máy"}

const domainAllowFile = "testdata/allowed-domain-words.tsv"

func TestSharedCodeHasNoDomainLiterals(t *testing.T) {
	allowed := readDomainAllow(t, domainAllowFile)
	for _, path := range sharedGoFiles(t) {
		for _, h := range domainLiterals(t, path) {
			if k := path + "\t" + h[1]; allowed[k] > 0 {
				allowed[k]--
				continue
			}
			t.Errorf("mã dùng chung mang từ miền: %s %s — gỡ, hoặc ghi nợ vào %s dòng:\n%s\t%s\tF-0xx\t<lý do>", h[0], h[1], domainAllowFile, path, h[1])
		}
	}
	var thua []string
	for k, n := range allowed {
		for ; n > 0; n-- {
			thua = append(thua, k)
		}
	}
	sort.Strings(thua)
	for _, k := range thua {
		t.Errorf("%s: mục thừa, không còn trong mã — xoá mục: %s", domainAllowFile, k)
	}
}

func readDomainAllow(t *testing.T, file string) map[string]int {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	fcode := regexp.MustCompile(`^F-\d{3}$`)
	out := map[string]int{}
	for i, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 4 || !fcode.MatchString(f[2]) || strings.TrimSpace(f[3]) == "" {
			t.Fatalf("%s:%d: cần '<tệp>\\t<literal>\\t<F-0xx>\\t<lý do>', gặp %q", file, i+1, line)
		}
		if v, err := strconv.Unquote(f[1]); err != nil || strconv.Quote(v) != f[1] {
			t.Fatalf("%s:%d: literal %s không ở dạng strconv.Quote", file, i+1, f[1])
		}
		out[f[0]+"\t"+f[1]]++
	}
	return out
}

func domainLiterals(t *testing.T, path string) [][2]string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("đọc %s: %v", path, err)
	}
	var out [][2]string
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}
		hit := domainWord.MatchString(s)
		for _, w := range domainWholeLiteral {
			hit = hit || strings.EqualFold(strings.TrimSpace(s), w)
		}
		if hit {
			out = append(out, [2]string{fset.Position(lit.Pos()).String(), strconv.Quote(s)})
		}
		return true
	})
	return out
}

func TestRequestTypesHaveNoTenantField(t *testing.T) {
	var hits []string
	for _, path := range sharedGoFiles(t) {
		hits = append(hits, tenantFieldsInRequests(t, path)...)
	}
	for _, h := range hits {
		t.Errorf("kiểu yêu cầu mang tenant (tenant phải đến từ Principal): %s", h)
	}
}

func tenantFieldsInRequests(t *testing.T, path string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("đọc %s: %v", path, err)
	}
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok || !strings.HasSuffix(ts.Name.Name, "Request") {
			return true
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return true
		}
		for _, field := range st.Fields.List {
			var names []string
			for _, id := range field.Names {
				names = append(names, id.Name)
			}
			typ := fmt.Sprint(field.Type)
			if len(names) == 0 {
				names = append(names, typ)
			}
			tag := ""
			if field.Tag != nil {
				tag = field.Tag.Value
			}
			for _, name := range names {
				if strings.Contains(strings.ToLower(name+" "+tag), "tenant") || strings.Contains(typ, "Principal") {
					out = append(out, fmt.Sprintf("%s %s.%s", fset.Position(field.Pos()), ts.Name.Name, name))
				}
			}
		}
		return true
	})
	return out
}

func TestProductionFileLineCeiling(t *testing.T) {
	const maxLines = 350
	for _, path := range sharedGoFiles(t) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		lines := strings.Count(string(raw), "\n")
		if len(raw) > 0 && raw[len(raw)-1] != '\n' {
			lines++
		}
		if lines > maxLines {
			t.Errorf("production file %s has %d lines (ceiling: %d) — split by SRP", path, lines, maxLines)
		}
	}
}

func TestPureDomainLayerImports(t *testing.T) {
	purePrefixes := []string{
		"core/contracts/",
		"core/decimal/",
		"core/policy/",
		"intelligence/router/",
		"data/sourceoftruth/",
	}
	forbidden := []string{
		"github.com/jackc/pgx",
		"database/sql",
		"github.com/xuri/excelize",
	}
	for _, path := range sharedGoFiles(t) {
		isPure := false
		for _, pfx := range purePrefixes {
			if strings.HasPrefix(path, pfx) {
				isPure = true
				break
			}
		}
		if !isPure {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse imports %s: %v", path, err)
		}
		for _, imp := range f.Imports {
			val, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			for _, bad := range forbidden {
				if strings.HasPrefix(val, bad) {
					t.Errorf("pure domain file %s imports forbidden infra package %q — inject via interface (DIP)", path, val)
				}
			}
		}
	}
}
