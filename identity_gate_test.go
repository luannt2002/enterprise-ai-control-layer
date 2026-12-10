package eais_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

var legacyIdentity = regexp.MustCompile(`(?i)eacl`)

const legacyLongName = "enterpriseaicontrollayer"

const gitLink = "enterprise-ai-control-layer"

func legacyCount(b []byte) int {
	b = bytes.ReplaceAll(b, []byte(gitLink), []byte{0})
	n := 0
	for _, m := range legacyIdentity.FindAllIndex(b, -1) {
		if r, _ := utf8.DecodeLastRune(b[:m[0]]); string(b[m[0]:m[1]]) == "eACL" && unicode.IsLetter(r) {
			continue
		}
		n++
	}
	return n + strings.Count(lettersOnly(b), legacyLongName)
}

func lettersOnly(b []byte) string {
	var sb strings.Builder
	for _, r := range string(b) {
		switch {
		case r == 0:
			sb.WriteByte(0)
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			sb.WriteRune(unicode.ToLower(r))
		}
	}
	return sb.String()
}

type allowance struct {
	max    int
	reason string
}

var legacyAllowed = map[string]allowance{
	"identity_gate_test.go":                       {0, "FALSE_POSITIVE"},
	"db/migrations/0001_win.sql":                  {7, "HISTORICAL_EVIDENCE"},
	"db/migrations/0002_dinh_danh_eais.sql":       {4, "COMPATIBILITY_ALIAS"},
	"intelligence/models/messages_http.go":        {1, "COMPATIBILITY_ALIAS"},
	"intelligence/models/messages_params_test.go": {7, "COMPATIBILITY_ALIAS"},
	"platform/pgstore/env.go":                     {1, "COMPATIBILITY_ALIAS"},
	"platform/pgstore/env_test.go":                {5, "COMPATIBILITY_ALIAS"},
	"platform/pgstore/pgstore_test.go":            {5, "COMPATIBILITY_ALIAS"},
	"scripts/chay-giu-lai.sh":                     {3, "COMPATIBILITY_ALIAS"},
	"scripts/dong-bang-giu-lai.py":                {2, "HISTORICAL_EVIDENCE"},
	"scripts/dot-bien/n42-danh-tinh.sh":           {4, "FALSE_POSITIVE"},
	"scripts/dot-bien/w4-pg-rls.sh":               {5, "FALSE_POSITIVE"},
	"scripts/du-toan-g7.py":                       {2, "COMPATIBILITY_ALIAS"},
	"scripts/kiem-ke-doi-ten.py":                  {24, "FALSE_POSITIVE"},
	"tenants/construction/win/d5probe/main.go":    {1, "HISTORICAL_EVIDENCE"},
}

func skipped(rel string, d fs.DirEntry) bool {
	if d.Name() == ".git" {
		return true
	}
	if d.IsDir() {

		return rel == "docs/sources" || rel == ".claude/worktrees" || rel == ".agents/memory"
	}
	return strings.HasSuffix(rel, ".local.md")
}

func legacyHits(t *testing.T, root string, allowed map[string]allowance) []string {
	t.Helper()
	var bad []string
	seen := map[string]bool{}
	for k, a := range allowed {
		if strings.HasSuffix(k, "/") && a.max > 0 {
			bad = append(bad, k+": mục thư mục có hạn mức "+strconv.Itoa(a.max)+": thư mục chỉ được 0 (không giới hạn)")
		}
	}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if skipped(rel, d) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}

		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if bytes.IndexByte(b, 0) >= 0 {
			return nil
		}
		n := legacyCount(b) + legacyCount([]byte(rel))
		if n == 0 {
			return nil
		}
		for k, a := range allowed {
			if rel == k || (strings.HasSuffix(k, "/") && strings.HasPrefix(rel, k)) {
				seen[k] = true
				if a.max > 0 && n > a.max {
					bad = append(bad, rel+": "+strconv.Itoa(n)+" lần, cho phép "+strconv.Itoa(a.max)+" ("+a.reason+")")
				}
				if a.max > 0 && n < a.max {
					bad = append(bad, rel+": "+strconv.Itoa(n)+" lần, hạn mức "+strconv.Itoa(a.max)+" thừa: hạ xuống "+strconv.Itoa(n)+" ("+a.reason+")")
				}
				return nil
			}
		}
		bad = append(bad, rel+": "+strconv.Itoa(n)+" lần, không có lý do được ghi")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for k, a := range allowed {
		if a.max > 0 && !strings.HasSuffix(k, "/") && !seen[k] {
			bad = append(bad, k+": 0 lần, hạn mức "+strconv.Itoa(a.max)+" thừa: bỏ mục ("+a.reason+")")
		}
	}
	sort.Strings(bad)
	return bad
}

func TestIdentityOnlyEAIS(t *testing.T) {
	for _, v := range legacyHits(t, ".", legacyAllowed) {
		t.Error(v)
	}
}

func TestIdentityCatchesLegacyName(t *testing.T) {
	root := t.TempDir()
	for p, body := range map[string]string{
		"README.md":                        "# EACL — Enterprise AI Control Layer\n",
		"docs/sources/brief.md":            "EACL trong nguồn riêng: bỏ qua\n",
		"CHANGELOG.md":                     "EACL EACL EACL\n",
		"docs/bao-cao/2026-10-20-ngay.md":  "EACL lúc đó\n",
		"cmd/x/main.go":                    "package main // vẫn gọi eacl\n",
		"tenants/construction/pack/x.yaml": "name: ok\n",

		"core/y/y.go":     "import \"github.com/luannt2002/enterprise-ai-control-layer/core/contracts\"\n",
		"docs/clone.md":   "git clone https://github.com/luannt2002/enterprise-ai-control-layer.git && cd enterprise-ai-control-layer\n",
		"docs/ten-dai.md": "Enterprise-AI-Control-Layer · enterprise ai control layer\n",
		"core/z/z.go":     "// EACL github.com/luannt2002/enterprise-ai-control-layer\n",

		"docs/noi-tu.md": "enterprise_ai_control_layer · EnterpriseAIControlLayer · enterpriseaicontrollayer · Enterprise.AI.Control.Layer · " +
			"Enterprise  AI  Control  Layer · Enterprise\nAI Control\nLayer · Enterprise\u00a0AI\u00a0Control\u00a0Layer\n",

		"docs/noi-tu-2.md": "// Enterprise AI\n// Control Layer\n" + "> Enterprise AI\n> Control Layer\n" + "Enterprise\u2010AI\u2010Control\u2010Layer\n" +
			"Enterprise\u2014AI\u2014Control\u2014Layer\n" + "Enterprise/AI/Control/Layer\n" + "Enterprise\u200bAI\u200bControl\u200bLayer\n" +
			"**Enterprise** **AI** **Control** **Layer**\n" + "Enterprise AI, Control Layer\n",

		"docs/ghep.md":     "xeacenterprise-ai-control-layerlx\n",
		"docs/ghep-dai.md": "Enterpriseenterprise-ai-control-layerAIControlLayer\n",

		"docs/ghi-chu-eacl.md": "nội dung không nhắc tên\n",

		"core/acl/acl.go": "func TestRetrieveACL() {} // ReleaseACL, CreateACL\n",
		"core/he/he.go":   "sysEACL, EACLPass, eaclAsker\n",

		"docs/thua.md":                       "EACL một lần\n",
		"docs/sources/holdout-h3/kit/kiemca": "\x00EACL",
		"CA-2026-10-21.local.md":             "sổ ca ở máy nhắc EACL\n",
		"bin/cong-cu":                        "\x00EACL nhị phân",

		".git/HEAD": "ref: refs/heads/main\n",

		".claude/worktrees/wf-x/.git":      "gitdir: /noi-khac/.git/worktrees/wf-x\n",
		".claude/worktrees/wf-x/README.md": "# EACL — bản chép cây khác\n",

		".claude/ghi-chu.md": "ghi chú nhắc EACL\n",

		"stale/.git": "gitdir: /noi-khac/eacl/.git/worktrees/x\n",
		"stale/f.md": "EACL trong thư mục có .git hỏng\n",

		".agents/memory/ghi-nho.md": "EACL trong memory\n",
	} {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	skill := filepath.Join(root, ".agents", "skills", "x")
	if err := os.MkdirAll(skill, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("EACL trong skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".claude", "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "..", ".agents", "skills", "x"), filepath.Join(root, ".claude", "skills", "x")); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(legacyHits(t, root, map[string]allowance{"CHANGELOG.md": {2, "thử"}, "docs/bao-cao/": {0, "thử"}, "docs/thua.md": {3, "thử"}, "docs/da-sua.md": {2, "thử"}, "docs/lich-su/": {4, "thử"}}), "\n")
	for _, want := range []string{"README.md: 2 lần", "CHANGELOG.md: 3 lần, cho phép 2", "cmd/x/main.go: 1 lần", ".claude/ghi-chu.md: 1 lần", "stale/f.md: 1 lần",
		".agents/skills/x/SKILL.md: 1 lần",
		"docs/ten-dai.md: 2 lần", "core/z/z.go: 1 lần", "docs/noi-tu.md: 7 lần", "core/he/he.go: 3 lần", "docs/thua.md: 1 lần, hạn mức 3 thừa: hạ xuống 1",
		"docs/da-sua.md: 0 lần, hạn mức 2 thừa: bỏ mục", "docs/noi-tu-2.md: 8 lần", "docs/ghi-chu-eacl.md: 1 lần",
		"docs/lich-su/: mục thư mục có hạn mức 4"} {
		if !strings.Contains(got, want) {
			t.Errorf("thiếu vi phạm %q trong:\n%s", want, got)
		}
	}
	for _, not := range []string{"docs/sources", "docs/bao-cao", "pack/x.yaml", ".local.md", "bin/cong-cu", ".claude/worktrees", "stale/.git",
		"core/y/y.go", "docs/clone.md", "docs/ghep.md", "core/acl/acl.go", "docs/ghep-dai.md", ".claude/skills/x", ".agents/memory"} {
		if strings.Contains(got, not) {
			t.Errorf("báo oan %q:\n%s", not, got)
		}
	}
}
