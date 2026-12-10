package meta

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTier0211Flags(t *testing.T) {
	for _, tc := range []struct {
		dong, loi string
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

func TestUnsupportedS9KeysRejected(t *testing.T) {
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
