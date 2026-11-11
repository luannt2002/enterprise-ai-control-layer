package validation

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

// bareEngine: pack không khai đơn vị nào (như pack tri thức ví dụ) — S2 chỉ đọc số trần, chữ đơn vị đứng sau là chữ thường.
func bareEngine(t *testing.T) *normalization.Engine {
	t.Helper()
	e, err := normalization.Compile(normalization.Lexicon{})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// massEngine: pack khai đơn vị khối lượng kg, g (đổi được) và %.
func massEngine(t *testing.T) *normalization.Engine {
	t.Helper()
	e, err := normalization.Compile(normalization.Lexicon{Units: []normalization.UnitDef{
		{Unit: "kg", Kind: "quantity", Dimension: "mass", ToBase: "1", Aliases: []string{"kg"}},
		{Unit: "g", Kind: "quantity", Dimension: "mass", ToBase: "0.001", Aliases: []string{"g", "gam"}},
		{Unit: "%", Kind: "quantity", Dimension: "ratio", ToBase: "1", Aliases: []string{"%"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// loaiSoCa là một ca S9 có loại số: câu hỏi, đoạn bằng chứng, bản nháp; ref = số hiệu trong câu hỏi mà luồng hỏi đã nhận là tham chiếu (bỏ khỏi số
// người hỏi đưa — core/pipeline sectionRefs).
type loaiSoCa struct {
	ten, hoi, doan, nhap, ref string
	mass                      bool
}

func (c loaiSoCa) chay(t *testing.T) ([]contracts.Violation, []NumberKind, []contracts.Violation) {
	t.Helper()
	e := bareEngine(t)
	if c.mass {
		e = massEngine(t)
	}
	q := e.Normalize(c.hoi, normalization.Options{Now: now})
	var skip [][2]int
	if c.ref != "" {
		i := strings.Index(q.Raw, c.ref)
		skip = [][2]int{{i, i + len(c.ref)}}
	}
	ev := passage(e, c.doan)
	got, kinds := TypedFidelity(e, contracts.Draft{Text: c.nhap}, ev, AskedNumbers(q, skip), now)
	return got, kinds, Fidelity(e, contracts.Draft{Text: c.nhap}, ev, nil, now)
}

func kindsOf(ks []NumberKind) string {
	var out []string
	for _, k := range ks {
		out = append(out, k.Raw+":"+k.Kind)
	}
	return strings.Join(out, " | ")
}

// bangSTT: bảng như bảng công thức thật — tiêu đề, dòng kẻ, cột STT, đơn vị "%" chỉ ở tiêu đề cột.
const bangSTT = "| STT | Thành phần | Mã | % |\n|---|---|---|---|\n| 1 | Chất A | ab1234 | 87 |\n| 2 | Chất B | cd5678 | 0.6 |"

// bangPhanTram: bảng ba thành phần, đơn vị "%" ở tiêu đề cột (dạng mọi bảng của kho thật: tiêu đề + dòng kẻ).
const bangPhanTram = "| Thành phần | % |\n|---|---|\n| Thành phần A | 70 |\n| Thành phần B | 20 |\n| Thành phần C | 10 |"

// Ca DƯƠNG dựng lại từ các lượt S9 chặn oan ngày 03/11 (chữ đổi sang chung, giữ hình dạng số; vết không lưu bản nháp nên bản nháp là bản tiêu biểu):
// số người hỏi đưa nhắc lại trong đúng cụm của câu hỏi, số tính ra từ phép tính tường minh. Bật loại số: không vi phạm, loại đúng. Tắt (Fidelity như
// cũ): vẫn bị chặn — đúng hành vi ngày 03/11. Số hiệu bảng ở core/pipeline: luồng hỏi che số hiệu.
func TestLoaiSoCaDuong(t *testing.T) {
	for _, c := range []struct {
		loaiSoCa
		kinds string
	}{
		{loaiSoCa{ten: "số người hỏi đưa, câu hỏi vì sao",
			hoi:  "Ngưỡng tận 47 độ mà phòng mình tầm 30 độ sao vẫn đạt được vậy? lần đổi trước có tăng phụ trợ lên rồi đúng ko",
			doan: "Ngưỡng tối thiểu của mẫu là 47 độ.",
			nhap: "Phòng ở tầm 30 độ, thấp hơn ngưỡng 47 độ nên cần phụ trợ."}, "30:người hỏi đưa"},
		{loaiSoCa{ten: "số dính chữ đơn vị + phép tính",
			hoi:  "pha 500g mẫu ban đầu thì cân bao nhiêu g chất A với chất B",
			doan: "Chất A chiếm 20 %, chất B chiếm 5 %.",
			nhap: "Pha 500 g mẫu: chất A 500 g × 20 % = 100 g, chất B 500 g × 5 % = 25 g."},
			"500:người hỏi đưa | 500:người hỏi đưa | 100:tính ra | 500:người hỏi đưa | 25:tính ra"},
		{loaiSoCa{ten: "số người hỏi đưa kèm chữ đơn vị",
			hoi:  "mẫu đo 60 độ ra 83 đơn vị thì nên đo thêm góc nào theo tiêu chuẩn",
			doan: "Góc 60 độ vượt 70 đơn vị thì đo thêm góc 20 độ.",
			nhap: "Mẫu đo 60 độ được 83 đơn vị, vượt 70 đơn vị nên đo thêm góc 20 độ."}, "83:người hỏi đưa"},
		{loaiSoCa{ten: "cộng cột bảng",
			hoi: "bảng 3.3 mẫu lần 2 cộng lại có đủ 100% không, cộng giùm e", ref: "3.3",
			doan: bangPhanTram,
			nhap: "A 70 %, B 20 %, C 10 %; cộng lại 70 + 20 + 10 = 100 %."}, "100:tính ra"},
		{loaiSoCa{ten: "phép tính đổi đơn vị (pack khai kg, g)", mass: true,
			hoi:  "mẻ 2 kg mẫu B ban đầu thì chất C với chất D cân bao nhiêu gam",
			doan: "Chất C chiếm 2 %, chất D chiếm 1,5 %.",
			nhap: "Mẻ 2 kg: chất C 2 kg × 2 % = 40 g, chất D 2 kg × 1,5 % = 30 g."},
			"2 kg:người hỏi đưa | 2 kg:người hỏi đưa | 40 g:tính ra | 2 kg:người hỏi đưa | 30 g:tính ra"},
		{loaiSoCa{ten: "pack không khai đơn vị: phép tính giữ đơn vị",
			hoi:  "mẻ 2 kg mẫu B ban đầu thì chất C với chất D cân bao nhiêu gam",
			doan: "Chất C chiếm 2 %, chất D chiếm 1,5 %.",
			nhap: "Mẻ 2 kg: chất C 2 kg × 2 % = 0,04 kg."}, "0,04:tính ra"}, // số trần 2 của bằng chứng ("2 %") đã nuôi "2 kg" (numberBacked như cũ)
		{loaiSoCa{ten: "ô bảng không chữ đơn vị (đơn vị ở tiêu đề cột)",
			hoi:  "pha 500g mẫu ban đầu thì cân bao nhiêu g chất A với chất B",
			doan: bangSTT, nhap: "Chất A: 500 g × 87 % = 435 g; chất B: 500 g × 0,6 % = 3 g."},
			"500:người hỏi đưa | 435:tính ra | 500:người hỏi đưa | 3:tính ra"},
		{loaiSoCa{ten: "nhắc lại cả phần sau của cụm câu hỏi",
			hoi:  "Ngưỡng tận 47 độ mà phòng mình tầm 30 độ sao vẫn đạt được vậy?",
			doan: "Ngưỡng tối thiểu của mẫu là 47 độ.",
			nhap: "Phòng mình tầm 30 độ vẫn đạt được vì có phụ trợ."}, "30:người hỏi đưa"},
		{loaiSoCa{ten: "làm tròn khi viết ≈",
			hoi:  "chia đều thì mỗi phần bao nhiêu",
			doan: "Các số 10 và 3.",
			nhap: "Mỗi nhóm 10 / 3 ≈ 3,33."}, "3,33:tính ra"},
	} {
		t.Run(c.ten, func(t *testing.T) {
			got, kinds, cu := c.chay(t)
			if len(got) != 0 || kindsOf(kinds) != c.kinds {
				t.Errorf("bật loại số: muốn 0 vi phạm, loại %q; được %+v, loại %q", c.kinds, got, kindsOf(kinds))
			}
			if len(cu) == 0 {
				t.Errorf("tắt loại số (Fidelity như cũ): ca này phải vẫn bị chặn như ngày 03/11")
			}
		})
	}
}

// Ca ÂM: bật loại số KHÔNG được nới S9. Mỗi ca phải còn vi phạm, đúng ở các số nêu trong vp (theo thứ tự).
func TestLoaiSoCaAm(t *testing.T) {
	const hoiPhong = "Ngưỡng tận 47 độ mà phòng mình tầm 30 độ sao vẫn đạt được vậy?"
	const hoiMe = "mẻ 2 kg mẫu B ban đầu thì chất C cân bao nhiêu gam"
	const nghiPhep = "Gửi đơn trước 5 ngày làm việc."
	const nghiPhep2 = "Nghỉ phép: xin phép 5 ngày làm việc trước khi nghỉ."
	const hoiNguong, doanNguong = "Theo quy trình, phòng mình tầm 30 độ thì ngưỡng tối thiểu là bao nhiêu?", "Ngưỡng tối thiểu của mẫu là 47 độ."
	for _, c := range []struct {
		loaiSoCa
		vp []string
	}{
		// K: hàng ghép và "tỷ" của "tỷ lệ" — kể cả khi câu hỏi có số cùng cụm
		{loaiSoCa{ten: "100 nghìn tỷ khi bằng chứng chỉ có 100 nghìn", hoi: "Doanh thu quý 3 đạt 100 nghìn thì lãi bao nhiêu?",
			doan: "Doanh thu quý 3 đạt 100 nghìn đồng; chi phí 1,2 nghìn đồng; lãi 50 ngàn đồng.", nhap: "Doanh thu quý 3 đạt 100 nghìn tỷ đồng."},
			[]string{"100 nghìn tỷ"}},
		{loaiSoCa{ten: "1 Tỷ bịa không lọt nhờ tỷ lệ 15 %", hoi: "Tỷ lệ 15% thì vốn bao nhiêu?", doan: "Tỷ lệ 15%.", nhap: "Vốn 1 Tỷ."},
			[]string{"1 Tỷ"}},
		// số người hỏi đưa nhưng khác giá trị / đơn vị
		{loaiSoCa{ten: "khác giá trị", hoi: hoiPhong, doan: "Ngưỡng tối thiểu là 47 độ.", nhap: "Phòng ở tầm 31 độ."}, []string{"31"}},
		{loaiSoCa{ten: "khác đơn vị", hoi: hoiPhong, doan: "Ngưỡng tối thiểu là 47 độ.", nhap: "Sấy 30 phút."}, []string{"30"}},
		{loaiSoCa{ten: "mất đơn vị", hoi: hoiPhong, doan: "Ngưỡng tối thiểu là 47 độ.", nhap: "Nhiệt độ phòng là 30."}, []string{"30"}},
		{loaiSoCa{ten: "khác đơn vị S2", mass: true, hoi: hoiMe, doan: "Chất C chiếm 2 %.", nhap: "Cần 2 g chất C."}, []string{"2 g"}},
		// đúng cụm của câu hỏi, chỉ khác đơn vị: chỉ việc so khoá đơn vị chặn được
		{loaiSoCa{ten: "đúng cụm, khác đơn vị", hoi: hoiPhong, doan: "Ngưỡng tối thiểu là 47 độ.", nhap: "Phòng mình tầm 30 phút."}, []string{"30"}},
		{loaiSoCa{ten: "đúng cụm, mất đơn vị", hoi: hoiPhong, doan: "Ngưỡng tối thiểu là 47 độ.", nhap: "Phòng mình tầm 30."}, []string{"30"}},
		{loaiSoCa{ten: "đúng cụm, khác đơn vị S2", mass: true, hoi: hoiMe, doan: "Chất C chiếm 2 %.", nhap: "Mẻ 2 g."}, []string{"2 g"}},
		{loaiSoCa{ten: "toán hạng từ câu hỏi khác đơn vị", hoi: "pha 500g mẫu thì cân bao nhiêu g chất A", doan: "Chất A chiếm 20 %.",
			nhap: "Chất A: 500 kg × 20 % = 100 kg."}, []string{"500", "100"}},
		// số trong câu hỏi có / không: nhắc lại là xác nhận, phải có bằng chứng
		{loaiSoCa{ten: "xác nhận số sai", hoi: "Nghỉ phép phải báo trước 30 ngày làm việc đúng không?", doan: "Gửi đơn trước 5 ngày làm việc.",
			nhap: "Đúng, phải báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "xác nhận qua đuôi hỏi sau dấu phẩy", hoi: "Nghỉ phép báo trước 30 ngày làm việc, phải ko?", doan: "Gửi đơn trước 5 ngày làm việc.",
			nhap: "Phải, báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "có đủ … không mà không cộng", hoi: "bảng 3.3 mẫu lần 2 cộng lại có đủ 100% không, cộng giùm e", ref: "3.3",
			doan: "| Thành phần A | 70 |\n| Thành phần B | 20 |\n| Thành phần C | 5 |", nhap: "Có, đủ 100 %."}, []string{"100"}},
		// phép tính
		{loaiSoCa{ten: "kết quả sai", mass: true, hoi: hoiMe, doan: "Chất C chiếm 2 %.", nhap: "Chất C: 2 kg × 2 % = 50 g."},
			[]string{"2 kg", "50 g"}}, // toán hạng của phép tính bị loại không gắn cụm "mẻ" của câu hỏi: cũng bị chặn
		{loaiSoCa{ten: "kết quả sai, pack không đơn vị", hoi: "pha 500g mẫu thì cân bao nhiêu", doan: "Chất A chiếm 20 %.",
			nhap: "Chất A: 500 g × 20 % = 120 g."}, []string{"500", "120"}},
		{loaiSoCa{ten: "cộng sai", hoi: "cộng lại có đủ không", doan: strings.Replace(bangPhanTram, "| 10 |", "| 5 |", 1), nhap: "70 + 20 + 5 = 100 %."},
			[]string{"100"}},
		{loaiSoCa{ten: "toán hạng không nguồn", mass: true, hoi: hoiMe, doan: "Chất C chiếm 2 %.", nhap: "Chất C: 3 kg × 2 % = 60 g."},
			[]string{"3 kg", "60 g"}},
		{loaiSoCa{ten: "đổi đơn vị pack không khai", hoi: hoiMe, doan: "Chất C chiếm 2 %.", nhap: "Chất C: 2 kg × 2 % = 40 g."}, []string{"40"}},
		{loaiSoCa{ten: "trộn nhóm dấu", hoi: "tính giùm", doan: "Các số 2, 3 và 4.", nhap: "2 + 3 × 4 = 14."}, []string{"14"}},
		{loaiSoCa{ten: "phép tính không trọn", hoi: "tính giùm", doan: "Các số 2, 3 và 4.", nhap: "(2 + 3) × 4 = 20."}, []string{"20"}},
		{loaiSoCa{ten: "làm tròn quá nửa đơn vị", hoi: "chia đều", doan: "Tổng 10 phần, chia 3 nhóm.", nhap: "10 / 3 ≈ 3,4."}, []string{"3,4"}},
		{loaiSoCa{ten: "nhân số trần ra đơn vị bịa", hoi: "tính giùm", doan: "Các số 2, 3 và 4.", nhap: "2 × 3 = 6 kg."}, []string{"6"}},
		// số hiệu bảng người hỏi gõ không phải lượng
		{loaiSoCa{ten: "bảng 3.3 dùng như lượng", hoi: "bảng 3.3 mẫu lần 2 gồm những gì", ref: "3.3", doan: "| Thành phần A | 70 |",
			nhap: "Dùng 3.3 kg thành phần A."}, []string{"3.3"}},
		{loaiSoCa{ten: "số hiệu bảng đọc thành giá trị", hoi: "Theo bảng 2.4, mẫu A khô bao lâu?", ref: "2.4", doan: "| Khô bề mặt (phút) | 15 |",
			nhap: "Theo bảng 2.4, mẫu A khô sau 2.4."}, []string{"2.4", "2.4"}}, // cùng khoá đơn vị "" và cùng cụm: chỉ việc bỏ số hiệu chặn được
		// vòng 2 — xác nhận số sai ở mọi dạng câu hỏi có / không: câu không có chữ hỏi nội dung thì số trong đó không phải tiền đề (CHẶN-1)
		{loaiSoCa{ten: "có / không: đúng không ạ", hoi: "Theo quy trình, nghỉ phép phải báo trước 30 ngày làm việc đúng không ạ?", doan: nghiPhep,
			nhap: "Đúng, phải báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "có / không: đuôi hỏi thành câu riêng", hoi: "Nghỉ phép phải báo trước 30 ngày làm việc. Đúng không?", doan: nghiPhep,
			nhap: "Đúng, phải báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "có / không: à", hoi: "Nghỉ phép phải báo trước 30 ngày làm việc à?", doan: nghiPhep,
			nhap: "Đúng, phải báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "có / không: có phải", hoi: "Có phải nghỉ phép báo trước 30 ngày làm việc?", doan: nghiPhep,
			nhap: "Phải, báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "có / không: đúng hok", hoi: "nghỉ phép báo trước 30 ngày làm việc đúng hok", doan: nghiPhep,
			nhap: "Đúng, báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "có / không: phải không anh", hoi: "Nghỉ phép báo trước 30 ngày làm việc phải không anh?", doan: nghiPhep,
			nhap: "Phải, báo trước 30 ngày làm việc."}, []string{"30"}},
		// tiền đề của câu hỏi nội dung mà bằng chứng gán giá trị khác cho cùng cụm: nhắc lại là khẳng định sai
		{loaiSoCa{ten: "tiền đề trái bằng chứng", hoi: "Nghỉ phép báo trước 30 ngày làm việc thì nghỉ ốm báo trước bao lâu?", doan: nghiPhep,
			nhap: "Nghỉ phép báo trước 30 ngày làm việc."}, []string{"30"}},
		// vòng 2 — số người hỏi đưa gán cho đại lượng khác (CHẶN-2): từ nội dung trước số trong bản nháp phải thuộc cụm của số đó ở câu hỏi
		{loaiSoCa{ten: "gán cho đại lượng được hỏi", hoi: hoiNguong, doan: doanNguong, nhap: "Ngưỡng tối thiểu là 30 độ."}, []string{"30"}},
		{loaiSoCa{ten: "gán cho đại lượng được hỏi, mượn từ của câu hỏi", hoi: hoiNguong, doan: doanNguong, nhap: "Ngưỡng tối thiểu tầm 30 độ."},
			[]string{"30"}},
		{loaiSoCa{ten: "gán qua dấu hai chấm", hoi: hoiNguong, doan: doanNguong, nhap: "Ngưỡng tối thiểu: 30 độ."}, []string{"30"}},
		{loaiSoCa{ten: "gán qua vế sau thì", hoi: hoiNguong, doan: doanNguong, nhap: "Ngưỡng tối thiểu thì tầm 30 độ."}, []string{"30"}},
		{loaiSoCa{ten: "có từ đầu cụm nhưng thêm chủ thể khác", hoi: hoiNguong, doan: doanNguong, nhap: "Ngưỡng tối thiểu phòng mình tầm 30 độ."},
			[]string{"30"}},
		{loaiSoCa{ten: "gán qua vế sau dấu phẩy", hoi: hoiNguong, doan: doanNguong, nhap: "Ngưỡng tối thiểu, tầm 30 độ."}, []string{"30"}},
		{loaiSoCa{ten: "câu hỏi lựa chọn", hoi: "Nghỉ phép báo trước 30 ngày làm việc hay bao nhiêu ngày?", doan: "Nghỉ phép: xin phép 5 ngày làm việc trước khi nghỉ.",
			nhap: "Đúng, báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "lần nhắc đúng cụm qua, lần gán sai cụm chặn", hoi: hoiNguong, doan: doanNguong,
			nhap: "Phòng mình tầm 30 độ thì ngưỡng tối thiểu là 30 độ."}, []string{"30"}},
		{loaiSoCa{ten: "vế không có từ nội dung nào (đóng khi lỗi)", hoi: "pha 500g mẫu thì cân bao nhiêu g chất A", doan: "Chất A chiếm 20 %.",
			nhap: "Với 500 g mẫu, cân thêm chất A."}, []string{"500"}},
		// vòng 2 — toán hạng phải có nguồn cùng đơn vị (CHẶN-3)
		{loaiSoCa{ten: "toán hạng mượn số trần khác đơn vị", hoi: "Theo quy trình, giá bao nhiêu?", doan: "Bảo hành 12 tháng, chiết khấu 5 %.",
			nhap: "Giá 12 kg × 5 % = 0,6 kg."}, []string{"0,6"}}, // "12 kg" tự nó qua numberBacked có sẵn (số trần) — lỗ cũ của số khẳng định
		{loaiSoCa{ten: "ô bảng không chữ đơn vị không nuôi đơn vị vật lý", hoi: "Theo quy trình, giá bao nhiêu?",
			doan: "| Bảo hành (tháng) | 12 |\n| Chiết khấu | 5 % |", nhap: "Giá 12 kg × 5 % = 0,6 kg."}, []string{"0,6"}},
		{loaiSoCa{ten: "toán hạng trần, bằng chứng có chữ đơn vị", hoi: "chia đều thì mỗi phần bao nhiêu", doan: "Tổng 10 phần, chia 3 nhóm.",
			nhap: "Mỗi nhóm 10 / 3 ≈ 3,33."}, []string{"3,33"}},
		// vòng 2 — sai số (CHẶN-4): "=" phải đúng bằng; "≈" lệch ≤ nửa đơn vị chữ số cuối và ≤ 1 %
		{loaiSoCa{ten: "= ra 0 khi tính ra khác 0", mass: true, hoi: hoiMe, doan: "Chất C chiếm 2 %.", nhap: "Chất C: 2 kg × 2 % = 0 kg."},
			[]string{"2 kg", "0 kg"}},
		{loaiSoCa{ten: "≈ 0 khi tính ra khác 0", mass: true, hoi: hoiMe, doan: "Chất C chiếm 2 %.", nhap: "Chất C: 2 kg × 2 % ≈ 0 kg."},
			[]string{"2 kg", "0 kg"}},
		{loaiSoCa{ten: "= làm tròn lên", hoi: "tính giùm", doan: "Các số 1,5 và 1.", nhap: "1,5 × 1 = 2."}, []string{"2"}},
		{loaiSoCa{ten: "= làm tròn thập phân", hoi: "chia đều", doan: "Các số 10 và 3.", nhap: "10 / 3 = 3,33."}, []string{"3,33"}},
		// vòng 2 — thu hẹp: kết quả không làm nguồn cho phép tính sau, không được nhắc lại ở chỗ khác; "a = b" không phải phép tính
		{loaiSoCa{ten: "chuỗi bằng", mass: true, hoi: "mẻ 2 kg thì chất C cân bao nhiêu gam", doan: "Chất C chiếm 2 %.",
			nhap: "Chất C: 2 kg × 2 % = 0,04 kg = 40 g."}, []string{"40 g"}},
		{loaiSoCa{ten: "nhắc lại kết quả", hoi: "cộng lại có đủ không", doan: bangPhanTram,
			nhap: "70 + 20 + 10 = 100 %, đủ 100 %."}, []string{"100"}},
		{loaiSoCa{ten: "a = b đổi đơn vị số người hỏi", mass: true, hoi: hoiMe, doan: "Chất C chiếm 2 %.", nhap: "Mẻ 2 kg = 2000 g."},
			[]string{"2 kg", "2000 g"}}, // vòng 3: "= 2000 g" sau "2 kg" không thuộc cụm của câu hỏi — số người hỏi đưa bị gán lại cũng chặn
		// vòng 3 — CHẶN-A: dấu hiệu có / không ở BẤT KỲ chỗ nào trong câu (không chỉ từ cuối vế)
		{loaiSoCa{ten: "có / không: chứ gì", hoi: "Nghỉ phép phải báo trước 30 ngày làm việc chứ gì?", doan: nghiPhep2,
			nhap: "Đúng, nghỉ phép báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "có / không: , đúng không nào", hoi: "Nghỉ phép phải báo trước 30 ngày làm việc, đúng không nào?", doan: nghiPhep2,
			nhap: "Đúng, nghỉ phép báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "có / không: phải không nào", hoi: "Nghỉ phép phải báo trước 30 ngày làm việc phải không nào?", doan: nghiPhep2,
			nhap: "Đúng, nghỉ phép báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "có / không giữa vế rồi hỏi nội dung", hoi: "Nghỉ phép báo trước 30 ngày đúng không thì nghỉ ốm báo trước bao lâu?",
			doan: nghiPhep2, nhap: "Đúng, nghỉ phép báo trước 30 ngày làm việc."}, []string{"30"}},
		{loaiSoCa{ten: "có / không: ko giữa vế", hoi: "Nghỉ phép báo trước 30 ngày đúng ko còn nghỉ ốm thì bao lâu?", doan: nghiPhep2,
			nhap: "Đúng, nghỉ phép báo trước 30 ngày."}, []string{"30"}},
		{loaiSoCa{ten: "có / không: à rồi hỏi nội dung", hoi: "Nghỉ phép báo trước 30 ngày à, vậy nghỉ ốm báo trước bao lâu?", doan: nghiPhep2,
			nhap: "Đúng, nghỉ phép báo trước 30 ngày."}, []string{"30"}},
		{loaiSoCa{ten: "hỏi lại: sao cuối câu", hoi: "Nghỉ phép báo trước 30 ngày sao?", doan: nghiPhep2,
			nhap: "Đúng, nghỉ phép báo trước 30 ngày."}, []string{"30"}},
		// vòng 3 — CHẶN-B: phía SAU số cũng phải thuộc cụm của câu hỏi; phép tính đồng nhất không làm sạch số
		{loaiSoCa{ten: "gán sau số", hoi: hoiNguong, doan: doanNguong, nhap: "Phòng mình tầm 30 độ là ngưỡng tối thiểu."}, []string{"30"}},
		{loaiSoCa{ten: "gán sau số qua dấu =", hoi: hoiNguong, doan: doanNguong, nhap: "Phòng mình tầm 30 độ = ngưỡng tối thiểu."}, []string{"30"}},
		{loaiSoCa{ten: "gán sau số cho chất khác", hoi: "pha 500g mẫu thì cân bao nhiêu g chất A", doan: "Chất A chiếm 20 %.",
			nhap: "Pha 500 g chất A."}, []string{"500"}},
		{loaiSoCa{ten: "phép tính đồng nhất × 1", hoi: hoiNguong, doan: doanNguong + " Hệ số 1.", nhap: "Ngưỡng tối thiểu = 30 độ × 1 = 30 độ."},
			[]string{"30", "30"}},
		// vòng 3 — CHẶN-C: đơn vị khác đuôi là đơn vị khác
		{loaiSoCa{ten: "m2 → m3", hoi: "phòng mình rộng 30 m2 thì cần bao nhiêu lít?", doan: "Định mức 0,1 lít.", nhap: "Phòng mình rộng 30 m3."},
			[]string{"30"}},
		{loaiSoCa{ten: "độ C → độ F", hoi: "phòng mình tầm 30 độ C sao vẫn đạt?", doan: doanNguong, nhap: "Phòng mình tầm 30 độ F."}, []string{"30"}},
		{loaiSoCa{ten: "kg/m2 → kg", hoi: "định mức 0,1 kg/m2 thì phòng bao nhiêu kg", doan: "Phòng 20 m2.", nhap: "Định mức 0,1 kg."},
			[]string{"0,1"}},
		{loaiSoCa{ten: "kg/m2 → kg, pack khai kg", mass: true, hoi: "định mức 0,1 kg/m2 thì phòng bao nhiêu kg", doan: "Phòng 20 m2.",
			nhap: "Định mức 0,1 kg."}, []string{"0,1 kg"}},
		{loaiSoCa{ten: "toán hạng m2 → m3", hoi: "phòng mình rộng 30 m2 thì cần bao nhiêu", doan: "Hệ số 2.", nhap: "Cần 30 m3 × 2 = 60 m3."},
			[]string{"30", "60"}},
		{loaiSoCa{ten: "toán hạng độ C → độ F", hoi: "phòng mình tầm 30 độ C thì cần bao nhiêu", doan: "Hệ số 2.", nhap: "Cần 30 độ F × 2 = 60 độ F."},
			[]string{"30", "60"}},
		// vòng 3 — CHẶN-D: ô bảng trần chỉ nuôi toán hạng "%" khi ở dưới cột tiêu đề "%"
		{loaiSoCa{ten: "ô cột STT không nuôi 2 %", hoi: "pha 500g mẫu ban đầu thì cân bao nhiêu g chất A với chất B", doan: bangSTT,
			nhap: "Chất A: 500 g × 87 % = 435 g; chất B: 500 g × 2 % = 10 g."}, []string{"500", "10"}}, // "2 %" tự nó qua numberBacked (số trần, lỗ cũ)
		{loaiSoCa{ten: "ô cột STT không làm hệ số trần", hoi: "pha 500g mẫu thì cân bao nhiêu g chất B", doan: bangSTT,
			nhap: "Chất B: 500 g × 2 = 1000 g."}, []string{"500", "1000"}}, // "2" tự nó qua numberBacked (số trần, lỗ cũ)
		{loaiSoCa{ten: "số trần văn xuôi không nuôi toán hạng %", hoi: "pha 500g mẫu thì cân bao nhiêu g chất B", doan: "Hệ số 2.",
			nhap: "Chất B: 500 g × 2 % = 10 g."}, []string{"500", "10"}}, // "2 %" tự nó qua numberBacked (số trần, lỗ cũ)
		{loaiSoCa{ten: "ô cột tháng không nuôi 12 %", hoi: "pha 500g mẫu thì cân bao nhiêu g chất A", doan: "| Bảo hành (tháng) | 12 |",
			nhap: "Chất A: 500 g × 12 % = 60 g."}, []string{"500", "60"}},
		{loaiSoCa{ten: "bảng không dòng kẻ: dòng đầu không phải tiêu đề", hoi: "pha 500g mẫu thì cân bao nhiêu g chất A",
			doan: "| STT | Thành phần | Mã | % |\n| 1 | Chất A | ab1234 | 87 |", nhap: "Chất A: 500 g × 87 % = 435 g."}, []string{"500", "435"}},
		// vòng 3 — cộng ô bảng trần chỉ ra "%" hay số không đơn vị
		{loaiSoCa{ten: "cộng ô bảng trần ra đơn vị bịa", hoi: "cộng lại có đủ không", doan: bangPhanTram, nhap: "70 + 20 + 10 = 100 kg."},
			[]string{"100"}},
		{loaiSoCa{ten: "bảng không dòng tiêu đề: ô trần không là nguồn", hoi: "cộng lại có đủ không",
			doan: "| Thành phần A | 70 |\n| Thành phần B | 20 |\n| Thành phần C | 10 |", nhap: "70 + 20 + 10 = 100 %."}, []string{"100"}},
		{loaiSoCa{ten: "bảng không dòng tiêu đề làm hệ số trần", hoi: "pha 500g mẫu thì cân bao nhiêu g chất B", doan: "| Bảo hành (tháng) | 12 |",
			nhap: "Chất B: 500 g × 12 = 6000 g."}, []string{"500", "6000"}},
	} {
		t.Run(c.ten, func(t *testing.T) {
			got, kinds, _ := c.chay(t)
			var raws []string
			for _, v := range got {
				raws = append(raws, strings.TrimSuffix(strings.TrimPrefix(v.Detail, "câu trả lời có "), " nhưng không bằng chứng nào chứa giá trị này"))
			}
			if strings.Join(raws, "|") != strings.Join(c.vp, "|") {
				t.Errorf("muốn vi phạm ở %q, được %q (loại số đã nhận: %q)", c.vp, raws, kindsOf(kinds))
			}
		})
	}
}

// AskedNumbers: chỉ số trong câu TIỀN ĐỀ (có chữ hỏi nội dung, không dấu hiệu có / không ở bất kỳ đâu); số dính chữ đơn vị viết thường được nhận; tên
// dạng chữ hoa, số trong mã, số dấu chấm mơ hồ thì không; kèm khoá đơn vị cả phần đuôi và cụm hai phía [trước|sau] (cùng vế, ngắt ở từ nối).
func TestAskedNumbers(t *testing.T) {
	e := bareEngine(t)
	for hoi, want := range map[string]string{
		"pha 500g mẫu thì cân bao nhiêu":                        "500g=500/g[pha|mau]",
		"pha 500g thi can bao nhieu":                            "500g=500/g[pha|]",
		"sấy 30min, thêm 2,5kg thì được mấy lớp":                "30min=30/min[say|] 2,5kg=2.5/kg[them|]",
		"Ngưỡng tận 47 độ mà phòng mình tầm 30 độ sao vẫn đạt":  "47=47/do[nguong tan|] 30=30/do[phong minh tam|van dat]",
		"tầm 30 độ sao vẫn đạt? có đúng ko":                     "30=30/do[tam|van dat]",
		"30 ngày đúng chưa. còn 5 ngày thì sao?":                "5=5/ngay[|]",
		"mẫu 3D và 5G thì sao":                                  "",
		"mã ab1234 với 1.5kg thì sao":                           "",
		"pha 500g mẫu":                                          "",
		"30 ngày, đúng không":                                   "",
		"lần 2 cộng lại có đủ 100% không":                       "",
		"nghỉ phép báo trước 30 ngày làm việc à?":               "",
		"Có phải nghỉ phép báo trước 30 ngày làm việc?":         "",
		"Nghỉ phép báo trước 30 ngày làm việc. Đúng không?":     "",
		"báo trước 30 ngày làm việc đúng không, còn ốm thì sao": "",
		"may 30 kg thì gi":                                      "",
		"báo trước 30 ngày hay bao nhiêu ngày":                  "",
		// vòng 3 — dấu hiệu có / không ở bất kỳ đâu; "sao" cuối câu là hỏi lại
		"Nghỉ phép phải báo trước 30 ngày làm việc chứ gì?":                     "",
		"Nghỉ phép phải báo trước 30 ngày làm việc, đúng không nào?":            "",
		"Nghỉ phép báo trước 30 ngày đúng không thì nghỉ ốm báo trước bao lâu?": "",
		"Nghỉ phép báo trước 30 ngày sao?":                                      "",
		"Nghỉ phép báo trước 30 ngày sao, vậy nghỉ ốm bao lâu?":                 "",
		"phòng mình tầm 30 độ sao không đạt":                                    "", // đóng khi lỗi: "không" phủ định cũng tính
		// vòng 3 — khoá đơn vị gồm phần đuôi
		"rộng 30 m2 thì cần bao nhiêu":         "30=30/m2[rong|]",
		"rộng 30m2 thì cần bao nhiêu":          "30m2=30/m2[rong|]",
		"tầm 30 độ C sao vẫn đạt":              "30=30/do c[tam|van dat]",
		"định mức 0,1 kg/m2 thì cần bao nhiêu": "0,1=0.1/kg/m2[dinh muc|]",
		"pha 100g/m2 thì cần bao nhiêu":        "100g/m2=100/g/m2[pha|]",
		"pha 500 g X 2 thì được bao nhiêu":     "500=500/g[pha|x 2] 2=2/[pha 500 g x|]", // "X" là dấu nhân, không vào khoá đơn vị
		// vòng 3 — "à", "ư" chỉ là dấu hiệu khi viết có dấu: chữ "a", "u" gõ không dấu là tên ("chat a", "mau u")
		"pha 500g thi can bao nhieu g chat a": "500g=500/g[pha|]",
		"pha 500g mau u thi can bao nhieu":    "500g=500/g[pha|mau u]",
	} {
		var got []string
		for _, a := range AskedNumbers(e.Normalize(hoi, normalization.Options{Now: now}), nil) {
			got = append(got, a.Raw+"="+a.Number+"/"+a.Unit+"["+strings.Join(a.Before, " ")+"|"+strings.Join(a.After, " ")+"]")
		}
		if g := strings.Join(got, " "); g != want {
			t.Errorf("AskedNumbers(%q) = %q, muốn %q", hoi, g, want)
		}
	}
}
