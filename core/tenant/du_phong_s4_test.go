package tenant

import (
	"strings"
	"testing"
)

// D-RAG-03: dự phòng S4 bật theo pack bằng knowledge_fallback ở intents.yaml. Vắng = tắt; trỏ ý định không phải route RAG, ý định
// không có, hay sai kiểu thì chặn lúc nạp — bật nhầm sang ý định số liệu là đẩy câu quy trình vào route số liệu.
func TestLoadPackDuPhongS4(t *testing.T) {
	tmpl := validTemplates + "  knowledge_answer: \" Theo {title}: {procedure}\"\n" +
		"  no_knowledge: \"Chưa có tài liệu.\"\n  hybrid_no_knowledge: \" Chưa có tài liệu cho phần quy trình.\"\n" + mauPhienBan
	load := func(line string) (*Runtime, error) {
		return Load(writePack(t, fullPack(map[string]string{"intents.yaml": validIntents + ragIntent + line, "templates.yaml": tmpl})))
	}
	rt, err := load("")
	if err != nil || rt.KnowledgeFallback != "" {
		t.Fatalf("vắng knowledge_fallback phải nạp được và TẮT: %v %q", err, rt.KnowledgeFallback)
	}
	if rt, err = load("knowledge_fallback: sop_question\n"); err != nil || rt.KnowledgeFallback != "sop_question" {
		t.Fatalf("knowledge_fallback trỏ ý định RAG: %v %q", err, rt.KnowledgeFallback)
	}
	for name, line := range map[string]string{
		"ý định số liệu":   "knowledge_fallback: fuel_total\n",
		"ý định không có":  "knowledge_fallback: khong_co\n",
		"sai kiểu (bool)":  "knowledge_fallback: true\n",
		"sai kiểu (list)":  "knowledge_fallback: [sop_question]\n",
		"gõ nhầm tên khoá": "knowledge_fallbak: sop_question\n",
	} {
		if _, err := load(line); err == nil || !strings.Contains(err.Error(), "intents.yaml") {
			t.Errorf("%s: Load phải lỗi nhắc intents.yaml, được %v", name, err)
		}
	}
}

// knowledge_fallback_min_cover là TỈ LỆ: không khai = nil (dùng mặc định của lõi), khai 0 / 0.5 thì nhận đúng giá trị; ngoài [0, 1]
// (khai nhầm 50 thay 0.5 là chặn mọi câu, âm thầm), NaN hay sai kiểu thì chặn lúc nạp.
func TestLoadPackDoPhuDuPhongS4(t *testing.T) {
	tmpl := validTemplates + "  knowledge_answer: \" Theo {title}: {procedure}\"\n" +
		"  no_knowledge: \"Chưa có tài liệu.\"\n  hybrid_no_knowledge: \" Chưa có tài liệu cho phần quy trình.\"\n" + mauPhienBan
	load := func(line string) (*Runtime, error) {
		return Load(writePack(t, fullPack(map[string]string{"intents.yaml": validIntents + ragIntent + "knowledge_fallback: sop_question\n" + line, "templates.yaml": tmpl})))
	}
	if rt, err := load(""); err != nil || rt.KnowledgeMinCover != nil {
		t.Fatalf("không khai phải nạp được và nil: %v %v", err, rt.KnowledgeMinCover)
	}
	for line, want := range map[string]float64{"knowledge_fallback_min_cover: 0\n": 0, "knowledge_fallback_min_cover: 0.5\n": 0.5, "knowledge_fallback_min_cover: 1\n": 1} {
		if rt, err := load(line); err != nil || rt.KnowledgeMinCover == nil || *rt.KnowledgeMinCover != want {
			t.Errorf("%q: muốn %v, được %v %v", line, want, err, rt)
		}
	}
	for name, line := range map[string]string{
		"phần trăm thay tỉ lệ": "knowledge_fallback_min_cover: 50\n",
		"âm":                   "knowledge_fallback_min_cover: -0.1\n",
		"NaN":                  "knowledge_fallback_min_cover: .nan\n",
		"sai kiểu":             "knowledge_fallback_min_cover: nua\n",
	} {
		if _, err := load(line); err == nil || !strings.Contains(err.Error(), "intents.yaml") {
			t.Errorf("%s: Load phải lỗi nhắc intents.yaml, được %v", name, err)
		}
	}
}

// Khai knowledge_fallback_min_cover mà không bật knowledge_fallback: khoá vô nghĩa — chặn lúc nạp thay vì nhận im lặng (soát độc lập 04/11).
func TestLoadPackDoPhuKhongBatDuPhong(t *testing.T) {
	tmpl := validTemplates + "  knowledge_answer: \" Theo {title}: {procedure}\"\n" +
		"  no_knowledge: \"Chưa có tài liệu.\"\n  hybrid_no_knowledge: \" Chưa có tài liệu cho phần quy trình.\"\n" + mauPhienBan
	_, err := Load(writePack(t, fullPack(map[string]string{"intents.yaml": validIntents + ragIntent + "knowledge_fallback_min_cover: 0\n", "templates.yaml": tmpl})))
	if err == nil || !strings.Contains(err.Error(), "knowledge_fallback_min_cover") {
		t.Errorf("khai ngưỡng khi chưa bật knowledge_fallback: Load phải lỗi, được %v", err)
	}
}
