package tenant

import (
	"strings"
	"testing"
)

// mauTriThuc: mẫu câu của một pack có ý định tri thức, bật answer_model.
const mauTriThuc = validTemplates + "  knowledge_answer: \" Theo {title}: {procedure}\"\n  knowledge_answer_model: \" Theo {title}: {procedure}\"\n" +
	"  no_knowledge: \"Chưa có tài liệu.\"\n  hybrid_no_knowledge: \" Chưa có tài liệu cho phần quy trình.\"\n" + mauPhienBan

// mauKienThucNghe: khuôn câu giao của chế độ bang_chung_va_kien_thuc_nghe (câu rào, nhãn) — dữ liệu pack, lời chung.
const mauKienThucNghe = "  knowledge_expert: \"Kiến thức nghề, cần kiểm chứng: {procedure}\"\n" +
	"  knowledge_expert_only: \"Tài liệu chưa có đoạn trả lời trực tiếp. Kiến thức nghề, cần kiểm chứng: {procedure}\"\n"

const loiDanMau = "version: v-thu-1\neffective_from: 2026-11-04\nrole: |\n  Bạn là đồng nghiệp giỏi nghề.\n"

func napCheDo(t *testing.T, meta, tmpl string, extra map[string]string) (*Runtime, error) {
	t.Helper()
	files := map[string]string{"pack.yaml": meta, "intents.yaml": validIntents + ragIntent, "templates.yaml": tmpl}
	for k, v := range extra {
		files[k] = v
	}
	return Load(writePack(t, fullPack(files)))
}

// Chế độ trả lời: không khai = chỉ bằng chứng (như cũ), không lời dặn pack. Khai chế độ lạ, chế độ kiến thức nghề mà không bật answer_model, bật cùng
// number_kinds (bước 3), hay thiếu khuôn câu giao của chế độ (hoặc khuôn thiếu {procedure}, hay chỉ có {procedure} — không nhãn) thì không nạp.
func TestCheDoTraLoiTrongPack(t *testing.T) {
	coModel := validMeta + "answer_model: true\n"
	rt, err := napCheDo(t, coModel, mauTriThuc, nil)
	if err != nil || rt.Meta.ExpertMode() || rt.Meta.AnswerMode != "" || rt.Meta.Prompt != nil {
		t.Fatalf("pack không khai: chỉ bằng chứng, không lời dặn pack; được %v %+v", err, rt)
	}
	if rt, err := napCheDo(t, coModel+"answer_mode: chi_bang_chung\n", mauTriThuc, nil); err != nil || rt.Meta.ExpertMode() {
		t.Fatalf("khai chi_bang_chung: nạp được, không phải chế độ kiến thức nghề; được %v", err)
	}
	moi := coModel + "answer_mode: bang_chung_va_kien_thuc_nghe\n"
	if rt, err := napCheDo(t, moi, mauTriThuc+mauKienThucNghe, nil); err != nil || !rt.Meta.ExpertMode() {
		t.Fatalf("chế độ kiến thức nghề đủ khuôn: phải nạp được; được %v", err)
	}
	for ten, c := range map[string]struct{ meta, tmpl, muon string }{
		"chế độ lạ":               {coModel + "answer_mode: tu_do\n", mauTriThuc + mauKienThucNghe, "answer_mode"},
		"thiếu answer_model":      {validMeta + "answer_mode: bang_chung_va_kien_thuc_nghe\n", mauTriThuc + mauKienThucNghe, "answer_model"},
		"chạy chồng number_kinds": {moi + "number_kinds: true\n", mauTriThuc + mauKienThucNghe, "number_kinds"},
		"thiếu khuôn câu giao":    {moi, mauTriThuc, "knowledge_expert"},
		"khuôn thiếu {procedure}": {moi, mauTriThuc + strings.Replace(mauKienThucNghe, "cần kiểm chứng: {procedure}\"\n  knowledge_expert_only", "cần kiểm chứng.\"\n  knowledge_expert_only", 1), "knowledge_expert thiếu {procedure}"},
		"khuôn không có nhãn":     {moi, mauTriThuc + strings.Replace(mauKienThucNghe, "Kiến thức nghề, cần kiểm chứng: {procedure}\"\n  knowledge_expert_only", "{procedure}.\"\n  knowledge_expert_only", 1), "knowledge_expert không có nhãn"},
	} {
		if _, err := napCheDo(t, c.meta, c.tmpl, nil); err == nil || !strings.Contains(err.Error(), c.muon) {
			t.Errorf("%s: Load phải lỗi nêu %q, được %v", ten, c.muon, err)
		}
	}
}

// Lời dặn S8 là dữ liệu pack: tệp YAML trong thư mục pack có version + effective_from + role; nạp vào Meta.Prompt, và đổi lời dặn là đổi pack_version.
// Tệp thiếu, tệp nằm ngoài thư mục pack hay không phải .yaml (Hash không băm), thiếu version / role, ngày sai thì không nạp.
func TestLoiDanS8LaDuLieuPack(t *testing.T) {
	meta := validMeta + "answer_model: true\nanswer_prompt: loi_dan_s8.yaml\n"
	rt, err := napCheDo(t, meta, mauTriThuc, map[string]string{"loi_dan_s8.yaml": loiDanMau})
	if err != nil || rt.Meta.Prompt == nil || rt.Meta.Prompt.Version != "v-thu-1" || rt.Meta.Prompt.EffectiveFrom != "2026-11-04" ||
		rt.Meta.Prompt.Role != "Bạn là đồng nghiệp giỏi nghề.\n" {
		t.Fatalf("lời dặn hợp lệ phải nạp đủ version / effective_from / role, được %v %+v", err, rt)
	}
	rt2, err := napCheDo(t, meta, mauTriThuc, map[string]string{"loi_dan_s8.yaml": strings.Replace(loiDanMau, "giỏi nghề", "kỹ tính", 1)})
	if err != nil || rt2.PackVersion == rt.PackVersion {
		t.Errorf("đổi chữ lời dặn phải đổi pack_version: %s → %s (%v)", rt.PackVersion, rt2.PackVersion, err)
	}
	if rt3, _ := napCheDo(t, meta, mauTriThuc, map[string]string{"loi_dan_s8.yaml": strings.Replace(loiDanMau, "v-thu-1", "v-thu-2", 1)}); rt3 == nil ||
		rt3.PackVersion == rt.PackVersion {
		t.Error("đổi version lời dặn phải đổi pack_version")
	}
	for ten, c := range map[string]struct {
		meta, file, body, muon string
	}{
		"tệp thiếu":                 {meta, "khac.yaml", loiDanMau, "loi_dan_s8.yaml"},
		"tệp trong thư mục con":     {validMeta + "answer_model: true\nanswer_prompt: con/loi_dan.yaml\n", "loi_dan_s8.yaml", loiDanMau, "nằm ngay trong thư mục pack"},
		"tệp không phải .yaml":      {validMeta + "answer_model: true\nanswer_prompt: loi_dan.md\n", "loi_dan.md", loiDanMau, "nằm ngay trong thư mục pack"},
		"thiếu version":             {meta, "loi_dan_s8.yaml", strings.Replace(loiDanMau, "version: v-thu-1\n", "", 1), "version"},
		"thiếu role":                {meta, "loi_dan_s8.yaml", "version: v1\neffective_from: 2026-11-04\n", "role"},
		"ngày hiệu lực sai":         {meta, "loi_dan_s8.yaml", strings.Replace(loiDanMau, "2026-11-04", "04/11/2026", 1), "effective_from"},
		"khoá lạ trong tệp lời dặn": {meta, "loi_dan_s8.yaml", loiDanMau + "rol: x\n", "loi_dan_s8.yaml"},
		"không bật answer_model":    {validMeta + "answer_prompt: loi_dan_s8.yaml\n", "loi_dan_s8.yaml", loiDanMau, "answer_prompt cần answer_model"},
	} {
		if _, err := napCheDo(t, c.meta, mauTriThuc, map[string]string{c.file: c.body}); err == nil || !strings.Contains(err.Error(), c.muon) {
			t.Errorf("%s: Load phải lỗi nêu %q, được %v", ten, c.muon, err)
		}
	}
}
