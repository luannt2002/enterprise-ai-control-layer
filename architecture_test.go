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
		"intelligence/rag/",
		"data/sourceoftruth/",
	}
	forbidden := []string{
		"github.com/jackc/pgx",
		"database/sql",
		"github.com/xuri/excelize",
		"archive/zip",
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

func TestImplementedRoutesMatchRouteExecutors(t *testing.T) {
	contractsRoutes := extractIdentSlice(t, "core/contracts/route.go", "implementedRoutes")
	executorRoutes := extractMapSelectorKeys(t, "core/pipeline/route_executors.go", "routeExecutors")
	if len(contractsRoutes) == 0 || len(executorRoutes) == 0 {
		t.Fatalf("failed to extract routes: contracts=%v executors=%v", contractsRoutes, executorRoutes)
	}
	for r := range contractsRoutes {
		if !executorRoutes[r] {
			t.Errorf("implemented route %s in core/contracts/route.go has no entry in core/pipeline/route_executors.go", r)
		}
	}
	for r := range executorRoutes {
		if !contractsRoutes[r] {
			t.Errorf("executor route %s in core/pipeline/route_executors.go is missing from implementedRoutes in core/contracts/route.go", r)
		}
	}
}

func extractIdentSlice(t *testing.T, path, varName string) map[string]bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	out := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		vs, ok := n.(*ast.ValueSpec)
		if !ok || len(vs.Names) == 0 || vs.Names[0].Name != varName || len(vs.Values) == 0 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, elt := range cl.Elts {
			if id, ok := elt.(*ast.Ident); ok {
				out[id.Name] = true
			}
		}
		return false
	})
	return out
}

func extractMapSelectorKeys(t *testing.T, path, varName string) map[string]bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	out := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		vs, ok := n.(*ast.ValueSpec)
		if !ok || len(vs.Names) == 0 || vs.Names[0].Name != varName || len(vs.Values) == 0 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, elt := range cl.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if sel, ok := kv.Key.(*ast.SelectorExpr); ok {
				out[sel.Sel.Name] = true
			}
		}
		return false
	})
	return out
}

func TestNoDomainEnvOrModeBranching(t *testing.T) {
	noEnvPrefixes := []string{
		"core/",
		"data/",
		"intelligence/intent/",
		"intelligence/router/",
		"intelligence/rag/",
		"reliability/",
		"execution/",
	}
	noModePrefixes := append(append([]string{}, noEnvPrefixes...), "intelligence/models/")
	for _, path := range sharedGoFiles(t) {
		checkEnv := false
		for _, pfx := range noEnvPrefixes {
			if strings.HasPrefix(path, pfx) {
				checkEnv = true
				break
			}
		}
		checkMode := checkEnv
		if !checkMode {
			for _, pfx := range noModePrefixes {
				if strings.HasPrefix(path, pfx) {
					checkMode = true
					break
				}
			}
		}
		if !checkMode {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if checkEnv {
				if call, ok := n.(*ast.CallExpr); ok {
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
						if id, ok := sel.X.(*ast.Ident); ok && id.Name == "os" && (sel.Sel.Name == "Getenv" || sel.Sel.Name == "LookupEnv") {
							t.Errorf("%s:%d calls os.%s in domain package — inject config from cmd/ instead", path, fset.Position(call.Pos()).Line, sel.Sel.Name)
						}
					}
				}
			}
			if bin, ok := n.(*ast.BinaryExpr); ok && (bin.Op == token.EQL || bin.Op == token.NEQ) {
				for _, side := range []ast.Expr{bin.X, bin.Y} {
					if lit, ok := side.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if v, err := strconv.Unquote(lit.Value); err == nil && (v == "dev" || v == "prod") {
							t.Errorf("%s:%d branches on runtime mode %q in domain package — violates Dev/Prod Parity", path, fset.Position(bin.Pos()).Line, v)
						}
					}
				}
			}
			return true
		})
	}
}

func TestKnowledgeQueryAlwaysSetsEpochSignature(t *testing.T) {
	for _, path := range sharedGoFiles(t) {
		if !strings.HasPrefix(path, "core/pipeline/") && !strings.HasPrefix(path, "cmd/eais/") {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			sel, ok := cl.Type.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "KnowledgeQuery" {
				return true
			}
			hasEpoch := false
			for _, elt := range cl.Elts {
				if kv, ok := elt.(*ast.KeyValueExpr); ok {
					if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "EpochSignature" {
						hasEpoch = true
						break
					}
				}
			}
			if !hasEpoch {
				t.Errorf("%s:%d constructs KnowledgeQuery without EpochSignature — risk of stale pack cache", path, fset.Position(cl.Pos()).Line)
			}
			return true
		})
	}
}
