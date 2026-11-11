package meta

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func docPackNguong(t *testing.T, them string) (Meta, []string, error) {
	t.Helper()
	dir := t.TempDir()
	y := "id: p\ntenant: t\nversion: \"1\"\nlanguage: vi\ntimezone: Asia/Ho_Chi_Minh\n" + them
	if err := os.WriteFile(filepath.Join(dir, "pack.yaml"), []byte(y), 0o600); err != nil {
		t.Fatal(err)
	}
	m, _, problems, err := Read(dir)
	return m, problems, err
}

// 4a: rerank_thresholds (ngưỡng đường lai là dữ liệu pack, kèm tên model xếp lại). Không khai = nil (đường cũ); khai mà bỏ chunk_floor = sàn từng
// đoạn TẮT (0) — không tự lấy min_score làm sàn.
func TestNguongXepLaiDocDung(t *testing.T) {
	m, problems, err := docPackNguong(t, "hybrid_retrieval: true\n")
	if err != nil || len(problems) > 0 || m.RerankThresholds != nil {
		t.Fatalf("không khai: muốn nil, được %+v %v %v", m.RerankThresholds, problems, err)
	}
	m, problems, err = docPackNguong(t, "hybrid_retrieval: true\nrerank_thresholds:\n  model: xep-gia\n  min_score: 0.175\n")
	if err != nil || len(problems) > 0 || m.RerankThresholds == nil || *m.RerankThresholds != (RerankThresholds{Model: "xep-gia", MinScore: 0.175}) {
		t.Fatalf("khai không sàn: muốn {xep-gia 0.175 0 0}, được %+v %v %v", m.RerankThresholds, problems, err)
	}
	m, problems, err = docPackNguong(t, "hybrid_retrieval: true\nrerank_thresholds: {model: xep-gia, min_score: 0.2, chunk_floor: 0.1, min_ratio: 0.5}\n")
	if err != nil || len(problems) > 0 || *m.RerankThresholds != (RerankThresholds{Model: "xep-gia", MinScore: 0.2, ChunkFloor: 0.1, MinRatio: 0.5}) {
		t.Fatalf("khai đủ: được %+v %v %v", m.RerankThresholds, problems, err)
	}
}

// Khoá sai miền ⇒ lỗi pack (problems nêu khoá); sai kiểu / khoá lạ ⇒ lỗi đọc.
func TestNguongXepLaiSai(t *testing.T) {
	const lai = "hybrid_retrieval: true\n"
	for _, c := range []struct{ yaml, khoa string }{
		{"rerank_thresholds: {model: xep-gia, min_score: 0.2}\n", "cần hybrid_retrieval"}, // không bật đường lai
		{lai + "rerank_thresholds: {min_score: 0.2}\n", "model trống"},
		{lai + "rerank_thresholds: {model: xep-gia}\n", "min_score"},
		{lai + "rerank_thresholds: {model: xep-gia, min_score: -0.1}\n", "min_score"},
		{lai + "rerank_thresholds: {model: xep-gia, min_score: .nan}\n", "min_score"},
		{lai + "rerank_thresholds: {model: xep-gia, min_score: .inf}\n", "min_score"},
		{lai + "rerank_thresholds: {model: xep-gia, min_score: 0.2, chunk_floor: 0.3}\n", "chunk_floor"}, // sàn > cổng: cổng im thứ hai
		{lai + "rerank_thresholds: {model: xep-gia, min_score: 0.2, chunk_floor: -0.1}\n", "chunk_floor"},
		{lai + "rerank_thresholds: {model: xep-gia, min_score: 0.2, chunk_floor: 0.1, min_ratio: 1.5}\n", "min_ratio"},
		{lai + "rerank_thresholds: {model: xep-gia, min_score: 0.2, min_ratio: 0.5}\n", "min_ratio cần chunk_floor"},
	} {
		_, problems, err := docPackNguong(t, c.yaml)
		if err != nil || !strings.Contains(strings.Join(problems, ";"), c.khoa) {
			t.Errorf("%q: muốn lỗi pack nhắc %q, được %v (đọc: %v)", c.yaml, c.khoa, problems, err)
		}
	}
	for _, y := range []string{
		lai + "rerank_thresholds: {model: xep-gia, min_score: cao}\n",
		lai + "rerank_thresholds: {model: xep-gia, min_score: 0.2, chunk_floor: [0.1]}\n",
		lai + "rerank_thresholds: 0.2\n",
		lai + "rerank_thresholds: {model: xep-gia, min_score: 0.2, chunk_flor: 0.1}\n", // gõ nhầm khoá
	} {
		if _, _, err := docPackNguong(t, y); err == nil {
			t.Errorf("%q: muốn lỗi đọc pack (sai kiểu / khoá lạ)", y)
		}
	}
}
