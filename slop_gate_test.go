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

var vietnameseFilenameRe = regexp.MustCompile(`(^|_)(kieu|hai_vai|bochay|phien_ban|ten_hang|du_phong|truy_hoi|tieng|so_lieu|ngay|chaythu|vet|nhom|che_do|chi_tai|danh_tu|cum_so|chu_dem|dau_xap|gop|sua_gop|tach_y|ti_le|ty_le|y_co_kieu|danh_tinh|thuc_the|nguon|tu_mien|khong|bao_cao|kiem|luot|lenh|doan|cau_tra|noi_dung|bang_chung|pham_vi|muc_do|chinh_sach|xep_lai|loai_so|nguong|giulai|hoi_vi|so_nap|cong|hop_dong|tham_do|chu_de|hoi_thoai|so_tinh|tham_khao|don_vector|nhung_ban_nhap|tai_lieu|ca_bang|cat_bang|chu_pdf|khoi_phuc_dau|muc_ton_tai|chong_trung|ghi_chu|luoc_do|thieu_rong|trung_khoa|du_hai_ve|hoi_quy|doi_tuong|nhieu_y|so_cau_hoi|thu_tu_khe|tra_loi_dung_y|viet_lai|viet_tat|chot_s8|nhan_cua_pack|chua_cai|giao_thuc|dang_viet|trang_tri|lo_hong|log_than|nap_ban|nap_thieu|nap_tom|sinh_cau|giu_lai|ha_tang|dong_co|quy_mo|quyet_dinh|so_sanh|audit_han|chenloi|dauvao|doclai|mot_vai|ranh_gioi|buoc2|nhung_tung_phan|ready_phieu|xoa_theo|giao_nhau|nghin_cach|bat_bien|soat|xac_nhan|cum_dai|khu_trung)(_|\.)`)

var vietnameseTestNameRe = regexp.MustCompile(`(DanhTinh|KhongTenHang|TenHang|BoChay|KieuCha|HaiVai|PhepTinh|HopLe|ChanPack|TriThuc|MacDinh|LuatDau|CungChieu|BanGhi|CungNguon|ThamQuyen|ChuaHoTro|BangChung|CauHoi|ThucThe|QuyetDinh|DoiTuong|KienThuc|CheDo|MoiY|NhieuY|LoaiSo|CaBang|XacNhan|GhiChu|LuocDo|ChongTrung|SoSanh|VietLai|VietTat|HoiQuy|BatBien|NghinCach|GiaoNhau|SinhCau|LoHong|TrangTri|DangViet|GiaoThuc|ChotS8|TraLoi|ThuTu|TruyXuat|TruyHoi|PhanCach|MatCot|ThuaO|SaiMau|ChenLoi|ChenLenh|AuditHan|XoaTheo|RanhGioi|GiuLai|HaTang|DongCo|QuyMo|HoiLai|BanNhap|MauCau|SoLieu|QuyTrinh|PhamVi|XungDot|TrichDan|PhatLai)`)

var allRepoRoots = []string{
	"core", "data", "intelligence", "reliability", "observability",
	"execution", "platform", "cmd", "evals", "tenants",
}

func TestAllPackagesHaveEnglishTestNames(t *testing.T) {
	checked := 0
	checkFile := func(path string) {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Errorf("%s: parse error: %v", path, err)
			return
		}
		checked++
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

	rootTests, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range rootTests {
		checkFile(p)
	}
	for _, root := range allRepoRoots {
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
			if strings.HasSuffix(d.Name(), "_test.go") {
				checkFile(path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}
	if checked < 250 {
		t.Fatalf("expected >= 250 test files checked across repo, got %d", checked)
	}
}

func TestNoCommentSlopAndEnglishFilenames(t *testing.T) {
	checked := 0
	for _, root := range allRepoRoots {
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
	if checked < 400 {
		t.Fatalf("expected >= 400 Go files checked across repo, got %d", checked)
	}
}
