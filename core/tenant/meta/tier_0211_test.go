package meta

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Cờ tier 0211 (table_slots, adjacent_chunks, reference_prefixes): đọc được; ngoài khoảng / thiếu cờ đi kèm là lỗi pack. own_markers / derived_percent
// (S9, chưa qua soát) không có trong bản này: pack mang chúng phải LỖI khi nạp (giải mã chặt), không được im lặng vô tác dụng.
func TestCoTier0211(t *testing.T) {
	for _, tc := range []struct {
		dong, loi string // loi: chuỗi phải có trong problems ("" = không lỗi)
	}{
		{"whole_tables: true\ntable_slots: 4\nadjacent_chunks: 1\nreference_prefixes: [VN-]\n", ""},
		{"table_slots: 2\n", "table_slots cần whole_tables"},
		{"whole_tables: true\ntable_slots: 9\n", "table_slots 9 ngoài"},
		{"adjacent_chunks: 4\n", "adjacent_chunks 4 ngoài"},
	} {
		dir := t.TempDir()
		y := "id: p\ntenant: t\nversion: \"1\"\nlanguage: vi\ntimezone: Asia/Ho_Chi_Minh\n" + tc.dong
		if err := os.WriteFile(filepath.Join(dir, "pack.yaml"), []byte(y), 0o600); err != nil {
			t.Fatal(err)
		}
		m, _, problems, err := Read(dir)
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(problems, ";")
		if (tc.loi == "") != (got == "") || !strings.Contains(got, tc.loi) {
			t.Errorf("%q: problems=%q, muốn chứa %q", tc.dong, got, tc.loi)
		}
		if tc.loi == "" && (m.TableSlots != 4 || m.AdjacentChunks != 1 || len(m.ReferencePrefixes) != 1) {
			t.Errorf("đọc sai cờ: %+v", m)
		}
	}
}

// Khoá S9 chưa đưa vào bản này: pack mang own_markers / derived_percent phải lỗi khi nạp (soát wp-s1 V1).
func TestKhoaS9ChuaHoTro(t *testing.T) {
	for _, dong := range []string{"own_markers: [của em]\n", "derived_percent: true\n"} {
		dir := t.TempDir()
		y := "id: p\ntenant: t\nversion: \"1\"\nlanguage: vi\ntimezone: Asia/Ho_Chi_Minh\n" + dong
		if err := os.WriteFile(filepath.Join(dir, "pack.yaml"), []byte(y), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, _, err := Read(dir); err == nil {
			t.Errorf("%q: phải lỗi khi nạp", dong)
		}
	}
}
