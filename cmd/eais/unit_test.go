package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/router"
	"go.yaml.in/yaml/v3"
)

func TestBearerToken(t *testing.T) {
	for _, c := range []struct {
		h    string
		want string
		ok   bool
	}{
		{"Bearer abc", "abc", true}, {"bearer abc", "abc", true}, {"BEARER abc", "abc", true}, {"Bearer   abc  ", "abc", true},
		{"", "", false}, {"Bearer", "", false}, {"Bearer ", "", false}, {"Bearer    ", "", false}, {"Basic abc", "", false},
		{"Token abc", "", false}, {"abc", "", false}, {"Bearer a b", "", false}, {"Bearerabc", "", false},
	} {
		if got, ok := bearerToken(c.h); got != c.want || ok != c.ok {
			t.Errorf("bearerToken(%q) = %q, %v; muốn %q, %v", c.h, got, ok, c.want, c.ok)
		}
	}
}

// Địa chỉ nghe ở chế độ dev: chỉ loopback. Các dạng "mở ra mọi giao diện" và tên máy lạ đều bị từ chối.
func TestCheckListenAddr(t *testing.T) {
	for addr, ok := range map[string]bool{
		"127.0.0.1:8080": true, "127.0.0.1:0": true, "[::1]:8080": true, "localhost:8080": true, "127.1.2.3:80": true,
		":8080": false, "0.0.0.0:8080": false, "[::]:8080": false, "192.168.1.5:8080": false, "10.0.0.1:80": false,
		"example.com:80": false, "8080": false, "": false, "127.0.0.1": false,
	} {
		if err := checkListenAddr(addr); (err == nil) != ok {
			t.Errorf("checkListenAddr(%q) = %v, muốn ok=%v", addr, err, ok)
		}
	}
}

func TestLoopbackHost(t *testing.T) {
	for h, ok := range map[string]bool{
		"127.0.0.1:8080": true, "127.0.0.1": true, "localhost": true, "localhost:3000": true, "[::1]:8080": true, "[::1]": true, "::1": true,
		"evil.example": false, "evil.example:8080": false, "127.0.0.1.evil.example": false, "10.0.0.1:80": false, "": false, "0.0.0.0": false,
	} {
		if got := loopbackHost(h); got != ok {
			t.Errorf("loopbackHost(%q) = %v, muốn %v", h, got, ok)
		}
	}
}

// Token dev suy từ world.yaml thật: đúng tenant, vai, phạm vi; hai tenant có principal riêng; trùng token bị từ chối.
func TestDevPrincipalsTuWorld(t *testing.T) {
	w, err := loadWorld(repoPath("tenants/construction/win/world.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	ps, err := devPrincipals(w)
	if err != nil {
		t.Fatal(err)
	}
	dir, ok := ps["dev-abc-infra-u-director"]
	if !ok || dir.TenantID != "abc-infra" || dir.ID != "u-director" || len(dir.Roles) != 1 || dir.Roles[0] != "director" || len(dir.Attributes) != 0 {
		t.Errorf("u-director = %+v (có %v)", dir, ok)
	}
	eng := ps["dev-abc-infra-u-eng-a"]
	if eng.Roles[0] != "site_engineer" || eng.Attributes["entity_scope"] != "PRJ-A" {
		t.Errorf("u-eng-a = %+v", eng)
	}
	if b := ps["dev-def-build-u-b-director"]; b.TenantID != "def-build" {
		t.Errorf("u-b-director = %+v", b)
	}
	for tok := range ps {
		if !strings.HasPrefix(tok, devTokenPrefix) {
			t.Errorf("token %q không mang tiền tố dev", tok)
		}
	}
	var dup worldFile
	if err := yaml.Unmarshal([]byte("tenants:\n  - {id: a-b, principals: [{id: c, role: r}]}\n  - {id: a, principals: [{id: b-c, role: r}]}\n"), &dup); err != nil {
		t.Fatal(err)
	}
	if _, err := devPrincipals(dup); err == nil || !strings.Contains(err.Error(), "cùng token dev") {
		t.Errorf("hai principal cùng token phải bị từ chối, được %v", err)
	}
	if _, err := devPrincipals(worldFile{}); err == nil {
		t.Error("world không có principal nào phải là lỗi")
	}
}

// fullAccess theo policy THẬT của pack: chỉ director; không nêu tên vai nào trong mã (xem các ca tổng hợp bên dưới).
func TestFullAccessTheoPolicy(t *testing.T) {
	rt, err := tenant.Load(repoPath("tenants/construction/pack"))
	if err != nil {
		t.Fatal(err)
	}
	p := func(roles ...string) contracts.Principal {
		return contracts.Principal{ID: "u", TenantID: "t", Roles: roles}
	}
	for role, want := range map[string]bool{"director": true, "accountant": false, "project_manager": false, "site_engineer": false, "driver": false, "khong-co-trong-policy": false} {
		if got := fullAccess(rt.Policy, p(role)); got != want {
			t.Errorf("fullAccess(%s) = %v, muốn %v", role, got, want)
		}
	}
	if !fullAccess(rt.Policy, p("driver", "director")) || fullAccess(rt.Policy, p()) {
		t.Error("nhiều vai: có director thì toàn quyền; không vai thì không")
	}
	pol := func(roles map[string]router.RoleDef) router.Policy { return router.Policy{Roles: roles} }
	all := func(scope string, caps ...string) router.RoleDef {
		return router.RoleDef{Capabilities: caps, Scope: scope}
	}
	for name, c := range map[string]struct {
		pol  router.Policy
		role string
		want bool
	}{
		"mỗi vai một capability, không ai nắm hết": {pol(map[string]router.RoleDef{"a": all("all", "x"), "b": all("all", "y")}), "a", false},
		"vai nắm hết, scope all":                   {pol(map[string]router.RoleDef{"a": all("all", "x", "y"), "b": all("all", "y")}), "a", true},
		"vai nắm hết nhưng scope attribute":        {pol(map[string]router.RoleDef{"a": all("attribute", "x", "y")}), "a", false},
		"policy rỗng":                              {pol(nil), "a", false},
		"pack khác, tên vai khác":                  {pol(map[string]router.RoleDef{"owner": all("all", "read", "write")}), "owner", true},
	} {
		if got := fullAccess(c.pol, p(c.role)); got != c.want {
			t.Errorf("%s: fullAccess = %v, muốn %v", name, got, c.want)
		}
	}
}

func TestDataVersion(t *testing.T) {
	mk := func(files map[string]string) string {
		dir := t.TempDir()
		for name, body := range files {
			path := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	base := map[string]string{"a.csv": "1,2", "docs/x.md": "# x"}
	v0, err := dataVersion(mk(base))
	if err != nil || len(v0) != 64 {
		t.Fatalf("dataVersion = %q, %v", v0, err)
	}
	if v1, _ := dataVersion(mk(base)); v1 != v0 {
		t.Error("cùng nội dung ở thư mục khác phải cùng phiên bản")
	}
	for name, files := range map[string]map[string]string{
		"đổi một byte":   {"a.csv": "1,3", "docs/x.md": "# x"},
		"thêm tệp":       {"a.csv": "1,2", "docs/x.md": "# x", "b": ""},
		"đổi tên tệp":    {"a2.csv": "1,2", "docs/x.md": "# x"},
		"chuyển thư mục": {"a.csv": "1,2", "docs2/x.md": "# x"},
		"bớt tệp":        {"a.csv": "1,2"},
	} {
		if v, err := dataVersion(mk(files)); err != nil || v == v0 {
			t.Errorf("%s: phiên bản %q phải khác %q (lỗi %v)", name, v, v0, err)
		}
	}
	for name, dir := range map[string]string{"rỗng": t.TempDir(), "không có": filepath.Join(t.TempDir(), "khong-co")} {
		if _, err := dataVersion(dir); err == nil || contracts.FaultOf(err) != contracts.Infra("data_dir") {
			t.Errorf("thư mục %s: muốn lỗi nhãn infra:data_dir, được %v", name, err)
		}
	}
}

func TestLoadIDOf(t *testing.T) {
	id := loadIDOf("d", "p", "c")
	if !regexp.MustCompile(`^load-[0-9a-f]{16}$`).MatchString(id) || id != loadIDOf("d", "p", "c") {
		t.Fatalf("mã lần nạp %q sai dạng hoặc không tất định", id)
	}
	for name, other := range map[string]string{"dữ liệu": loadIDOf("d2", "p", "c"), "pack": loadIDOf("d", "p2", "c"), "mã": loadIDOf("d", "p", "c2"),
		"ranh giới": loadIDOf("dp", "", "c")} {
		if other == id {
			t.Errorf("đổi %s mà mã lần nạp không đổi", name)
		}
	}
}

func TestTenantSlug(t *testing.T) {
	for id, ok := range map[string]bool{"abc-infra": true, "e2e-a-123": true, "a": true, "a_b": true, "": false, "../x": false, "a/b": false, "A": false,
		"-a": false, "a b": false, "a\x00": false, strings.Repeat("a", 64): false} {
		if validTenantID(id) != ok {
			t.Errorf("validTenantID(%q) = %v, muốn %v", id, !ok, ok)
		}
	}
}

// CỔNG: ứng dụng này KHÔNG có đường gọi model trả tiền. Mã không-test của cmd/eais chỉ được dùng models.Extractive (và kiểu Gateway /
// Request), không chuỗi nào nhắc biến môi trường của model thật, khoá API hay điểm cuối của giao thức model (mã chỉ biết giao thức, nên cổng
// cũng chỉ so theo giao thức). Thêm đường gọi model thật vào đây là đổi luật chi tiền (docs/PROMPT-BUILD-EAIS.md §9.3): phải đi qua cổng,
// không lẻn qua một cờ. Ngoại lệ đã quyết: lớp viết lại câu hỏi (D-RAG-06), S8 sinh câu theo pack (D-RAG-08), nhúng + xếp lại của truy hồi lai
// theo pack (D-RAG-09, 30/10). Bốn hàm dựng đó CHỈ được gọi đúng dạng models.New<Vai>(models.ServiceFromEnv("<VAI>")) theo roleOf: đối
// số khác (struct ẩn danh, biến, cấu hình của vai khác, giá trị từ gói khác) hay nhắc hàm dựng ở chỗ khác (gán hàm cho biến) đều đỏ. Cấu hình
// không đổi được SAU khi dựng vì bốn hàm trả kiểu hẹp không có trường xuất — điều đó do trình biên dịch chặn (TestNewAnswerer,
// TestEmbedderRerankerKieuHep giữ kiểu hẹp), không phải cổng này. Vai khác (quyết định) vẫn bị cấm. Cổng KHÔNG soát: kết quả hàm dựng được
// đem đi đâu trong app.
func TestKhongCoDuongGoiModelThat(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("không đọc được mã của cmd/eais: %v", err)
	}
	allowed := map[string]bool{"Extractive": true, "Gateway": true, "Request": true, "NewRewriter": true, "NewAnswerer": true, "NewEmbedder": true,
		"NewReranker": true, "ServiceFromEnv": true}
	// hàm dựng → vai DUY NHẤT nó được nhận; EMBED / RERANK: truy hồi lai theo pack (D-RAG-09)
	roleOf := map[string]string{"NewRewriter": `"REWRITE"`, "NewAnswerer": `"ANSWER"`, "NewEmbedder": `"EMBED"`, "NewReranker": `"RERANK"`}
	forbiddenText := []string{"EAIS_MODEL", "_API_KEY", "/v1/messages", "/chat/completions"}
	sawExtractive := false
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		tree, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		pkg := "" // tên cục bộ của gói models trong tệp (kể cả bí danh); dot-import thì không soát được ⇒ cấm (soát độc lập 26/10)
		for _, im := range tree.Imports {
			if strings.HasSuffix(strings.Trim(im.Path.Value, `"`), "/intelligence/models") {
				pkg = "models"
				if im.Name != nil {
					pkg = im.Name.Name
				}
				if pkg == "." || pkg == "_" {
					t.Errorf("%s: import gói models bằng %q — cổng không soát được", fset.Position(im.Pos()), pkg)
				}
			}
		}
		// Lượt 1 đánh dấu cặp hợp lệ: hàm dựng của gói models gọi với ĐÚNG MỘT đối số là models.ServiceFromEnv(<vai của nó>). Lượt 2: selector
		// hàm dựng hay ServiceFromEnv nào không được đánh dấu thì đỏ.
		roleCall := map[*ast.SelectorExpr]bool{}
		ast.Inspect(tree, func(n ast.Node) bool {
			outer, ok := n.(*ast.CallExpr)
			if !ok || len(outer.Args) != 1 {
				return true
			}
			ctor, ok := outer.Fun.(*ast.SelectorExpr)
			inner, ok2 := outer.Args[0].(*ast.CallExpr)
			if !ok || !ok2 || len(inner.Args) != 1 || roleOf[ctor.Sel.Name] == "" {
				return true
			}
			if id, ok := ctor.X.(*ast.Ident); !ok || id.Name != pkg { // hàm dựng phải là của gói models, không phải hàm cùng tên ở gói khác
				return true
			}
			sel, ok := inner.Fun.(*ast.SelectorExpr)
			lit, ok2 := inner.Args[0].(*ast.BasicLit)
			if !ok || !ok2 {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == pkg && sel.Sel.Name == "ServiceFromEnv" && lit.Value == roleOf[ctor.Sel.Name] {
				roleCall[sel], roleCall[ctor] = true, true
			}
			return true
		})
		ast.Inspect(tree, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if id, ok := x.X.(*ast.Ident); ok && id.Name == pkg && (x.Sel.Name == "ServiceFromEnv" || roleOf[x.Sel.Name] != "") && !roleCall[x] {
					t.Errorf("%s: models.%s chỉ được dùng đúng dạng New<Vai>(ServiceFromEnv(\"<VAI>\")) của roleOf", fset.Position(x.Pos()), x.Sel.Name)
				}
				if id, ok := x.X.(*ast.Ident); ok && id.Name == pkg {
					if !allowed[x.Sel.Name] {
						t.Errorf("%s: models.%s — đường tới model ngoài Extractive", fset.Position(x.Pos()), x.Sel.Name)
					}
					sawExtractive = sawExtractive || x.Sel.Name == "Extractive"
				}
			case *ast.BasicLit:
				if x.Kind != token.STRING {
					return true
				}
				s, _ := strconv.Unquote(x.Value)
				for _, bad := range forbiddenText {
					if strings.Contains(strings.ToUpper(s), strings.ToUpper(bad)) {
						t.Errorf("%s: chuỗi nhắc tới model / nhà cung cấp trả tiền: %q", fset.Position(x.Pos()), bad)
					}
				}
			}
			return true
		})
	}
	if !sawExtractive {
		t.Error("cổng vô nghĩa: không thấy models.Extractive trong mã — kiểm lại cách quét")
	}
}

// CỔNG cầu chat (cmd/chatbridge): cầu ĐƯỢC gọi model (chế độ llm); cổng giữ để model, điểm cuối và khoá chỉ đến từ env. Quét mọi tệp .go
// không-test dưới cmd/chatbridge (cả gói con). Chặn:
//   - chuỗi chứa "://", chuỗi bắt đầu "//" có dấu chấm trong phần host, literal url.URL có Scheme / Host;
//   - ghi các trường cấu hình mang điểm cuối / model / khoá ngoài loadConfig, hoặc không đúng dạng get("<TÊN>", "") /
//     endpoint(get("<TÊN>", ""), …) (mặc định rỗng);
//   - chatRequest không lấy Model từ .LLMModel; chuỗi đúng bằng "model" (khoá map, m["model"]); chuỗi chứa một chữ của chatTextCam
//     (thẻ struct không tính);
//   - Header.Set / Add ngoài Content-Type: application/json và Authorization: "Bearer " + .LLMKey / .EAISToken; SetBasicAuth.
//
// KHÔNG chặn (giới hạn đã biết): chuỗi ghép từng mảnh ("https" + ":" + "//", "mo" + "del"); url.URL dựng rồi gán Scheme / Host sau;
// Header[...] hay http.Header{...} gán thẳng; giá trị lấy từ hằng / biến đặt tên (Model: tenModel); sửa thân bằng byte không chứa chữ cấm.
func TestKhongCoDuongGoiModelThatCauChat(t *testing.T) {
	var files []string
	err := filepath.WalkDir("../chatbridge", func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
			files = append(files, p)
		}
		return err
	})
	if err != nil || len(files) == 0 {
		t.Fatalf("không đọc được mã của cmd/chatbridge: %v", err)
	}
	envField := map[string]bool{"Key": true, "LLMURL": true, "LLMModel": true, "LLMKey": true, "EAISURL": true, "EAISToken": true}
	fromEnv := func(e ast.Expr) bool { // get(<chuỗi>, "") hoặc endpoint(get(<chuỗi>, ""), …)
		c, ok := e.(*ast.CallExpr)
		if ok && len(c.Args) > 0 {
			if f, ok := c.Fun.(*ast.Ident); ok && f.Name == "endpoint" {
				c, ok = c.Args[0].(*ast.CallExpr)
			}
		}
		if !ok || len(c.Args) != 2 {
			return false
		}
		f, _ := c.Fun.(*ast.Ident)
		k, _ := c.Args[0].(*ast.BasicLit)
		d, _ := c.Args[1].(*ast.BasicLit)
		return f != nil && f.Name == "get" && k != nil && k.Kind == token.STRING && d != nil && d.Value == `""`
	}
	sel := func(e ast.Expr, names ...string) bool {
		s, ok := e.(*ast.SelectorExpr)
		return ok && slices.Contains(names, s.Sel.Name)
	}
	isHeader := func(e ast.Expr) bool { // req.Header hoặc w.Header()
		if c, ok := e.(*ast.CallExpr); ok {
			e = c.Fun
		}
		return sel(e, "Header")
	}
	chatTextCam := []string{`"model"`, "EAIS_MODEL", "/v1/messages", "api-key"}
	written, models, auths := map[string]bool{}, 0, 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		tree, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range tree.Decls {
			fn := ""
			if d, ok := decl.(*ast.FuncDecl); ok {
				fn = d.Name.Name
			}
			write := func(field string, at ast.Node, val ast.Expr) {
				written[field] = true
				if fn != "loadConfig" || !fromEnv(val) {
					t.Errorf("%s: %s chỉ được ghi trong loadConfig, từ get(\"<TÊN>\", \"\") — model / điểm cuối / khoá chỉ từ env", fset.Position(at.Pos()), field)
				}
			}
			tags := map[*ast.BasicLit]bool{}
			ast.Inspect(decl, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.Field:
					tags[x.Tag] = x.Tag != nil
				case *ast.BasicLit:
					s, _ := strconv.Unquote(x.Value)
					if x.Kind != token.STRING || tags[x] {
						return true
					}
					host, _, _ := strings.Cut(strings.TrimPrefix(s, "//"), "/")
					if strings.Contains(s, "://") || (strings.HasPrefix(s, "//") && strings.Contains(host, ".")) {
						t.Errorf("%s: chuỗi dạng URL — URL chỉ được đến từ env: %q", fset.Position(x.Pos()), s)
					}
					if strings.EqualFold(s, "model") {
						t.Errorf("%s: chuỗi \"model\" — model chỉ đi qua chatRequest.Model (env)", fset.Position(x.Pos()))
					}
					for _, bad := range chatTextCam {
						if strings.Contains(strings.ToUpper(s), strings.ToUpper(bad)) {
							t.Errorf("%s: chuỗi chứa chữ cấm %q: %q", fset.Position(x.Pos()), bad, s)
						}
					}
				case *ast.KeyValueExpr:
					if k, ok := x.Key.(*ast.Ident); ok && envField[k.Name] {
						write(k.Name, x, x.Value)
					}
				case *ast.AssignStmt:
					for i, l := range x.Lhs {
						if s, ok := l.(*ast.SelectorExpr); ok && envField[s.Sel.Name] && i < len(x.Rhs) {
							write(s.Sel.Name, x, x.Rhs[i])
						}
					}
				case *ast.CompositeLit:
					if sel(x.Type, "URL") {
						for _, el := range x.Elts {
							if kv, _ := el.(*ast.KeyValueExpr); kv != nil {
								if k, _ := kv.Key.(*ast.Ident); k != nil && (k.Name == "Scheme" || k.Name == "Host") {
									t.Errorf("%s: url.URL dựng với %s — URL chỉ được đến từ env", fset.Position(x.Pos()), k.Name)
								}
							}
						}
					}
					if id, ok := x.Type.(*ast.Ident); ok && id.Name == "chatRequest" {
						models++
						fromCfg := false
						for _, el := range x.Elts {
							if kv, _ := el.(*ast.KeyValueExpr); kv != nil {
								k, _ := kv.Key.(*ast.Ident)
								fromCfg = fromCfg || (k != nil && k.Name == "Model" && sel(kv.Value, "LLMModel"))
							}
						}
						if !fromCfg {
							t.Errorf("%s: chatRequest phải lấy Model từ .LLMModel (env)", fset.Position(x.Pos()))
						}
					}
				case *ast.CallExpr:
					if sel(x.Fun, "SetBasicAuth") {
						t.Errorf("%s: SetBasicAuth — khoá chỉ đi qua Authorization: Bearer + env", fset.Position(x.Pos()))
					}
					if f, ok := x.Fun.(*ast.SelectorExpr); ok && len(x.Args) == 2 && (f.Sel.Name == "Set" || f.Sel.Name == "Add") && isHeader(f.X) {
						k, _ := x.Args[0].(*ast.BasicLit)
						v, _ := x.Args[1].(*ast.BasicLit)
						b, _ := x.Args[1].(*ast.BinaryExpr)
						var p *ast.BasicLit
						if b != nil {
							p, _ = b.X.(*ast.BasicLit)
						}
						switch {
						case k != nil && k.Value == `"Content-Type"` && v != nil && v.Value == `"application/json"`:
						case k != nil && k.Value == `"Authorization"` && p != nil && b.Op == token.ADD && p.Value == `"Bearer "` && sel(b.Y, "LLMKey", "EAISToken"):
							auths++
						default:
							t.Errorf("%s: tiêu đề HTTP chỉ được là Content-Type: application/json hoặc Authorization: \"Bearer \" + .LLMKey / .EAISToken (env)", fset.Position(x.Pos()))
						}
					}
				}
				return true
			})
		}
	}
	if len(written) != len(envField) || models == 0 || auths < 2 { // rỗng không phải xanh
		t.Errorf("cổng vô nghĩa: ghi %v / %d trường cấu hình, %d chatRequest, %d Authorization — kiểm lại cách quét", written, len(envField), models, auths)
	}
}

// Dùng sai thì thoát 2 và nói rõ, KHÔNG chạm kho (các kiểm tra tham số đứng trước việc mở kết nối).
func TestRunDungSai(t *testing.T) {
	t.Setenv("EAIS_PG_DSN", "")
	t.Setenv("EAIS_PG_ADMIN_DSN", "")
	for _, c := range []struct {
		args []string
		code int
		msg  string
	}{
		{nil, 2, "ứng dụng EAIS"},
		{[]string{"lenh-la"}, 2, "lệnh lạ"},
		{[]string{"help"}, 0, ""},
		{[]string{"serve"}, 2, "chỉ chạy được với -dev"},
		{[]string{"serve", "-dev", "-addr", "0.0.0.0:8080", "-pack", "p", "-world", "w", "-data", "d"}, 2, "không phải loopback"},
		{[]string{"serve", "-dev", "-addr", ":8080", "-pack", "p", "-world", "w", "-data", "d"}, 2, "không phải loopback"},
		{[]string{"serve", "-dev", "-addr", "127.0.0.1:0"}, 2, "cần -pack, -world và -data"},
		{[]string{"serve", "-dev", "-addr", "127.0.0.1:0", "-pack", "p", "-world", "khong-co.yaml", "-data", "d"}, 2, "world"},
		{[]string{"ingest"}, 2, "cần -pack và -data"},
		{[]string{"migrate"}, 2, "EAIS_PG_ADMIN_DSN"},
		{[]string{"trace"}, 2, "cần -tenant"},
		{[]string{"trace", "-tenant", "t"}, 2, "đúng 1 đối số"},
		{[]string{"trace", "diff", "-tenant", "t", "a"}, 2, "đúng 2 đối số"},
		{[]string{"trace", "-tenant", "../x", "id"}, 2, "không hợp lệ"},
		{[]string{"quarantine", "-tenant", "t"}, 2, "đúng 1 đối số"},
		{[]string{"trace", "-tenant", "t", "id"}, 2, "EAIS_PG_DSN"}, // hợp lệ về tham số, nhưng chưa có DSN: cấu hình sai
	} {
		var out, errb bytes.Buffer
		code := run(c.args, &out, &errb)
		if code != c.code || !strings.Contains(out.String()+errb.String(), c.msg) {
			t.Errorf("run(%v) = %d, muốn %d có %q:\n%s%s", c.args, code, c.code, c.msg, out.String(), errb.String())
		}
	}
}

// listenLoopback kiểm địa chỉ THỰC SỰ gắn: mở cổng ở mọi giao diện thì bị từ chối và cổng được trả lại; loopback thì nhận.
func TestListenLoopback(t *testing.T) {
	ln, err := listenLoopback("127.0.0.1:0")
	if err != nil {
		t.Fatalf("loopback bị từ chối: %v", err)
	}
	ln.Close()
	if ln, err := listenLoopback("0.0.0.0:0"); err == nil || !strings.Contains(err.Error(), "không phải loopback") {
		if ln != nil {
			ln.Close()
		}
		t.Fatalf("0.0.0.0:0 phải bị từ chối, được %v", err)
	}
}
