package tenant

import (
	"strings"
	"testing"
)

// exclusive_subjects (kiểm đối tượng ở S9): vắng = không kiểm, pack cũ nạp như trước; khai đúng thì Runtime mang đủ nhóm; nhóm một đối tượng,
// đối tượng không cụm, cụm rỗng, cụm thuộc hai đối tượng cùng nhóm (kiểm thành không bao giờ chặn) thì chặn lúc nạp.
func TestLoadPackNhomDoiTuong(t *testing.T) {
	tmpl := validTemplates + "  knowledge_answer: \" Theo {title}: {procedure}\"\n" +
		"  no_knowledge: \"Chưa có tài liệu.\"\n  hybrid_no_knowledge: \" Chưa có tài liệu cho phần quy trình.\"\n" + mauPhienBan
	load := func(line string) (*Runtime, error) {
		return Load(writePack(t, fullPack(map[string]string{"intents.yaml": validIntents + ragIntent + line, "templates.yaml": tmpl})))
	}
	rt, err := load("")
	if err != nil || rt.ExclusiveSubjects != nil {
		t.Fatalf("vắng exclusive_subjects phải nạp được và không kiểm: %v %v", err, rt.ExclusiveSubjects)
	}
	rt, err = load("exclusive_subjects:\n  - [[ca ngày], [ca đêm, ca tối]]\n")
	if err != nil || len(rt.ExclusiveSubjects) != 1 || len(rt.ExclusiveSubjects[0]) != 2 || rt.ExclusiveSubjects[0][1][1] != "ca tối" {
		t.Fatalf("khai đúng phải nạp đủ nhóm: %v %v", err, rt.ExclusiveSubjects)
	}
	for name, line := range map[string]string{
		"nhóm một đối tượng":          "exclusive_subjects:\n  - [[ca ngày]]\n",
		"đối tượng không cụm":         "exclusive_subjects:\n  - [[ca ngày], []]\n",
		"cụm rỗng":                    "exclusive_subjects:\n  - [[ca ngày], [\" \"]]\n",
		"cụm thuộc hai đối tượng":     "exclusive_subjects:\n  - [[ca ngày], [Ca Ngày, ca đêm]]\n",
		"cụm chứa cụm đối tượng khác": "exclusive_subjects:\n  - [[ca ngày], [ca đêm, ca ngày lễ]]\n",
		"hai cụm chỉ khác dấu":        "exclusive_subjects:\n  - [[ca đêm], [ca đem]]\n",
		"sai kiểu (danh sách phẳng)":  "exclusive_subjects: [ca ngày, ca đêm]\n",
	} {
		if _, err := load(line); err == nil || !strings.Contains(err.Error(), "intents.yaml") {
			t.Errorf("%s: Load phải lỗi nhắc intents.yaml, được %v", name, err)
		}
	}
}

// Mẫu <mẫu>_model (câu model viết lại): phải có mẫu gốc cùng tên và phải chứa {procedure} — thiếu thì câu giao mất phần trả lời, hoặc mẫu không bao giờ
// được dùng mà không ai biết. Chặn lúc nạp.
func TestLoadPackMauModel(t *testing.T) {
	tmpl := validTemplates + "  knowledge_answer: \" Theo {title}: {procedure}\"\n" +
		"  no_knowledge: \"Chưa có tài liệu.\"\n  hybrid_no_knowledge: \" Chưa có tài liệu cho phần quy trình.\"\n" + mauPhienBan
	load := func(extra string) error {
		_, err := Load(writePack(t, fullPack(map[string]string{"intents.yaml": validIntents + ragIntent, "templates.yaml": tmpl + extra})))
		return err
	}
	if err := load("  knowledge_answer_model: \" Theo {title} (diễn đạt lại): {procedure}\"\n"); err != nil {
		t.Fatalf("mẫu _model đúng phải nạp được: %v", err)
	}
	for name, extra := range map[string]string{
		"_model thiếu {procedure}": "  knowledge_answer_model: \" Theo {title} (diễn đạt lại).\"\n",
		"_model mồ côi":            "  tra_loi_khac_model: \" {procedure}\"\n",
	} {
		if err := load(extra); err == nil || !strings.Contains(err.Error(), "templates.yaml") {
			t.Errorf("%s: Load phải lỗi nhắc templates.yaml, được %v", name, err)
		}
	}
}
