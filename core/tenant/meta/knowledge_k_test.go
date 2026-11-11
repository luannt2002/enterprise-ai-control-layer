package meta

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// knowledge_k (02/11): số đoạn tài liệu tối đa đưa vào ngữ cảnh trả lời, theo pack; 0 / vắng = mặc định của lõi; ngoài 1..12 là lỗi pack.
func TestKnowledgeKTheoPack(t *testing.T) {
	for _, tc := range []struct {
		dong string
		want int
		loi  bool
	}{{"", 0, false}, {"knowledge_k: 6\n", 6, false}, {"knowledge_k: 13\n", 13, true}, {"knowledge_k: -1\n", -1, true}} {
		dir := t.TempDir()
		y := "id: p\ntenant: t\nversion: \"1\"\nlanguage: vi\ntimezone: Asia/Ho_Chi_Minh\n" + tc.dong
		if err := os.WriteFile(filepath.Join(dir, "pack.yaml"), []byte(y), 0o600); err != nil {
			t.Fatal(err)
		}
		m, _, problems, err := Read(dir)
		if err != nil {
			t.Fatal(err)
		}
		coLoi := strings.Contains(strings.Join(problems, ";"), "knowledge_k")
		if m.KnowledgeK != tc.want || coLoi != tc.loi {
			t.Errorf("%q: KnowledgeK=%d lỗi=%v (%v), muốn %d lỗi=%v", tc.dong, m.KnowledgeK, coLoi, problems, tc.want, tc.loi)
		}
	}
}
