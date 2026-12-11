package rag

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestDocumentTitleDeclaredInSource(t *testing.T) {
	dir := t.TempDir()
	viet := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	viet("tt/tt09.txt", "\ufeffNGÂN HÀNG NHÀ NƯỚC\r\nVIỆT NAM\r\nSố: 09/2020/TT-NHNN\r\nĐiều 1. Thông tư này quy định về an toàn hệ thống thông tin.\r\n")
	viet("hai/a.txt", "A\nnội dung a\n")
	viet("hai/b.txt", "B\nnội dung b\n")
	viet("md/qt.md", "# Quy trình cũ\nBước 1 lập phiếu.\n")
	ctx := context.Background()
	ten := "Thông tư 09/2020/TT-NHNN"

	docs, err := Collect(ctx, []SourceSpec{{Kind: "files", Path: "tt/*.txt", ACL: []string{"ks"}, Title: ten}}, FileKinds(nil), "t", dir)
	if err != nil {
		t.Fatal(err)
	}
	if d := docs[0]; d.Title != ten || !strings.HasPrefix(d.Body, "NGÂN HÀNG NHÀ NƯỚC\n") {
		t.Fatalf("khai tên: tiêu đề %q, thân bắt đầu %q — muốn tiêu đề = tên khai, dòng đầu ở lại thân", d.Title, d.Body[:min(30, len(d.Body))])
	}
	ix := NewMemoryIndex("t", docs)
	ev, err := ix.Retrieve(ctx, contracts.Principal{TenantID: "t", Roles: []string{"ks"}}, "cơ quan ngân hàng nhà nước", 3)
	if err != nil || len(ev) == 0 || ev[0].ID != "tt09#0" || ev[0].Source.Name != ten {
		t.Fatalf("dòng đầu phải là đoạn #0 tìm được, nguồn mang tên khai: %+v %v", ev, err)
	}

	if docs, err := Collect(ctx, []SourceSpec{{Kind: "files", Path: "tt/*.txt", ACL: []string{"ks"}}}, FileKinds(nil), "t", dir); err != nil || docs[0].Title != "NGÂN HÀNG NHÀ NƯỚC" {
		t.Fatalf("không khai tên phải giữ luật dòng đầu: %+v %v", docs, err)
	}

	if docs, err := Collect(ctx, []SourceSpec{{Kind: "files", Path: "md/qt.md", ACL: []string{"ks"}, Title: "Quy trình mua"}}, FileKinds(nil), "t", dir); err != nil ||
		docs[0].Title != "Quy trình mua" || strings.Contains(docs[0].Body, "Quy trình cũ") {
		t.Fatalf(".md khai tên: %+v %v", docs, err)
	}
	for name, spec := range map[string]SourceSpec{
		"một tên cho hai tệp": {Kind: "files", Path: "hai/*.txt", ACL: []string{"ks"}, Title: ten},
		"kind markdown":       {Kind: "markdown", Path: "md", Title: ten},
	} {
		if _, err := Collect(ctx, []SourceSpec{spec}, FileKinds(nil), "t", dir); err == nil {
			t.Errorf("%s: phải lỗi", name)
		}
	}
}
