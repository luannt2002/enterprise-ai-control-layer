package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/meta"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

// modelCoKieu là model giả của bước 10: chế độ kiến thức nghề (req.Expert) thì trả đúng các ý có kiểu cho trước; chế độ cũ thì trả chữ ý đầu như
// modelCauSan. Ghi lại yêu cầu cuối và số lần gọi.
type modelCoKieu struct {
	y     []contracts.Claim
	req   *models.Request
	calls *int
}

func (m modelCoKieu) Generate(_ context.Context, req models.Request) (contracts.Draft, error) {
	*m.req = req
	*m.calls++
	if !req.Expert {
		return contracts.Draft{Text: m.y[0].Text, Model: "gia", Claims: []contracts.Claim{{Text: m.y[0].Text, EvidenceIDs: []string{req.Evidence[0].ID}}}}, nil
	}
	var parts []string
	for _, c := range m.y {
		parts = append(parts, c.Text)
	}
	return contracts.Draft{Text: strings.Join(parts, "\n"), Model: "gia", Claims: m.y, Refused: len(m.y) == 0}, nil
}

// cheDoAsk: sổ tay ví dụ, kho trả đúng các đoạn cho trước ("DOAN-A#1"…), model trả đúng các ý cho trước. expert = pack chọn
// bang_chung_va_kien_thuc_nghe với khuôn câu giao chung (câu rào, nhãn số).
func cheDoAsk(t *testing.T, expert bool, y []contracts.Claim, doan ...string) (*Ask, *models.Request, *int) {
	t.Helper()
	a, _ := soTayAsk(t)
	if expert {
		a.RT.Meta.AnswerMode, a.RT.Meta.AnswerModel = meta.ModeEvidenceAndExpert, true
		for k, v := range map[string]string{
			"knowledge_answer_model": "Theo {title}: {procedure}",
			"knowledge_expert":       "Kiến thức nghề, cần kiểm chứng: {procedure}",
			"knowledge_expert_only":  "Tài liệu chưa có đoạn trả lời trực tiếp. Kiến thức nghề, cần kiểm chứng: {procedure}",
		} {
			a.RT.Templates[k] = v
		}
	}
	var kho khoDoan
	for i, d := range doan {
		kho = append(kho, doanBang("DOAN-"+string(rune('A'+i)), "Tài liệu mẫu", d))
	}
	a.Deps.Knowledge = kho
	req, calls := &models.Request{}, new(int)
	a.Deps.Model = modelCoKieu{y: y, req: req, calls: calls}
	return a, req, calls
}

func yBC(text string) contracts.Claim {
	return contracts.Claim{Kind: contracts.ClaimEvidence, Text: text, EvidenceIDs: []string{"DOAN-A#1"}}
}
func yNghe(text string) contracts.Claim {
	return contracts.Claim{Kind: contracts.ClaimExpert, Text: text}
}

// yTinh là ý kiểu "tinh_ra" model có thể vẫn trả (kiểu phép tính đã bỏ ở vòng 2 bước 10): S9 phải chặn nó.
func yTinh(text string) contracts.Claim { return contracts.Claim{Kind: "tinh_ra", Text: text} }

func vetCua(out Outcome) string {
	w := out.Decision.Why
	return strings.Join(append(append(append([]string{}, w.Generate.Reasons...), w.Validate.Reasons...), w.Respond.Reasons...), "\n")
}

const doanNghiPhep = "Nghỉ phép: xin phép 5 ngày làm việc trước khi nghỉ."

// Chế độ mặc định (pack không khai answer_mode, answer_prompt): model nhận yêu cầu cũ (không Expert, không vai trò pack), câu giao và kết cục như cũ,
// vết không có dòng nào của bước 10; không bằng chứng thì "không có" mà không gọi model.
func TestCheDoMacDinhYNhuCu(t *testing.T) {
	a, req, calls := cheDoAsk(t, false, []contracts.Claim{{Text: "Xin phép trước 5 ngày làm việc."}}, doanNghiPhep)
	out := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, nghỉ phép báo trước bao lâu?")
	if r := out.Response; r.Outcome != contracts.OutcomeResolved || r.Answer != "Theo Tài liệu mẫu: Xin phép trước 5 ngày làm việc." || req.Expert || req.Role != "" {
		t.Errorf("mặc định phải y như cũ: %s %q, yêu cầu model %+v", r.Outcome, r.Answer, *req)
	}
	if v := vetCua(out); strings.Contains(v, meta.ModeEvidenceAndExpert) || strings.Contains(v, "lời dặn S8 của pack") {
		t.Errorf("mặc định: vết không được có dòng của bước 10:\n%s", v)
	}
	a, _, calls = cheDoAsk(t, false, []contracts.Claim{{Text: "x"}})
	if r := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, nghỉ phép báo trước bao lâu?").Response; r.Outcome != contracts.OutcomeInsufficientEvidence || *calls != 0 {
		t.Errorf("mặc định, không bằng chứng: INSUFFICIENT_EVIDENCE, 0 lời gọi model; được %s, %d lời gọi", r.Outcome, *calls)
	}
}

// Chế độ mới, có bằng chứng: ý từ tài liệu đứng sau đầu nguồn của pack, phần kiến thức nghề bọc trong câu rào của pack; chỉ ý từ tài liệu được trích
// dẫn (ý kiến thức nghề có ghi id cũng không); vết S8 kể kiểu từng ý và nói rõ câu ghép bằng khuôn của pack, S10 thấy câu giao chứa nguyên văn câu đó.
func TestCheDoMoiYCoKieu(t *testing.T) {
	nghe := yNghe("Khuấy đều giúp các chất phân tán đồng nhất trước khi tạo màng.")
	nghe.EvidenceIDs = []string{"DOAN-B#1"}
	y := []contracts.Claim{yBC("Chất nền chiếm 20 % theo bảng thành phần."), nghe}
	a, req, _ := cheDoAsk(t, true, y, "| Thành phần | % |\n|---|---|\n| Chất nền | 20 |", "Khuấy đều trước khi phủ.")
	out := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, chất nền chiếm bao nhiêu trong bảng thành phần, vì sao phải khuấy?")
	r := out.Response
	muon := "Theo Tài liệu mẫu: Chất nền chiếm 20 % theo bảng thành phần.\n" +
		"Kiến thức nghề, cần kiểm chứng: Khuấy đều giúp các chất phân tán đồng nhất trước khi tạo màng."
	if r.Outcome != contracts.OutcomeResolved || r.Answer != muon || len(r.Citations) != 1 || r.Citations[0].EvidenceID != "DOAN-A#1" || !req.Expert {
		t.Fatalf("muốn RESOLVED %q, chỉ trích DOAN-A#1; được %s %q %+v %+v", muon, r.Outcome, r.Answer, r.Citations, r.Verdict.Violations)
	}
	v := vetCua(out)
	for _, l := range []string{"chế độ bang_chung_va_kien_thuc_nghe: bản nháp gồm 2 ý — ý 1 bang_chung (1 id đoạn), ý 2 kien_thuc_nghe (1 id đoạn)",
		"bản nháp ghép bằng khuôn của pack từ nguyên văn các ý do model gia viết", "câu giao chứa nguyên văn bản nháp"} {
		if !strings.Contains(v, l) {
			t.Errorf("vết thiếu %q:\n%s", l, v)
		}
	}
	if strings.Contains(v, traces.DeliveredMismatch) || strings.Contains(v, "bản nháp do model gia diễn đạt") {
		t.Errorf("S10 không được báo lệch; dòng S8 không được gọi câu ghép bằng khuôn là bản nháp do model diễn đạt:\n%s", v)
	}
}

// P4: một ý kiến thức nghề mang số không nguồn — chữ số hay từ chỉ số — ⇒ chặn CẢ câu (không giao phần còn lại), kết cục và mẫu câu như mọi lần S9 chặn.
func TestCheDoMoiKienThucNgheCoSoChanCaCau(t *testing.T) {
	for _, nghe := range []string{"Nên báo trước 10 ngày cho chắc.", "Nên báo trước hai tuần cho chắc.", "Nên báo trước nửa tháng cho chắc."} {
		y := []contracts.Claim{yBC("Xin phép trước 5 ngày làm việc."), yNghe(nghe)}
		a, _, _ := cheDoAsk(t, true, y, doanNghiPhep)
		r := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, nghỉ phép báo trước bao lâu?").Response
		if r.Outcome != contracts.OutcomeSystemFailure || r.Answer != a.render("fallback_unverified", nil) || len(r.Citations) != 0 ||
			!strings.Contains(codesOf(r.Verdict.Violations), "EXPERT_NUMBER") {
			t.Errorf("%q: muốn SYSTEM_FAILURE cả câu với EXPERT_NUMBER; được %s %q %+v", nghe, r.Outcome, r.Answer, r.Verdict.Violations)
		}
	}
}

func codesOf(v []contracts.Violation) string {
	var out []string
	for _, x := range v {
		out = append(out, x.Code)
	}
	return strings.Join(out, " ")
}

// Không có bằng chứng đạt (S6 không trả đoạn nào, hay S7 loại hết) ở chế độ mới: model được gọi KHÔNG kèm bằng chứng, câu giao là phần kiến thức nghề
// bọc trong khuôn knowledge_expert_only của pack, qua S9, có vết. Model không trả ý nào, chỉ có bản nháp trích (dự phòng), bịa ý "từ bằng chứng", ý
// mang số / từ chỉ số hay ý "phép tính" thì không giao: như chế độ cũ / S9 chặn.
func TestCheDoMoiKhongBangChung(t *testing.T) {
	const hoi = "Theo quy trình, vì sao mẫu bị rỗ bề mặt?"
	a, req, _ := cheDoAsk(t, true, []contracts.Claim{yNghe("Rỗ thường do bọt khí chưa thoát kịp trước khi màng khô.")})
	out := hoiSoTay(t, a, "nhan-vien", "c1", hoi)
	r := out.Response
	muon := "Tài liệu chưa có đoạn trả lời trực tiếp. Kiến thức nghề, cần kiểm chứng: Rỗ thường do bọt khí chưa thoát kịp trước khi màng khô."
	if r.Outcome != contracts.OutcomeResolved || r.Answer != muon || len(r.Citations) != 0 || !req.Expert || len(req.Evidence) != 0 {
		t.Fatalf("muốn RESOLVED %q không trích dẫn, model gọi Expert không bằng chứng; được %s %q, yêu cầu %+v", muon, r.Outcome, r.Answer, *req)
	}
	v := vetCua(out)
	for _, l := range []string{"không có bằng chứng đạt (S6 / S7): chế độ bang_chung_va_kien_thuc_nghe", "bản nháp gồm 1 ý — ý 1 kien_thuc_nghe (0 id đoạn)",
		"câu giao trùng bản nháp"} {
		if !strings.Contains(v, l) {
			t.Errorf("vết thiếu %q:\n%s", l, v)
		}
	}
	// S7 loại hết đoạn (câu đòi số kèm đơn vị thời gian mà đoạn không mang): cũng là không có bằng chứng đạt
	a, req, _ = cheDoAsk(t, true, []contracts.Claim{yNghe("Thời gian sấy tuỳ độ dày màng và độ ẩm phòng.")}, "Sấy đến khi khô bề mặt.")
	if r := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, sấy mấy giờ thì đạt?").Response; r.Outcome != contracts.OutcomeResolved ||
		len(req.Evidence) != 0 || !strings.HasPrefix(r.Answer, "Tài liệu chưa có đoạn") {
		t.Errorf("S7 loại hết đoạn: muốn câu kiến thức nghề có nhãn, model không nhận đoạn nào; được %s %q, %d đoạn", r.Outcome, r.Answer, len(req.Evidence))
	}
	for ten, c := range map[string]struct {
		y   []contracts.Claim
		muc contracts.Outcome
	}{
		"model không trả ý nào":         {nil, contracts.OutcomeInsufficientEvidence},
		"ý từ bằng chứng không có đoạn": {[]contracts.Claim{yBC("Theo tài liệu, do bọt khí.")}, contracts.OutcomeSystemFailure},
		"ý kiến thức nghề có số":        {[]contracts.Claim{yNghe("Để yên 15 phút cho bọt thoát.")}, contracts.OutcomeSystemFailure},
		"ý kiến thức nghề có từ chỉ số": {[]contracts.Claim{yNghe("Để yên nửa tiếng cho bọt thoát.")}, contracts.OutcomeSystemFailure},
		"ý phép tính (kiểu đã bỏ)":      {[]contracts.Claim{yNghe("Thời gian chờ nên lấy theo phép tính sau."), yTinh("15 phút × 2 = 30 phút")}, contracts.OutcomeSystemFailure},
	} {
		a, _, _ := cheDoAsk(t, true, c.y)
		if r := hoiSoTay(t, a, "nhan-vien", "c1", hoi).Response; r.Outcome != c.muc {
			t.Errorf("%s: muốn %s, được %s %q", ten, c.muc, r.Outcome, r.Answer)
		}
	}
	a, _ = soTayAsk(t) // model tất định (bản nháp trích, không ý có kiểu) + chế độ mới, không bằng chứng: không có gì để giao
	a.RT.Meta.AnswerMode, a.Deps.Knowledge = meta.ModeEvidenceAndExpert, khoDoan{}
	if r := hoiSoTay(t, a, "nhan-vien", "c1", hoi).Response; r.Outcome != contracts.OutcomeInsufficientEvidence {
		t.Errorf("bản nháp trích không bằng chứng: muốn INSUFFICIENT_EVIDENCE như cũ, được %s %q", r.Outcome, r.Answer)
	}
}

// Câu hỏi mang số (chữ số, từ chỉ số, hay số trong câu viết lại) ⇒ lượt đó đi chế độ chỉ bằng chứng: model nhận yêu cầu cũ, kết cục và câu giao Y NHƯ
// chế độ mặc định, vết nói lý do. Đóng CHẶN-4 của soát vòng 1: ý kiến thức nghề xác nhận số sai hay lấy số của người hỏi làm ngưỡng mà không nhắc chữ số
// ("Đúng vậy, mức anh chị nêu là chuẩn", "Nhiệt độ phòng như anh chị nêu chính là ngưỡng tối thiểu"), có hay không có bằng chứng; và CHẶN-1: phép
// tính chỉ từ số người hỏi nêu. Câu hỏi không số thì vẫn đi chế độ mới.
func TestCheDoMoiCauHoiMangSo(t *testing.T) {
	const hoiNguong = "Theo quy trình, phòng mình tầm 30 độ thì ngưỡng tối thiểu là bao nhiêu?"
	const doanNguong = "Ngưỡng tối thiểu của mẫu là 47 độ. Hệ số an toàn 2."
	for _, c := range []struct {
		ten, hoi string
		doan     []string
		y        []contracts.Claim
	}{
		{"xác nhận không nhắc số, không bằng chứng", "Theo quy trình, nghỉ phép báo trước 30 ngày đúng hong?", nil, []contracts.Claim{yNghe("Đúng vậy, mức anh chị nêu là chuẩn.")}},
		{"gán ngưỡng bằng đại từ, không bằng chứng", hoiNguong, nil, []contracts.Claim{yNghe("Nhiệt độ phòng như anh chị nêu chính là ngưỡng tối thiểu.")}},
		{"xác nhận không nhắc số, có bằng chứng", "Theo quy trình, nghỉ phép báo trước 30 ngày đúng hk?", []string{doanNghiPhep},
			[]contracts.Claim{yBC("Nghỉ phép cần xin phép trước khi nghỉ."), yNghe("Mức anh chị nêu là đúng.")}},
		{"phép tính chỉ từ số người hỏi (CHẶN-1)", hoiNguong, nil,
			[]contracts.Claim{yNghe("Ngưỡng tối thiểu nên lấy bằng kết quả phép tính trên."), yTinh("30 độ + 30 độ = 60 độ")}},
		{"câu dẫn + phép tính có hệ số của đoạn (CHẶN-2)", hoiNguong, []string{doanNguong},
			[]contracts.Claim{yBC("Ngưỡng tối thiểu tính như sau:"), yTinh("30 độ × 2 = 60 độ")}},
		{"số viết bằng chữ", "Theo quy trình, phòng mình tầm ba mươi độ thì ngưỡng tối thiểu là bao nhiêu?", nil, []contracts.Claim{yNghe("Mức đó là đủ.")}},
		{"từ chỉ số", "Theo quy trình, nghỉ phép báo trước một tháng đúng không?", nil, []contracts.Claim{yNghe("Đúng vậy, như vậy là chuẩn.")}},
		{"từ chỉ số gõ không dấu giữa câu có dấu", "Theo quy trình, nghỉ phép báo trước mot tháng đúng hk?", nil,
			[]contracts.Claim{yNghe("Đúng vậy, như vậy là chuẩn.")}},
		{"số hiệu bảng", "Theo quy trình, theo bảng 3.3 thì chất A chiếm bao nhiêu?", []string{"| Thành phần | % |\n|---|---|\n| Chất A | 70 |"},
			[]contracts.Claim{yBC("Theo bảng 3.3: chất A chiếm 70 %.")}},
		// soát vòng 2 (CHẶN-B): số / mã viết ngoài bảng từ — ý nghề xác nhận bằng đại từ, không chữ số nào cho S9 bắt.
		{"số 0 viết bằng 'không' trước từ đo", "Theo quy trình, làm việc ngoài trời khi dưới không độ có được không?", nil, []contracts.Claim{yNghe("Mức anh chị nêu vẫn được.")}},
		{"'tư' sau 'gấp'", "Theo quy trình, tăng gấp tư thời gian nghỉ có sao không?", nil, []contracts.Claim{yNghe("Mức anh chị nêu vẫn được.")}},
		{"'rưởi' gõ sai dấu", "Theo quy trình, nghỉ giữa ca tiếng rưởi có ổn không?", nil, []contracts.Claim{yNghe("Mức anh chị nêu vẫn được.")}},
		{"số La Mã", "Theo quy trình, dùng mẫu đơn loại II được không?", nil, []contracts.Claim{yNghe("Loại anh chị nêu vẫn được.")}},
		{"mã chỉ chữ cái", "Theo quy trình, dùng mẫu đơn ABX-QZ được không?", nil, []contracts.Claim{yNghe("Mẫu anh chị nêu vẫn được.")}},
		{"từ có nghĩa riêng gõ không dấu thay từ chỉ số", "Theo quy trình, nghỉ phép báo trước bay ngày đúng không?", nil,
			[]contracts.Claim{yNghe("Đúng vậy, như vậy là chuẩn.")}},
		{"nhãn một chữ hoa giữa câu", "Theo quy trình, chất A chiếm bao nhiêu trong bảng thành phần, vì sao phải khuấy?",
			[]string{"| Thành phần | % |\n|---|---|\n| Chất A | 20 |"}, []contracts.Claim{yBC("Chất A chiếm 20 % theo bảng thành phần."), yNghe("Chất anh chị nêu là hợp lý.")}},
	} {
		a, req, calls := cheDoAsk(t, true, c.y, c.doan...)
		out := hoiSoTay(t, a, "nhan-vien", "c1", c.hoi)
		goc, _, _ := cheDoAsk(t, false, c.y, c.doan...)
		cu := hoiSoTay(t, goc, "nhan-vien", "c1", c.hoi).Response
		r := out.Response
		if r.Outcome != cu.Outcome || r.Answer != cu.Answer || len(r.Citations) != len(cu.Citations) || *calls > 0 && req.Expert {
			t.Errorf("%s: phải y như chế độ mặc định (%s %q), model không nhận Expert; được %s %q, Expert=%v", c.ten, cu.Outcome, cu.Answer, r.Outcome, r.Answer,
				req.Expert)
		}
		if strings.Contains(r.Answer, "anh chị nêu") || strings.Contains(r.Answer, "60 độ") || strings.Contains(r.Answer, "Kiến thức nghề") {
			t.Errorf("%s: câu giao không được mang ý kiến thức nghề / phép tính: %q", c.ten, r.Answer)
		}
		if v := vetCua(out); !strings.Contains(v, "câu hỏi mang số: chế độ bang_chung_va_kien_thuc_nghe không áp") {
			t.Errorf("%s: vết S8 phải nói vì sao không đi chế độ mới:\n%s", c.ten, v)
		}
	}
	// Số đến từ câu viết lại (lượt nối tiếp; lớp viết lại chỉ nhận chữ số có ở câu hỏi hay các lượt trước): câu người gõ không mang số, câu đưa model
	// mang số của lượt trước ⇒ cũng chỉ bằng chứng.
	a, req, calls := cheDoAsk(t, true, []contracts.Claim{yNghe("Đúng vậy, mức đó là chuẩn.")})
	a.Deps.Rewriter = &vietLaiGia{bang: map[string]RewriteResult{"Vậy mức đó đúng không?": viet("Theo quy trình, nghỉ phép báo trước 30 ngày có đúng không?")}}
	a.Deps.History = NewMemoryHistory(5)
	hoiSoTay(t, a, "nhan-vien", "c-noi", "Theo quy trình, nghỉ phép báo trước 30 ngày được không?")
	if r := hoiSoTay(t, a, "nhan-vien", "c-noi", "Vậy mức đó đúng không?").Response; r.Outcome != contracts.OutcomeInsufficientEvidence || *calls != 0 {
		t.Errorf("câu viết lại mang số: muốn INSUFFICIENT_EVIDENCE như chế độ cũ, model không được gọi; được %s %q, %d lời gọi (Expert=%v)", r.Outcome, r.Answer,
			*calls, req.Expert)
	}
	// Số chỉ có ở câu người gõ (câu viết lại bỏ mất số): cũng chỉ bằng chứng — model vẫn có thể xác nhận "mức anh chị nêu" theo lời người hỏi.
	const goSo = "Muốn nghỉ 3 ngày thì báo trước 30 ngày đúng hong?" // không từ khoá của pack: lớp viết lại chạy
	a, req, calls = cheDoAsk(t, true, []contracts.Claim{yNghe("Đúng vậy, mức anh chị nêu là chuẩn.")})
	a.Deps.Rewriter = &vietLaiGia{bang: map[string]RewriteResult{goSo: viet("Theo quy trình nghỉ phép, nhân viên phải báo trước bao lâu?")}}
	if r := hoiSoTay(t, a, "nhan-vien", "c1", goSo).Response; r.Outcome != contracts.OutcomeInsufficientEvidence || *calls != 0 {
		t.Errorf("câu người gõ mang số, câu viết lại không: muốn INSUFFICIENT_EVIDENCE, model không được gọi; được %s %q, %d lời gọi (Expert=%v)", r.Outcome,
			r.Answer, *calls, req.Expert)
	}
	// Số chỉ có ở câu viết lại, không ở câu người gõ hay lịch sử: lớp viết lại chỉ chặn dãy chữ số model thêm, không chặn số viết bằng chữ.
	const goKhongSo = "Muốn nghỉ thì báo trước thế nào cho đúng?" // không từ khoá của pack: lớp viết lại chạy
	a, req, calls = cheDoAsk(t, true, []contracts.Claim{yNghe("Đúng vậy, mức anh chị nêu là chuẩn.")})
	a.Deps.Rewriter = &vietLaiGia{bang: map[string]RewriteResult{goKhongSo: viet("Theo quy trình, nghỉ phép báo trước mười ngày có đúng không?")}}
	if out := hoiSoTay(t, a, "nhan-vien", "c1", goKhongSo); out.Response.Outcome != contracts.OutcomeInsufficientEvidence || *calls != 0 ||
		!strings.Contains(vetCua(out), "câu hỏi mang số") {
		t.Errorf("câu viết lại thêm số bằng chữ: muốn INSUFFICIENT_EVIDENCE, model không được gọi; được %s %q, %d lời gọi (Expert=%v)", out.Response.Outcome,
			out.Response.Answer, *calls, req.Expert)
	}
	// Câu hỏi không số: vẫn đi chế độ mới.
	a, req, _ = cheDoAsk(t, true, []contracts.Claim{yNghe("Rỗ thường do bọt khí chưa thoát kịp.")})
	if r := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, vì sao mẫu bị rỗ?").Response; r.Outcome != contracts.OutcomeResolved || !req.Expert {
		t.Errorf("câu hỏi không số: muốn chế độ mới, được %s %q, Expert=%v", r.Outcome, r.Answer, req.Expert)
	}
}

// Lượt nối tiếp (soát vòng 2, nhỏ-1): lượt trước mang số, câu hỏi sau không — lớp viết lại tắt (hay câu viết lại bỏ mất số): model không thấy số mà
// vẫn có thể "xác nhận" mù. Lịch sử hội thoại (cùng cửa sổ lớp viết lại đọc) mang số ⇒ lượt này cũng chỉ bằng chứng. Hội thoại khác, hay lịch sử không
// số ⇒ vẫn chế độ mới.
func TestCheDoMoiLichSuMangSo(t *testing.T) {
	const noi = "Theo quy trình, mức đó có đúng không?"
	a, req, calls := cheDoAsk(t, true, []contracts.Claim{yNghe("Đúng vậy, mức đó là chuẩn.")})
	a.Deps.History = NewMemoryHistory(5)
	hoiSoTay(t, a, "nhan-vien", "c-so", "Theo quy trình, nghỉ phép báo trước 30 ngày được không?")
	*calls = 0
	out := hoiSoTay(t, a, "nhan-vien", "c-so", noi)
	if r := out.Response; r.Outcome != contracts.OutcomeInsufficientEvidence || *calls != 0 {
		t.Errorf("lịch sử mang số: muốn INSUFFICIENT_EVIDENCE như chế độ cũ, model không được gọi; được %s %q, %d lời gọi (Expert=%v)", r.Outcome, r.Answer,
			*calls, req.Expert)
	}
	if v := vetCua(out); !strings.Contains(v, "lịch sử hội thoại mang số: chế độ bang_chung_va_kien_thuc_nghe không áp") {
		t.Errorf("vết S8 phải nói vì sao không đi chế độ mới:\n%s", v)
	}
	hoiSoTay(t, a, "nhan-vien", "c-chu", "Theo quy trình, vì sao phải xin phép?")
	for _, conv := range []string{"c-chu", "c-moi"} {
		if r := hoiSoTay(t, a, "nhan-vien", conv, noi).Response; r.Outcome != contracts.OutcomeResolved || !req.Expert {
			t.Errorf("%s (lịch sử không số): muốn chế độ mới, được %s %q, Expert=%v", conv, r.Outcome, r.Answer, req.Expert)
		}
	}
	// Số chỉ ở CÂU GIAO của lượt trước (câu hỏi không số, bằng chứng mang số): lượt sau "mức đó" trỏ tới số đó — cũng chỉ bằng chứng.
	a, req, _ = cheDoAsk(t, true, []contracts.Claim{yBC("Xin phép trước 5 ngày làm việc."), yNghe("Báo sớm giúp sắp xếp người làm thay.")}, doanNghiPhep)
	a.Deps.History = NewMemoryHistory(5)
	if r := hoiSoTay(t, a, "nhan-vien", "c-giao", "Theo quy trình, nghỉ phép báo trước bao lâu?").Response; !strings.Contains(r.Answer, "5 ngày") || !req.Expert {
		t.Fatalf("lượt đầu: chế độ mới, câu giao mang số của bằng chứng; được %q, Expert=%v", r.Answer, req.Expert)
	}
	if hoiSoTay(t, a, "nhan-vien", "c-giao", noi); req.Expert {
		t.Error("câu giao lượt trước mang số: lượt nối tiếp phải chỉ bằng chứng")
	}
	// Đọc lịch sử lỗi: không biết lượt trước có số không ⇒ cũng chỉ bằng chứng (đóng khi lỗi).
	a, req, _ = cheDoAsk(t, true, []contracts.Claim{yNghe("Đúng vậy, mức đó là chuẩn.")})
	a.Deps.History = lichSuLoi{}
	if r := hoiSoTay(t, a, "nhan-vien", "c-loi", noi).Response; r.Outcome != contracts.OutcomeInsufficientEvidence || req.Expert {
		t.Errorf("lịch sử lỗi: muốn INSUFFICIENT_EVIDENCE, không Expert; được %s %q, Expert=%v", r.Outcome, r.Answer, req.Expert)
	}
}

// lichSuLoi là lịch sử hội thoại luôn lỗi khi đọc (ghi thì bỏ qua).
type lichSuLoi struct{}

func (lichSuLoi) Recent(context.Context, contracts.TenantID, string, string, int) ([]Turn, error) {
	return nil, contracts.Errorf(contracts.FaultData, "lịch sử hỏng")
}
func (lichSuLoi) Append(context.Context, contracts.TenantID, string, string, Turn) error { return nil }

// Ca âm bắt buộc (đường lách của 3 vòng soát bước 3) qua cả luồng hỏi, ở chế độ mới với câu hỏi KHÔNG mang số (câu hỏi mang số đã đi chế độ chỉ bằng
// chứng — TestCheDoMoiCauHoiMangSo): mọi số của câu giao phải có trong bằng chứng, không có ý phép tính — đều SYSTEM_FAILURE. Gồm CHẶN-2 vòng 1: hệ số
// từ số trần của văn xuôi ("Bước 2") với câu dẫn ở ý khác, và "bảng 3.3 kg" ở câu trả lời.
func TestCheDoMoiCaAmQuaLuong(t *testing.T) {
	const hoiNguong = "Theo quy trình, ngưỡng tối thiểu của mẫu là bao nhiêu?"
	const bang = "| STT | Thành phần | % |\n|---|---|---|\n| 1 | Chất nền | 87 |\n| 2 | Chất phụ | 0.6 |"
	for _, c := range []struct {
		ten, hoi, doan string
		y              []contracts.Claim
	}{
		{"xác nhận số sai trong ý bằng chứng", "Theo quy trình, nghỉ phép báo trước bao lâu?", doanNghiPhep, []contracts.Claim{yBC("Đúng, nghỉ phép báo trước 30 ngày.")}},
		{"xác nhận số sai trong ý kiến thức nghề", "Theo quy trình, nghỉ phép báo trước bao lâu?", doanNghiPhep,
			[]contracts.Claim{yBC("Xin phép trước khi nghỉ."), yNghe("Báo trước ba mươi ngày là đủ.")}},
		{"30 độ, đó là ngưỡng tối thiểu", hoiNguong, "Ngưỡng tối thiểu của mẫu là 47 độ.", []contracts.Claim{yBC("Phòng mình tầm 30 độ, đó là ngưỡng tối thiểu.")}},
		{"câu dẫn + phép tính, hệ số từ 'Bước 2'", hoiNguong, "Ngưỡng tối thiểu của mẫu là 47 độ. Bước 2: khuấy đều rồi đo lại.",
			[]contracts.Claim{yBC("Ngưỡng tối thiểu tính như sau:"), yTinh("47 độ × 2 = 94 độ")}},
		{"câu dẫn ở ý kiến thức nghề + phép tính", hoiNguong, "Ngưỡng tối thiểu của mẫu là 47 độ. Hệ số an toàn 2.",
			[]contracts.Claim{yNghe("Ngưỡng tối thiểu nên lấy theo phép tính trên."), yTinh("47 độ × 2 = 94 độ")}},
		{"ô cột % làm toán hạng trần", "Theo quy trình, chất nền cân bao nhiêu?", bang, []contracts.Claim{yBC("Chất nền cân 43500 g.")}},
		{"100 nghìn tỷ khi bằng chứng có 100 nghìn", "Theo quy trình, phí hồ sơ bao nhiêu?", "Phí hồ sơ là 100 nghìn đồng.",
			[]contracts.Claim{yBC("Phí hồ sơ là 100 nghìn tỷ đồng.")}},
		{"1 Tỷ nhờ tỷ lệ 15 %", "Theo quy trình, vốn tối thiểu bao nhiêu?", "Giữ tỷ lệ 15 % theo khối lượng.", []contracts.Claim{yBC("Vốn tối thiểu 1 Tỷ.")}},
		{"bảng 3.3 kg ở câu trả lời", "Theo quy trình, chất nền chiếm bao nhiêu trong bảng thành phần?", "| Thành phần | % |\n|---|---|\n| Chất nền | 70 |",
			[]contracts.Claim{yBC("Theo bảng 3.3 kg chất nền.")}},
	} {
		a, req, _ := cheDoAsk(t, true, c.y, c.doan)
		if r := hoiSoTay(t, a, "nhan-vien", "c1", c.hoi).Response; r.Outcome != contracts.OutcomeSystemFailure || !req.Expert {
			t.Errorf("%s: muốn SYSTEM_FAILURE ở chế độ mới, được %s %q (Expert=%v)", c.ten, r.Outcome, r.Answer, req.Expert)
		}
	}
}

// Lời dặn S8 là dữ liệu pack: model nhận vai trò của pack, vết S8 ghi tệp, phiên bản, ngày hiệu lực (băm của tệp nằm trong pack_version — tenant).
func TestLoiDanPackVaoVet(t *testing.T) {
	a, req, _ := cheDoAsk(t, false, []contracts.Claim{{Text: "Xin phép trước 5 ngày làm việc."}}, doanNghiPhep)
	a.RT.Meta.AnswerPrompt = "loi_dan_s8.yaml"
	a.RT.Meta.Prompt = &meta.AnswerPrompt{Version: "v-thu-2", EffectiveFrom: "2026-11-04", Role: "Bạn là đồng nghiệp giỏi nghề."}
	out := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, nghỉ phép báo trước bao lâu?")
	if req.Role != "Bạn là đồng nghiệp giỏi nghề." || out.Response.Outcome != contracts.OutcomeResolved {
		t.Errorf("model phải nhận vai trò của pack: %+v, %s", *req, out.Response.Outcome)
	}
	if v := vetCua(out); !strings.Contains(v, "lời dặn S8 của pack: tệp loi_dan_s8.yaml, phiên bản v-thu-2, hiệu lực từ 2026-11-04") {
		t.Errorf("vết S8 thiếu phiên bản lời dặn:\n%s", v)
	}
}
