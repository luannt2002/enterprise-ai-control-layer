package eais_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var vietnameseFilenameRe = regexp.MustCompile(`(^|_)(kieu|hai_vai|bochay|phien_ban|ten_hang|du_phong|truy_hoi|tieng|so_lieu|ngay|chaythu|vet|nhom|che_do|chi_tai|danh_tu|cum_so|chu_dem|dau_xap|gop|sua_gop|tach_y|ti_le|y_co_kieu|danh_tinh|thuc_the|nguon|tu_mien|khong|bao_cao|kiem|luot|lenh|doan|cau_tra|noi_dung|bang_chung|pham_vi|muc_do|chinh_sach|xep_lai|loai_so|nguong|giulai|hoi_vi|so_nap|cong|hop_dong|tham_do|chu_de|hoi_thoai|so_tinh|tham_khao|don_vector|nhung_ban_nhap|tai_lieu|ca_bang|cat_bang|chu_pdf|khoi_phuc_dau|muc_ton_tai|chong_trung|ghi_chu|luoc_do|thieu_rong|trung_khoa|du_hai_ve)(_|\.)`)
var vietnameseTestNameRe = regexp.MustCompile(`(DanhTinh|KhongTenHang|TenHang|BoChay|KieuCha|HaiVai|PhepTinh|HopLe|ChanPack|TriThuc|MacDinh|LuatDau|CungChieu|BanGhi|CungNguon|ThamQuyen|ChuaHoTro)`)

func TestPhase1Phase2AndRootGatesHaveEnglishTestNames(t *testing.T) {
	dirs := []string{
		".",
		"core/contracts", "core/auth", "core/decimal", "core/policy", "core/tenant", "core/tenant/meta",
		"data/normalization", "data/ingestion", "data/entityresolution", "data/sourceoftruth",
		"intelligence/router",
	}
	for _, dir := range dirs {
		matches, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range matches {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || !strings.HasPrefix(fn.Name.Name, "Test") {
					continue
				}
				if vietnameseTestNameRe.MatchString(fn.Name.Name) {
					t.Errorf("%s: Vietnamese test function name %q — rename to idiomatic English", path, fn.Name.Name)
				}
			}
		}
	}
}

func TestNoCommentSlopAndEnglishFilenames(t *testing.T) {
	roots := []string{"core", "data", "intelligence", "reliability", "observability", "execution", "platform", "cmd"}
	checked := 0
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".go") {
				return nil
			}
			checked++
			if vietnameseFilenameRe.MatchString(d.Name()) {
				t.Errorf("%s: Vietnamese filename detected — rename to clean, self-documenting English", path)
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if err != nil {
				t.Errorf("%s: parse error: %v", path, err)
				return nil
			}
			for _, cg := range f.Comments {
				for _, c := range cg.List {
					if !strings.HasPrefix(c.Text, "//go:") {
						pos := fset.Position(c.Pos())
						t.Errorf("%s:%d: comment slop detected (%q) — remove comment and encode constraints in types, names, or tests", path, pos.Line, c.Text)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}
	if checked < 100 {
		t.Fatalf("expected >= 100 Go files checked, got %d", checked)
	}
}
