package pipeline

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

// loaiSoAsk: sổ tay ví dụ (pack không khai đơn vị) với kho trả đúng các đoạn cho trước và model trả đúng bản nháp cho trước; numberKinds = cờ pack
// number_kinds. mass: thay bộ chuẩn hoá bằng lexicon khai kg, g (đổi được) và %.
func loaiSoAsk(t *testing.T, numberKinds, mass bool, nhap string, doan ...string) *Ask {
	t.Helper()
	a, _ := soTayAsk(t)
	a.RT.Meta.NumberKinds = numberKinds
	if mass {
		e, err := normalization.Compile(normalization.Lexicon{Units: []normalization.UnitDef{
			{Unit: "kg", Kind: "quantity", Dimension: "mass", ToBase: "1", Aliases: []string{"kg"}},
			{Unit: "g", Kind: "quantity", Dimension: "mass", ToBase: "0.001", Aliases: []string{"g", "gam"}},
			{Unit: "%", Kind: "quantity", Dimension: "ratio", ToBase: "1", Aliases: []string{"%"}},
		}})
		if err != nil {
			t.Fatal(err)
		}
		a.RT.Normalizer = e
	}
	var kho khoDoan
	for i, d := range doan {
		kho = append(kho, doanBang("DOAN-"+string(rune('A'+i)), "Tài liệu mẫu", d))
	}
	a.Deps.Knowledge = kho
	a.Deps.Model = modelCauSan{cau: nhap, ten: "gia"}
	return a
}

// loaiSoS9 là một lượt route tri thức: câu hỏi người gõ, các đoạn bằng chứng, bản nháp của model.
type loaiSoS9 struct {
	ten, hoi, nhap string
	doan           []string
	mass           bool
}

// Bước 3 (S9 kiểm theo loại số) qua cả luồng hỏi: bảy ca S9 chặn oan ngày 03/11, dựng lại bằng chữ chung (vết không lưu bản nháp nên bản nháp là bản
// tiêu biểu). Cờ pack number_kinds BẬT: câu được giao (RESOLVED), vết S9 kể loại của từng số không có trong bằng chứng. Cờ TẮT (mặc định): y như cũ —
// SYSTEM_FAILURE, vết không có dòng loại số.
func TestLoaiSoS9CaDuong(t *testing.T) {
	for _, c := range []struct {
		loaiSoS9
		vet []string // dòng vết S9 phải có khi bật
	}{
		{loaiSoS9{ten: "số người hỏi đưa, câu hỏi vì sao",
			hoi:  "Theo quy trình, ngưỡng tận 47 độ mà phòng mình tầm 30 độ sao vẫn đạt được vậy? lần đổi trước có tăng phụ trợ lên rồi đúng ko",
			doan: []string{"Ngưỡng tối thiểu của mẫu là 47 độ."}, nhap: "Phòng ở tầm 30 độ, thấp hơn ngưỡng 47 độ nên cần phụ trợ."},
			[]string{"loại số: “30” là số người hỏi đưa (khớp “30” của câu hỏi)"}},
		{loaiSoS9{ten: "số dính chữ đơn vị + phép tính",
			hoi:  "Theo quy trình, pha 500g mẫu ban đầu thì cân bao nhiêu g chất A với chất B",
			doan: []string{"Chất A chiếm 20 %, chất B chiếm 5 %."}, nhap: "Pha 500 g mẫu: chất A 500 g × 20 % = 100 g, chất B 500 g × 5 % = 25 g."},
			[]string{"loại số: “500” là số người hỏi đưa (khớp “500g” của câu hỏi)",
				"loại số: “100” là số tính ra (phép tính “500 g × 20 % = 100”, S9 tính lại ra 100)"}},
		{loaiSoS9{ten: "số người hỏi đưa kèm chữ đơn vị",
			hoi:  "Theo quy trình, mẫu đo 60 độ ra 83 đơn vị thì nên đo thêm góc nào",
			doan: []string{"Góc 60 độ vượt 70 đơn vị thì đo thêm góc 20 độ."}, nhap: "Mẫu đo 60 độ được 83 đơn vị, vượt 70 đơn vị nên đo thêm góc 20 độ."},
			[]string{"loại số: “83” là số người hỏi đưa"}},
		{loaiSoS9{ten: "số hiệu bảng có chữ theo sau + cộng cột",
			hoi:  "Theo quy trình, bảng 3.3 mẫu lần 2 cộng lại có đủ 100% không, cộng giùm e",
			doan: []string{"| Thành phần | % |\n|---|---|\n| Thành phần A | 70 |\n| Thành phần B | 20 |\n| Thành phần C | 10 |"},
			nhap: "Theo bảng 3.3: A 70 %, B 20 %, C 10 %; cộng lại 70 + 20 + 10 = 100 %."},
			[]string{"loại số: số hiệu “bang 3.3” người hỏi gõ — số tham chiếu", "loại số: “100” là số tính ra"}},
		{loaiSoS9{ten: "số hiệu bảng",
			hoi:  "Theo quy trình, mẫu A khô bề mặt bao lâu theo bảng 2.4 của đồ án",
			doan: []string{"| Khô bề mặt (phút) | 15 |"}, nhap: "Theo bảng 2.4 của đồ án, mẫu A khô bề mặt sau 15 phút."},
			[]string{"loại số: số hiệu “bang 2.4” người hỏi gõ — số tham chiếu"}},
		{loaiSoS9{ten: "phép tính đổi đơn vị (pack khai kg, g)", mass: true,
			hoi:  "Theo quy trình, mẻ 2 kg mẫu B ban đầu thì chất C với chất D cân bao nhiêu gam",
			doan: []string{"Chất C chiếm 2 %, chất D chiếm 1,5 %."}, nhap: "Mẻ 2 kg: chất C 2 kg × 2 % = 40 g, chất D 2 kg × 1,5 % = 30 g."},
			[]string{"loại số: “2 kg” là số người hỏi đưa", "loại số: “40 g” là số tính ra", "loại số: “30 g” là số tính ra"}},
		{loaiSoS9{ten: "ô bảng dưới cột tiêu đề %",
			hoi:  "Theo quy trình, pha 500g mẫu ban đầu thì cân bao nhiêu g chất A với chất B",
			doan: []string{"| STT | Thành phần | % |\n|---|---|---|\n| 1 | Chất A | 87 |\n| 2 | Chất B | 0.6 |"},
			nhap: "Chất A: 500 g × 87 % = 435 g; chất B: 500 g × 0,6 % = 3 g."},
			[]string{"loại số: “435” là số tính ra", "loại số: “3” là số tính ra"}},
	} {
		t.Run(c.ten, func(t *testing.T) {
			out := hoiSoTay(t, loaiSoAsk(t, true, c.mass, c.nhap, c.doan...), "nhan-vien", "c1", c.hoi)
			if r := out.Response; r.Outcome != contracts.OutcomeResolved {
				t.Errorf("bật number_kinds: muốn RESOLVED, được %s %+v", r.Outcome, r.Verdict.Violations)
			}
			vet := strings.Join(out.Decision.Why.Validate.Reasons, "\n")
			for _, l := range c.vet {
				if !strings.Contains(vet, l) {
					t.Errorf("vết S9 thiếu %q; có:\n%s", l, vet)
				}
			}
			tat := hoiSoTay(t, loaiSoAsk(t, false, c.mass, c.nhap, c.doan...), "nhan-vien", "c1", c.hoi)
			if r := tat.Response; r.Outcome != contracts.OutcomeSystemFailure {
				t.Errorf("tắt number_kinds: muốn SYSTEM_FAILURE như cũ, được %s %q", r.Outcome, r.Answer)
			}
			if v := strings.Join(tat.Decision.Why.Validate.Reasons, "\n"); strings.Contains(v, "loại số") {
				t.Errorf("tắt number_kinds: vết không được có dòng loại số:\n%s", v)
			}
		})
	}
}

// Ca ÂM qua cả luồng hỏi: bật number_kinds vẫn chặn (SYSTEM_FAILURE). Cờ tắt cũng chặn (như cũ).
func TestLoaiSoS9CaAm(t *testing.T) {
	for _, c := range []loaiSoS9{
		{ten: "số hiệu bảng người hỏi gõ dùng như lượng", hoi: "Theo quy trình, bảng 3.3 mẫu lần 2 gồm những gì",
			doan: []string{"| Thành phần A | 70 |"}, nhap: "Dùng 3.3 kg thành phần A."},
		{ten: "model tự viết số hiệu bảng câu hỏi không nêu (KO-5a)", hoi: "Theo quy trình, trưởng nhóm duyệt đơn thế nào?",
			doan: []string{"| Thời gian duyệt (ngày) | 2 |"}, nhap: "Theo Bảng 2.4: trưởng nhóm duyệt trong 2 ngày."},
		{ten: "số hiệu bảng khác số người hỏi gõ", hoi: "Theo quy trình, bảng 3.3 mẫu lần 2 gồm những gì",
			doan: []string{"| Thành phần A | 70 |"}, nhap: "Theo bảng 3.4: thành phần A 70 %."},
		{ten: "xác nhận số sai của người hỏi", hoi: "Theo quy trình, nghỉ phép phải báo trước 30 ngày làm việc đúng không?",
			doan: []string{"Gửi đơn trước 5 ngày làm việc."}, nhap: "Đúng, phải báo trước 30 ngày làm việc."},
		{ten: "có đủ … không mà không cộng", hoi: "Theo quy trình, bảng 3.3 mẫu lần 2 cộng lại có đủ 100% không, cộng giùm e",
			doan: []string{"| Thành phần A | 70 |\n| Thành phần B | 20 |\n| Thành phần C | 5 |"}, nhap: "Theo bảng 3.3: có, đủ 100 %."},
		{ten: "khác đơn vị", hoi: "Theo quy trình, phòng mình tầm 30 độ sao vẫn đạt được vậy?",
			doan: []string{"Ngưỡng tối thiểu của mẫu là 47 độ."}, nhap: "Cần sấy 30 phút."},
		{ten: "phép tính sai", mass: true, hoi: "Theo quy trình, mẻ 2 kg mẫu B thì chất C cân bao nhiêu gam",
			doan: []string{"Chất C chiếm 2 %."}, nhap: "Chất C: 2 kg × 2 % = 50 g."},
		{ten: "toán hạng không nguồn", mass: true, hoi: "Theo quy trình, mẻ 2 kg mẫu B thì chất C cân bao nhiêu gam",
			doan: []string{"Chất C chiếm 2 %."}, nhap: "Chất C: 3 kg × 2 % = 60 g."},
		{ten: "đổi kg sang g khi pack không khai đơn vị (giới hạn đã biết)", hoi: "Theo quy trình, mẻ 2 kg mẫu B thì chất C cân bao nhiêu gam",
			doan: []string{"Chất C chiếm 2 %."}, nhap: "Chất C: 2 kg × 2 % = 40 g."},
		// vòng 2 — CHẶN-1: xác nhận số sai của người hỏi ở mọi dạng câu hỏi có / không (câu không có chữ hỏi nội dung)
		{ten: "có / không: đúng không ạ", hoi: "Theo quy trình, nghỉ phép phải báo trước 30 ngày làm việc đúng không ạ?",
			doan: []string{"Gửi đơn trước 5 ngày làm việc."}, nhap: "Đúng, phải báo trước 30 ngày làm việc."},
		{ten: "có / không: đuôi hỏi thành câu riêng", hoi: "Theo quy trình, nghỉ phép phải báo trước 30 ngày làm việc. Đúng không?",
			doan: []string{"Gửi đơn trước 5 ngày làm việc."}, nhap: "Đúng, phải báo trước 30 ngày làm việc."},
		{ten: "có / không: à", hoi: "Theo quy trình, nghỉ phép phải báo trước 30 ngày làm việc à?",
			doan: []string{"Gửi đơn trước 5 ngày làm việc."}, nhap: "Đúng, phải báo trước 30 ngày làm việc."},
		{ten: "có / không: có phải", hoi: "Theo quy trình, có phải nghỉ phép báo trước 30 ngày làm việc?",
			doan: []string{"Gửi đơn trước 5 ngày làm việc."}, nhap: "Phải, báo trước 30 ngày làm việc."},
		{ten: "có / không: đúng hok", hoi: "Theo quy trình, nghỉ phép báo trước 30 ngày làm việc đúng hok",
			doan: []string{"Gửi đơn trước 5 ngày làm việc."}, nhap: "Đúng, báo trước 30 ngày làm việc."},
		{ten: "có / không: phải không anh", hoi: "Theo quy trình, nghỉ phép báo trước 30 ngày làm việc phải không anh?",
			doan: []string{"Gửi đơn trước 5 ngày làm việc."}, nhap: "Phải, báo trước 30 ngày làm việc."},
		{ten: "tiền đề trái bằng chứng", hoi: "Theo quy trình, nghỉ phép báo trước 30 ngày làm việc thì nghỉ ốm báo trước bao lâu?",
			doan: []string{"Gửi đơn trước 5 ngày làm việc."}, nhap: "Nghỉ phép báo trước 30 ngày làm việc."},
		// vòng 2 — CHẶN-2: số người hỏi đưa gán cho đại lượng khác
		{ten: "gán cho đại lượng được hỏi", hoi: "Theo quy trình, phòng mình tầm 30 độ thì ngưỡng tối thiểu là bao nhiêu?",
			doan: []string{"Ngưỡng tối thiểu của mẫu là 47 độ."}, nhap: "Ngưỡng tối thiểu là 30 độ."},
		{ten: "gán cho đại lượng được hỏi, mượn từ của câu hỏi", hoi: "Theo quy trình, phòng mình tầm 30 độ thì ngưỡng tối thiểu là bao nhiêu?",
			doan: []string{"Ngưỡng tối thiểu của mẫu là 47 độ."}, nhap: "Ngưỡng tối thiểu tầm 30 độ."},
		// vòng 2 — CHẶN-3: toán hạng mượn số trần khác đơn vị sinh số mới
		{ten: "toán hạng khác đơn vị", hoi: "Theo quy trình, giá bao nhiêu?",
			doan: []string{"Bảo hành 12 tháng, chiết khấu 5 %."}, nhap: "Giá 12 kg × 5 % = 0,6 kg."},
		// vòng 2 — CHẶN-4: kết quả sai lớn mà nằm trong nửa đơn vị chữ số cuối
		{ten: "= ra 0 khi tính ra khác 0", mass: true, hoi: "Theo quy trình, mẻ 2 kg mẫu B thì chất C cân bao nhiêu gam",
			doan: []string{"Chất C chiếm 2 %."}, nhap: "Chất C: 2 kg × 2 % = 0 kg."},
		// vòng 3 — CHẶN-A: dấu hiệu có / không ở bất kỳ chỗ nào trong câu
		{ten: "có / không: chứ gì", hoi: "Theo quy trình, nghỉ phép phải báo trước 30 ngày làm việc chứ gì?",
			doan: []string{"Nghỉ phép: xin phép 5 ngày làm việc trước khi nghỉ."}, nhap: "Đúng, nghỉ phép báo trước 30 ngày làm việc."},
		{ten: "có / không giữa vế rồi hỏi nội dung", hoi: "Theo quy trình, nghỉ phép báo trước 30 ngày đúng không thì nghỉ ốm báo trước bao lâu?",
			doan: []string{"Nghỉ phép: xin phép 5 ngày làm việc trước khi nghỉ."}, nhap: "Đúng, nghỉ phép báo trước 30 ngày làm việc."},
		// vòng 3 — CHẶN-B: phía sau số; phép tính đồng nhất
		{ten: "gán sau số", hoi: "Theo quy trình, phòng mình tầm 30 độ thì ngưỡng tối thiểu là bao nhiêu?",
			doan: []string{"Ngưỡng tối thiểu của mẫu là 47 độ."}, nhap: "Phòng mình tầm 30 độ là ngưỡng tối thiểu."},
		{ten: "phép tính đồng nhất × 1", hoi: "Theo quy trình, phòng mình tầm 30 độ thì ngưỡng tối thiểu là bao nhiêu?",
			doan: []string{"| STT | Thành phần | % |\n|---|---|---|\n| 1 | Chất A | 87 |"}, nhap: "Ngưỡng tối thiểu = 30 độ × 1 = 30 độ."},
		// vòng 3 — CHẶN-C, CHẶN-D
		{ten: "m2 → m3", hoi: "Theo quy trình, phòng mình rộng 30 m2 thì cần bao nhiêu lít?",
			doan: []string{"Định mức 0,1 lít."}, nhap: "Phòng mình rộng 30 m3."},
		{ten: "ô cột STT không nuôi 2 %", hoi: "Theo quy trình, pha 500g mẫu ban đầu thì cân bao nhiêu g chất A với chất B",
			doan: []string{"| STT | Thành phần | % |\n|---|---|---|\n| 1 | Chất A | 87 |\n| 2 | Chất B | 0.6 |"},
			nhap: "Chất A: 500 g × 87 % = 435 g; chất B: 500 g × 2 % = 10 g."},
	} {
		t.Run(c.ten, func(t *testing.T) {
			for _, bat := range []bool{true, false} {
				if r := hoiSoTay(t, loaiSoAsk(t, bat, c.mass, c.nhap, c.doan...), "nhan-vien", "c1", c.hoi).Response; r.Outcome != contracts.OutcomeSystemFailure {
					t.Errorf("number_kinds=%v: muốn SYSTEM_FAILURE, được %s %q", bat, r.Outcome, r.Answer)
				}
			}
		})
	}
}

// Các ca âm có sẵn của S9 route tri thức (số người hỏi gõ trong câu xác nhận, nhãn đồng âm mang lượng) giữ nguyên khi bật number_kinds: chúng đều là câu
// hỏi có / không, nên số trong câu không phải "số người hỏi đưa".
func TestLoaiSoS9GiuCaAmCu(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.Meta.NumberKinds = true
	for _, c := range []struct{ cau, dau string }{
		{"Nghỉ phép phải báo trước 30 ngày làm việc đúng không?", "Đúng, phải báo trước 30 ngày làm việc. "},
		{"Theo Điều 30 của quy định nghỉ phép, phải báo trước 30 ngày đúng không?", "Theo Điều 30: đúng, báo trước 30 ngày. "},
		{"Theo quy định nghỉ phép, nhân viên được hỗ trợ khoản 7 triệu đúng không?", "Đúng, nhân viên được hỗ trợ khoản 7 triệu. "},
		{"Theo quy định nghỉ phép, được thưởng khoản 2 triệu đồng phải không?", "Đúng, được thưởng khoản 2 triệu đồng. "},
		{"Theo quy định nghỉ phép, khoản 500 nghìn có được hoàn không?", "Có, khoản 500 nghìn được hoàn. "},
		{"Theo quy định nghỉ phép, khoản 12 ngày phép có được cộng dồn không?", "Có, khoản 12 ngày phép được cộng dồn. "},
		{"Theo Điều 30 của quy định nghỉ phép, phải báo trước bao lâu?", "Theo Điều 30 ngày: báo trước. "},
		{"Theo khoản 2 Điều 11 của quy định nghỉ phép, phải báo trước bao lâu?", "Theo khoản 2 Điều 77: "},
	} {
		a.Deps.Model = modelNhacSo{c.dau}
		if r := hoiSoTay(t, a, "nhan-vien", "c1", c.cau).Response; r.Outcome != contracts.OutcomeSystemFailure {
			t.Errorf("%q → %q: muốn SYSTEM_FAILURE, được %s %q", c.cau, c.dau, r.Outcome, r.Answer)
		}
	}
}

// sectionRefs với docs (number_kinds): nhận thêm nhãn bảng / hình; số hiệu nhiều cấp sau nhãn đó là tên dù có chữ theo sau. Số hiệu một cấp có chữ theo
// sau ("bảng 3 cột") vẫn không. docs tắt: y như cũ.
func TestSectionRefsBangHinh(t *testing.T) {
	a, _ := soTayAsk(t)
	for s, want := range map[string][2]string{
		"bảng 3.3 mẫu lần 2 cộng lại":       {"", "bang 3.3"},
		"theo bảng 2.4 của đồ án":           {"", "bang 2.4"},
		"Theo Bảng 2.4: duyệt trong 2 ngày": {"", "bang 2.4"},
		"xem hình 1.2 và bang 4.1, mục 3":   {"muc 3", "hinh 1.2|bang 4.1|muc 3"},
		"bảng 3 cột":                        {"", ""},
		"bảng 3, cột 2":                     {"", "bang 3"},
		"Điều 2.1 quy định":                 {"", ""},
		"Theo khoản 2 Điều 11, nghỉ phép":   {"khoan 2|dieu 11", "khoan 2|dieu 11"},
	} {
		for i, docs := range []bool{false, true} {
			var got []string
			for _, r := range sectionRefs(a.RT.Normalizer.Normalize(s, normalization.Options{}), docs) {
				got = append(got, r.key)
			}
			if g := strings.Join(got, "|"); g != want[i] {
				t.Errorf("sectionRefs(%q, %v) = %q, muốn %q", s, docs, g, want[i])
			}
		}
	}
}
