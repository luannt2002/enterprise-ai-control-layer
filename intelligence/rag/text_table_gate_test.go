package rag

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTextlessDocumentHeld(t *testing.T) {
	dir := t.TempDir()
	viet := func(rel, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	viet("scan.pdf", "giả")
	viet("co-chu.pdf", "giả")
	viet("rong.txt", "")
	viet("chi-tieu-de.md", "---\nid: QT-RONG\nversion: 1\nstatus: approved\n---\n# Quy trình chưa viết\n\n")
	pdf := func(p string) (string, error) {
		if strings.HasSuffix(p, "scan.pdf") {
			return "\f\f\f", nil
		}
		return "Quy chế vật tư\nĐề nghị mua vật tư phải có báo giá.\n", nil
	}
	docs, err := Collect(context.Background(), []SourceSpec{{Kind: "files", Path: "*", ACL: []string{"ks"}}}, FileKinds(pdf), "t", dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range docs {
		giu := d.Status == StatusNeedsReview && strings.Contains(d.Hold, "không có chữ")
		if want := d.ID != "co-chu"; giu != want {
			t.Errorf("%s: muốn bị giữ = %v, được %q / %q", d.ID, want, d.Status, d.Hold)
		}
	}
	if len(docs) != 4 {
		t.Fatalf("muốn 4 tài liệu, được %d", len(docs))
	}
}

func TestTableMissingSeparatorHeld(t *testing.T) {
	ban := func(id, body string) string {
		return "---\nid: " + id + "\nversion: 1\nstatus: approved\n---\n# Định mức " + id + "\n" + body
	}
	docs := napThu(t, map[string]string{
		"mat-phan-cach.md": ban("MAT-PC", "| Loại máy | Định mức |\n| Máy ủi | 21 |\n"),
		"mat-header.md":    ban("MAT-HD", "|---|---|\n| Máy ủi | 21 |\n"),
		"lanh.md":          ban("LANH", "| Loại máy | Định mức |\n|---|---|\n| Máy ủi | 21 |\n"),
	})
	for _, d := range docs {
		giu := d.Status == StatusNeedsReview && strings.Contains(d.Hold, "không thuộc bảng nào")
		if want := d.ID != "LANH"; giu != want {
			t.Errorf("%s: muốn bị giữ = %v, được %q / %q", d.ID, want, d.Status, d.Hold)
		}
	}
}
