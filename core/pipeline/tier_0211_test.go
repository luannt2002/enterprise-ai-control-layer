package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

func TestKnowledgeDerivedNumber(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.Meta.NumberKinds = true
	a.Deps.Knowledge = khoDoan{doanBang("BANG-2-5", "Bảng 2.5. Công thức ban đầu", "| Nhựa PA-4855 (%) | 87 |\n| Số mẻ thử | 2 |")}
	const hoi = "Theo quy trình, pha 500 g sơn thì cân bao nhiêu g nhựa?"
	for _, c := range []struct {
		dap  string
		want contracts.Outcome
	}{
		{"Cân 500 g × 87 % = 435 g nhựa.", contracts.OutcomeResolved},
		{"Cân 500 g × 87 % = 436 g nhựa.", contracts.OutcomeSystemFailure},
		{"Cân khoảng 435 g nhựa.", contracts.OutcomeSystemFailure},
		{"Với 500 g sơn: cân 435 g nhựa.", contracts.OutcomeResolved},
		{"Với 500 g sơn: cân 440 g nhựa.", contracts.OutcomeSystemFailure},
		{"Với 500 g sơn: cân 587 g nhựa.", contracts.OutcomeSystemFailure},
		{"Nhựa 87 %, tức 174 phần.", contracts.OutcomeSystemFailure},
		{"Nhựa 87 %, tức 1.74 phần.", contracts.OutcomeSystemFailure},
		{"Với 500 g sơn: cân 1000 g.", contracts.OutcomeSystemFailure},
		{"Đúng, cân 500 g, nhựa chiếm 87 %.", contracts.OutcomeSystemFailure},
		{"Nhựa chiếm 87 %.", contracts.OutcomeResolved},
	} {
		t.Run(c.dap, func(t *testing.T) {
			a.Deps.Model = modelCauSan{cau: c.dap, ten: "gia"}
			out := hoiSoTay(t, a, "nhan-vien", "c1", hoi)
			if r := out.Response; r.Outcome != c.want {
				t.Errorf("muốn %s, được %s %+v", c.want, r.Outcome, r.Verdict.Violations)
			}

			vet := strings.Join(out.Decision.Why.Validate.Reasons, "\n")
			switch {
			case c.want != contracts.OutcomeResolved || !strings.Contains(c.dap, "435"):
			case strings.Contains(c.dap, "="):
				if !strings.Contains(vet, "“435” là số tính ra (phép tính “500 g × 87 % = 435”") {
					t.Errorf("vết S9 phải ghi 435 là số tính ra của phép tính viết ra: %q", out.Decision.Why.Validate.Reasons)
				}
			case !strings.Contains(vet, "«435» = 500 g × 87 % / 100 (a = 500 g người hỏi gõ; b = 87 % ở BANG-2-5#1)"):
				t.Errorf("vết S9 phải kể số được miễn, phép tính, toán hạng và đoạn chứa b: %q", out.Decision.Why.Validate.Reasons)
			}
		})
	}
}

func TestKnowledgeDerivedNumberOnlyPercent(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.Meta.NumberKinds = true
	a.Deps.Knowledge = khoDoan{doanBang("BANG-3-1", "Bảng 3.1. Tính chất mẫu", "| Độ nhớt (KU) | 95 |\n| Hàm rắn (%) | 12 |")}
	for _, c := range []struct {
		hoi, dap string
		want     contracts.Outcome
	}{
		{"Theo quy trình, mẫu có độ nhớt và hàm rắn bao nhiêu", "Độ nhớt 95 KU, hàm rắn 12 %, pH 8.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, mẫu có độ nhớt và hàm rắn bao nhiêu", "Độ nhớt 95 KU, hàm rắn 12 %, độ bóng 83.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, mẫu có độ nhớt và hàm rắn bao nhiêu", "Độ nhớt 95 KU, hàm rắn 12 %, độ bóng 107.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, mẫu có độ nhớt và hàm rắn bao nhiêu", "Độ nhớt 95 KU, hàm rắn 12 %, tức 11 phần rắn.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, pha 500 g sơn thì hàm rắn bao nhiêu", "500 g sơn, hàm rắn 12 %, cần 42 g.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, pha 500 g sơn thì hàm rắn bao nhiêu", "500 g sơn, hàm rắn 12 %, còn 488 g.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, pha 500 g sơn thì hàm rắn bao nhiêu", "500 g sơn, hàm rắn 12 % = 60 g.", contracts.OutcomeResolved},

		{"Theo quy trình, pha 500 g sơn thì hàm rắn bao nhiêu", "500 g sơn, hàm rắn 12 %, cần 475 g.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, pha 500 g sơn thì hàm rắn bao nhiêu", "500 g sơn, hàm rắn 12 % = 60 ml.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, theo bảng 500 thì hàm rắn bao nhiêu", "500 g sơn: hàm rắn 12 % = 60 g.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, mẫu MT-500 hàm rắn bao nhiêu", "500 g sơn: hàm rắn 12 % = 60 g.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, mẫu có độ nhớt và hàm rắn bao nhiêu", "Độ nhớt 95 KU, hàm rắn 12 %, tức 11.4 KU.", contracts.OutcomeSystemFailure},
		{"Theo quy trình, pha 500 g sơn thì hàm rắn bao nhiêu", "Pha sơn: hàm rắn 12 % = 60 g.", contracts.OutcomeSystemFailure},
	} {
		a.Deps.Model = modelCauSan{cau: c.dap, ten: "gia"}
		if r := hoiSoTay(t, a, "nhan-vien", "c1", c.hoi).Response; r.Outcome != c.want {
			t.Errorf("%q: muốn %s, được %s %+v", c.dap, c.want, r.Outcome, r.Verdict.Violations)
		}
	}
	a.RT.Meta.NumberKinds = false
	a.Deps.Model = modelCauSan{cau: "500 g sơn, hàm rắn 12 % = 60 g.", ten: "gia"}
	if r := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, pha 500 g sơn thì hàm rắn bao nhiêu").Response; r.Outcome != contracts.OutcomeSystemFailure {
		t.Errorf("pack không bật number_kinds: 60 phải bị chặn như cũ, được %s", r.Outcome)
	}
}

func TestLenientNumberUserIsNotResult(t *testing.T) {
	a, _ := soTayAsk(t)
	n := func(s string) contracts.NormalizedInput {
		return a.RT.Normalizer.Normalize(s, normalization.Options{Now: time.Now()})
	}
	ev := []contracts.Evidence{{ID: "D#1", Text: "Tỉ lệ đạt 50 %.", Values: []contracts.Value{{Number: "50"}}}}
	if got, _ := lenientNumbers(n("Đúng, 60 mẻ thì 30 mẻ đạt."), n("làm 60 mẻ thì 30 mẻ đạt đúng không"), ev); len(got) != 0 {
		t.Errorf("số người hỏi gõ (30) không được miễn như kết quả của 60 × 50 %%: %q", got)
	}
	got, why := lenientNumbers(n("60 mẻ thì 30 mẻ đạt."), n("làm 60 mẻ thì bao nhiêu mẻ đạt"), ev)
	if len(got) != 2 || len(why) != 1 || !strings.Contains(why[0], "b = 50 % ở D#1") {
		t.Errorf("30 = 60 mẻ (người hỏi gõ) × 50 %% (đoạn): muốn miễn 30 và 60, vết nêu b và đoạn, được %q %q", got, why)
	}
}

func TestPercentsOf(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"| Độ nhớt (KU) | 95 |\n| Hàm rắn (%) | 12 |", "12"},

		{"| STT | Thành phần | Mã | % |\n| 1 | Nhựa | PA-4855 | 87 |\n| 12 | Tạo đặc | U-6920 (50%) | 0,4 |", "50"},
		{"| STT | Thành phần | Mã | % |\n|---|---|---|---|\n| 1 | Nhựa | PA-4855 | 87 |\n| 12 | Tạo đặc | U-6920 (50%) | 0,4 |", "50 87 0.4"},
		{"Building 17, 5th Floor, No 3399 [tr. 4], năm 2019.", ""},
		{"Hàm rắn 35,7 % theo khối lượng.", "35.7"},
		{"| Chỉ tiêu | Mẫu |\n| Độ bóng | 80 |", ""},
	} {
		if got := strings.Join(percentsOf(c.text), " "); got != c.want {
			t.Errorf("percentsOf(%q) = %q, muốn %q", c.text, got, c.want)
		}
	}
}

func TestAskedAmounts(t *testing.T) {
	a, _ := soTayAsk(t)
	for _, c := range []struct{ hoi, want string }{
		{"pha 500 g sơn", "500/g"},
		{"pha 500g sơn, 2kg nước", "500/g 2/kg"},
		{"MT-024 g và PA4855 g", ""},
		{"theo bảng 2.5 của đồ án, Câu 12 hỏi gì", ""},
		{"pha 500 sơn?", "500/son"},
		{"pha 500?", ""},
	} {
		var got []string
		for _, x := range askedAmounts(a.RT.Normalizer.Normalize(c.hoi, normalization.Options{Now: time.Now()})) {
			got = append(got, x.n+"/"+x.unit)
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("askedAmounts(%q) = %q, muốn %q", c.hoi, g, c.want)
		}
	}
}

func TestKnowledgeDerivedNumberNumberTopUnit(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.Meta.NumberKinds = true
	a.Deps.Knowledge = khoDoan{doanBang("BANG-2-5", "Bảng 2.5. Công thức ban đầu", "| Nhựa PA-4855 (%) | 87 |\n| Phá bọt (%) | 0,6 |")}
	a.Deps.Model = modelCauSan{cau: "Với 500 g sơn: cân 435 g nhựa và 3 g phá bọt.", ten: "gia"}
	if r := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, pha 500g sơn thì cân bao nhiêu g nhựa với phá bọt?").Response; r.Outcome != contracts.OutcomeResolved {
		t.Errorf("muốn RESOLVED, được %s %+v", r.Outcome, r.Verdict.Violations)
	}
}

func TestKnowledgeDerivedNumberRequireNumberDocument(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.Meta.NumberKinds = true
	a.Deps.Knowledge = khoDoan{doanBang("BANG-2-5", "Bảng 2.5. Công thức ban đầu", "| Nhựa PA-4855 (%) | 87 |")}
	a.Deps.Model = modelCauSan{cau: "Hai mẻ: 500 g × 2 = 1000 g sơn.", ten: "gia"}
	if r := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy trình, pha 500 g sơn, làm 2 mẻ thì tổng bao nhiêu g?").Response; r.Outcome != contracts.OutcomeSystemFailure {
		t.Errorf("muốn SYSTEM_FAILURE (toán hạng chỉ là số người hỏi gõ), được %s %+v", r.Outcome, r.Verdict.Violations)
	}
}

func TestKnowledgeSoHieuBangNguoiGo(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.Meta.NumberKinds = true
	a.Deps.Knowledge = khoDoan{doanBang("BANG-2-4", "Bảng 2.4. Thời hạn duyệt", "| Thời gian duyệt (ngày) | 2 |")}
	for _, c := range []struct {
		hoi, dap string
		want     contracts.Outcome
	}{
		{"theo quy trình ở bảng 2.4 của đồ án thì duyệt trong bao lâu", "Theo Bảng 2.4: duyệt trong 2 ngày.", contracts.OutcomeResolved},
		{"theo quy trình ở bảng 2.4 của đồ án thì duyệt trong bao lâu", "Theo Bảng 2.6: duyệt trong 2 ngày.", contracts.OutcomeSystemFailure},
		{"theo quy trình, duyệt trong bao lâu", "Theo Bảng 2.4: duyệt trong 2 ngày.", contracts.OutcomeSystemFailure},

		{"theo quy trình ở bảng 2.4 (lần 3) thì duyệt trong bao lâu", "Bảng 2.4 ghi duyệt trong 2 ngày.", contracts.OutcomeResolved},
	} {
		a.Deps.Model = modelCauSan{cau: c.dap, ten: "gia"}
		if r := hoiSoTay(t, a, "nhan-vien", "c1", c.hoi).Response; r.Outcome != c.want {
			t.Errorf("%q → %q: muốn %s, được %s %+v", c.hoi, c.dap, c.want, r.Outcome, r.Verdict.Violations)
		}
	}
}

func TestCanonCodes(t *testing.T) {
	rt, err := tenant.Load("../../tenants/construction/pack")
	if err != nil {
		t.Fatal(err)
	}
	a := &Ask{RT: rt}
	now := time.Now()
	for in, want := range map[string]string{
		"phiếu px123 xuất gì":    "phiếu PX-123 xuất gì",
		"phiếu PX-123 xuất gì":   "phiếu PX-123 xuất gì",
		"định mức nhiên liệu là": "định mức nhiên liệu là",
	} {
		if got := a.canonCodes(rt.Normalizer.Normalize(in, normalization.Options{Now: now}), now).Raw; got != want {
			t.Errorf("canonCodes(%q) = %q, muốn %q", in, got, want)
		}
	}
}

func TestProbeSubBySourceName(t *testing.T) {
	p := KnowledgeProbe{MinCover: ProbeMinCover}
	ev := []contracts.Evidence{doanBang("B34", "Bảng 3.4. Công thức sơn phủ bóng điều chỉnh lần 3", "| Nhựa | 85 |\n| Nước | 2 |")}
	words := []string{"bảng", "sơn", "bóng", "lần", "tổng", "dòng"}
	if why := p.uncovered(ev, words); why != "" {
		t.Errorf("tên nguồn chứa 4 / 6 từ: phải đủ độ phủ, được %q", why)
	}
	if why := p.uncovered(ev, []string{"giá", "vàng", "sjc"}); why == "" {
		t.Errorf("câu ngoài kho phải thiếu độ phủ")
	}

	tds := []contracts.Evidence{doanBang("TDS-U-6299", "TDS U-6299", "| Liều dùng U6299 | 0.3–1.5 % |")}
	if why := p.uncovered(tds, []string{"liều", "dùng", "cái", "nhiều", "hơn"}, "U-6299"); why != "" {
		t.Errorf("mã khớp phải được đếm: %q", why)
	}
	if why := p.uncovered(tds, []string{"liều", "dùng", "cái", "nhiều", "hơn"}, "U-7777"); why == "" {
		t.Errorf("mã không có trong đoạn không được đếm")
	}

	if why := p.uncovered(tds, []string{"so", "liều", "giúp", "cái", "nhiều", "hơn", "anh"}, "U-6299", "U-6920"); why != "" {
		t.Errorf("mã + 1 từ: phải đủ, được %q", why)
	}

	if _, via := p.cover(tds, []string{"so", "liều", "giúp"}, "U-6299", "U-6920"); !strings.Contains(via, "qua mã / số hiệu") || !strings.Contains(via, "U-6299") ||
		strings.Contains(via, "U-6920") || !strings.Contains(via, "TDS-U-6299#1") {
		t.Errorf("vết luật mã + 1 từ phải nêu mã khớp và đoạn: %q", via)
	}
	if _, via := p.cover(ev, words); via != "; độ phủ 4 / 6 ở B34#1" {
		t.Errorf("vết luật độ phủ: %q", via)
	}
	if why := p.uncovered(tds, []string{"giá", "tiền"}, "U-6299"); why == "" {
		t.Errorf("mã khớp mà không từ nội dung nào: không đủ")
	}

	b39 := []contracts.Evidence{doanBang("B39", "Bảng 3.9. Công thức sơn phủ mờ lần 2", "| Nhựa | 85 |")}
	if why := p.uncovered(b39, []string{"bảng", "khác", "chỗ"}, "bang 3.9", "bang 3.8"); why != "" {
		t.Errorf("số hiệu bảng khớp: phải đủ, được %q", why)
	}
	for _, k := range []string{"bang 3.9", "bang 3"} {
		if got, want := refIn("Bảng 3.91 và bảng 3.9.1", k), false; got != want {
			t.Errorf("refIn(%q) = %v: số hiệu phải đứng trọn", k, got)
		}
	}
	if why := p.uncovered(b39, []string{"bảng", "khác", "chỗ"}, "bang 3.1"); why == "" {
		t.Errorf("số hiệu không có trong đoạn (3.1 ≠ 3.9) không được đếm")
	}
}

func TestProbeTraceViaRuleNao(t *testing.T) {
	r := truyDoan{"Tổ chức phải có kế hoạch bảo đảm hoạt động liên tục hệ thống thông tin."}
	in := contracts.NormalizedInput{Raw: "Tổ chức bảo đảm hoạt động liên tục hệ thống thông tin thế nào?"}
	ok, _, why, _ := KnowledgeProbe{Knowledge: r, Name: "sop_question", MinCover: ProbeMinCover}.Fallback(context.Background(), contracts.Principal{}, in, intent.Result{})
	if !ok || !strings.Contains(why, "; độ phủ ") || !strings.Contains(why, " ở D#0") {
		t.Errorf("vết phải kể độ phủ và đoạn: %v %q", ok, why)
	}
}
