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
