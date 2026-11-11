package validation

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"golang.org/x/text/unicode/norm"
)

// yCoKieuCa là một lượt S9 của chế độ bang_chung_va_kien_thuc_nghe: đoạn bằng chứng (mã "doc:1"), các ý có kiểu model trả.
type yCoKieuCa struct {
	ten, doan string
	y         []contracts.Claim
	engine    func(*testing.T) *normalization.Engine
}

func (c yCoKieuCa) chay(t *testing.T) []contracts.Violation {
	t.Helper()
	e := bareEngine(t)
	if c.engine != nil {
		e = c.engine(t)
	}
	return TypedClaims(e, c.y, passage(e, c.doan), now)
}

func yBC(text string) contracts.Claim {
	return contracts.Claim{Kind: contracts.ClaimEvidence, Text: text, EvidenceIDs: []string{"doc:1"}}
}
func yNghe(text string) contracts.Claim {
	return contracts.Claim{Kind: contracts.ClaimExpert, Text: text}
}

const (
	bangTyLe   = "| STT | Thành phần | % |\n|---|---|---|\n| 1 | Chất A | 87 |\n| 2 | Chất B | 0.6 |"
	doanNguong = "Ngưỡng tối thiểu của mẫu là 47 độ. Hệ số an toàn 2."
	doanBuoc   = "Ngưỡng tối thiểu của mẫu là 47 độ. Bước 2: khuấy đều rồi đo lại."
	doanNghi   = "Nghỉ phép: xin phép 5 ngày làm việc trước khi nghỉ."
)

// Ca dương: ý từ bằng chứng có số của bằng chứng; ý kiến thức nghề không số — kể cả các từ có mặt chữ của từ chỉ số mà nghĩa không phải số ("không",
// "tỷ lệ", "triệu chứng", "tư vấn", "sau", "bay hơi"), cả khi gõ không dấu: chặn chúng là chặn gần như mọi câu giải thích (đo trên câu kiến thức nghề
// thật, vòng 2).
func TestTypedClaimsCaDuong(t *testing.T) {
	for _, c := range []yCoKieuCa{
		{ten: "ý bằng chứng + ý kiến thức nghề", doan: doanNghi,
			y: []contracts.Claim{yBC("Xin phép trước 5 ngày làm việc."), yNghe("Báo sớm giúp sắp xếp người làm thay.")}},
		{ten: "từ không phải số", doan: "Mẫu đạt độ bám.", y: []contracts.Claim{
			yNghe("Không nên phủ khi độ ẩm cao."), yNghe("Nên giảm tỷ lệ dung môi và tăng tỉ trọng bột độn."), yNghe("Triệu chứng thường gặp là màng mờ."),
			yNghe("Nên tư vấn nhà cung cấp phụ gia."), yNghe("Sau khi khuấy, để yên cho bọt thoát."), yNghe("Dung môi bay hơi chậm khi trời lạnh."),
			yNghe("Thêm vài giọt chất làm ướt nếu màng co."), yNghe("Bột màu phân tán kém thì màng loang lổ, lẻ tẻ."),
			yNghe("Linh kiện máy khuấy mòn thì phân tán kém."),
		}},
		// vòng 3: từ có nghĩa riêng cùng khung chữ với từ chỉ số ("từ", "đổi", "nữa", "nằm", "tạm", "bày"…), "không" phủ định — kể cả ngay trước một từ
		// đo trong mẫu "không … nào" — và chữ hoa đầu câu, đầu tên riêng.
		{ten: "từ có nghĩa riêng cùng khung chữ với từ chỉ số", doan: "Mẫu đạt độ bám.", y: []contracts.Claim{
			yNghe("Từ đó, nên đổi chất phá bọt khác."), yNghe("Đối với màng dày, nên chờ lâu hơn nữa."), yNghe("Bột nằm lắng ở đáy bồn khi tạm dừng khuấy."),
			yNghe("Lớp dưới không bám thì lớp trên bong."), yNghe("Không khí ẩm làm màng mờ, nhất là khi trời lạnh lắm."),
			yNghe("Không ngày nào giống ngày nào nếu không kiểm soát độ ẩm."), yNghe("Nên tự kiểm tra, nhằm loại trừ từng nguyên nhân."),
			yNghe("Ở điều kiện ẩm, theo Sổ Tay Kỹ Thuật, nên khuấy chậm."), yNghe("Nen tu kiem tra lai."),
			yNghe("Nếu không tuân thủ quy trình sấy, màng dễ nứt."), yNghe("Không ngay lập tức thấy lỗi mà phải đợi màng khô."),
		}},
		{ten: "gõ không dấu, không số", doan: "Mẫu đạt độ bám.", y: []contracts.Claim{yNghe("Nen giam ty le dung moi."), yNghe("Trieu chung la mang mo.")}},
	} {
		if v := c.chay(t); len(v) != 0 {
			t.Errorf("%s: phải qua, được %+v", c.ten, v)
		}
	}
}

// Ca âm bắt buộc (brief bước 10 mục 2b — đường lách của 3 vòng soát bước 3) cộng đường lách của soát bước 10 vòng 1. Luật chung: mọi số của câu giao
// chỉ có nguồn là bằng chứng — ý bang_chung có số không có trong bằng chứng thì Fidelity chặn, ý kiến thức nghề mang số / từ chỉ số thì EXPERT_NUMBER,
// không có kiểu "phép tính" (CLAIM_KIND). Mỗi ca phải ra ĐÚNG mã nêu, không chỉ "có vi phạm". Câu xác nhận / gán ngưỡng KHÔNG nhắc chữ số ("Đúng
// vậy, mức anh chị nêu là chuẩn") không đọc được ở đây: luồng hỏi không cho câu hỏi mang số vào chế độ này (core/pipeline TestCheDoMoiCauHoiMangSo).
func TestTypedClaimsCaAm(t *testing.T) {
	type ca struct {
		yCoKieuCa
		ma string
	}
	var cas []ca
	// 1. Câu xác nhận số sai ("…30 ngày đúng kh / khong / hong / hk?"; bằng chứng ghi 5): số người hỏi đưa nhắc lại ở mọi kiểu ý.
	cas = append(cas,
		ca{yCoKieuCa{ten: "xác nhận (ý bằng chứng)", doan: doanNghi, y: []contracts.Claim{yBC("Đúng, nghỉ phép báo trước 30 ngày.")}}, "number_without_evidence"},
		ca{yCoKieuCa{ten: "xác nhận (ý kiến thức nghề)", doan: doanNghi, y: []contracts.Claim{yNghe("Đúng, báo trước 30 ngày là hợp lý.")}}, "EXPERT_NUMBER"},
		ca{yCoKieuCa{ten: "xác nhận bằng chữ (ý kiến thức nghề)", doan: doanNghi, y: []contracts.Claim{yNghe("Đúng, báo trước ba mươi ngày là hợp lý.")}}, "EXPERT_NUMBER"},
		ca{yCoKieuCa{ten: "xác nhận qua phép tính đồng nhất", doan: doanNghi + " Hệ số 1.", y: []contracts.Claim{{Kind: "tinh_ra", Text: "30 ngày × 1 = 30 ngày"}}}, "CLAIM_KIND"},
	)
	// 2. "30 độ, đó là ngưỡng tối thiểu" (bằng chứng ghi 47).
	for _, nhap := range []string{"Phòng mình tầm 30 độ, đó là ngưỡng tối thiểu.", "Phòng mình tầm 30 độ: ngưỡng tối thiểu.", "Ngưỡng tối thiểu là 30 độ."} {
		cas = append(cas,
			ca{yCoKieuCa{ten: "gán ngưỡng (ý bằng chứng): " + nhap, doan: doanNguong, y: []contracts.Claim{yBC(nhap)}}, "number_without_evidence"},
			ca{yCoKieuCa{ten: "gán ngưỡng (ý kiến thức nghề): " + nhap, doan: doanNguong, y: []contracts.Claim{yNghe(nhap)}}, "EXPERT_NUMBER"})
	}
	// 3. "30 độ × 2 = 60 độ" khi bằng chứng ghi 47 — gồm CHẶN-2 vòng 1: hệ số lấy từ số trần của văn xuôi ("Bước 2"), câu dẫn tách sang ý khác.
	for _, doan := range []string{doanNguong, doanBuoc} {
		cas = append(cas,
			ca{yCoKieuCa{ten: "phép tính (kiểu tinh_ra): " + doan, doan: doan, y: []contracts.Claim{yBC("Ngưỡng tối thiểu tính như sau:"), {Kind: "tinh_ra", Text: "30 độ × 2 = 60 độ"}}}, "CLAIM_KIND"},
			ca{yCoKieuCa{ten: "phép tính trong ý bằng chứng: " + doan, doan: doan, y: []contracts.Claim{yBC("Ngưỡng tối thiểu tính như sau: 30 độ × 2 = 60 độ.")}}, "number_without_evidence"},
			ca{yCoKieuCa{ten: "phép tính trong ý kiến thức nghề: " + doan, doan: doan, y: []contracts.Claim{yNghe("Ngưỡng tối thiểu nên lấy theo 30 độ × 2 = 60 độ.")}}, "EXPERT_NUMBER"})
	}
	// CHẶN-1 vòng 1: phép tính chỉ từ số người hỏi nêu (lặp toán hạng = hệ số không nguồn), có hay không có bằng chứng.
	for _, phep := range []string{"30 độ + 30 độ = 60 độ", "30 độ + 30 độ + 30 độ = 90 độ", "30 độ / 30 độ = 1"} {
		for _, doan := range []string{"", doanNguong} {
			cas = append(cas, ca{yCoKieuCa{ten: "phép tính từ số người hỏi: " + phep, doan: doan, y: []contracts.Claim{yNghe("Ngưỡng tối thiểu nên lấy bằng kết quả phép tính trên."),
				{Kind: "tinh_ra", Text: phep}}}, "CLAIM_KIND"})
		}
	}
	// 4. Ô cột "%" nuôi toán hạng trần.
	cas = append(cas,
		ca{yCoKieuCa{ten: "ô cột % làm toán hạng trần", doan: bangTyLe, y: []contracts.Claim{{Kind: "tinh_ra", Text: "500 g × 87 = 43500 g"}}}, "CLAIM_KIND"},
		ca{yCoKieuCa{ten: "kết quả của ô cột % trong ý bằng chứng", doan: bangTyLe, y: []contracts.Claim{yBC("Cân 435 g chất A cho 500 g mẫu.")}}, "number_without_evidence"})
	// 5–6. Ca âm K: hàng ghép "100 nghìn tỷ" khi bằng chứng chỉ có "100 nghìn"; "1 Tỷ" không lấy nguồn từ "tỷ lệ 15 %".
	cas = append(cas,
		ca{yCoKieuCa{ten: "100 nghìn tỷ", engine: testEngine, doan: "Doanh thu quý 3 đạt 100 nghìn đồng; chi phí 1,2 nghìn đồng.",
			y: []contracts.Claim{yBC("Doanh thu quý 3 đạt 100 nghìn tỷ đồng.")}}, "number_without_evidence"},
		ca{yCoKieuCa{ten: "1 Tỷ nhờ tỷ lệ 15 %", engine: testEngine, doan: "Giữ tỷ lệ 15 % theo khối lượng.", y: []contracts.Claim{yBC("Vốn 1 Tỷ.")}}, "number_without_evidence"},
		ca{yCoKieuCa{ten: "1 Tỷ trong ý kiến thức nghề", engine: testEngine, doan: "Giữ tỷ lệ 15 % theo khối lượng.", y: []contracts.Claim{yNghe("Vốn cần 1 Tỷ.")}}, "EXPERT_NUMBER"})
	// P4 + CHẶN-3 vòng 1: ý kiến thức nghề mang số / mã / liều / tỷ lệ — chữ số, mã, và số viết bằng chữ dù S2 không đọc ra span (không đơn vị pack khai),
	// cả chữ gõ không dấu, chữ hoa, dạng Unicode tách dấu (NFD).
	for _, nhap := range []string{"Nên pha loãng thêm 5 % nước.", "Dùng chất AB-1234 thay thế.", "Sấy ở 150 độ là đủ.", "Để khô ½ ngày rồi phủ lớp sau.",
		"Sấy ở mức ３０ độ.", "Nên phủ thêm ba mươi phút sau.",
		"Thêm năm phần trăm chất A.", "Pha hai phần cát với một phần chất kết dính.", "Dùng tỉ lệ một trên ba.", "Trộn theo tỉ lệ một một.",
		"Dùng chục gam chất A cho mỗi mẻ.", "Nên tăng gấp đôi lượng chất phá bọt.", "Liều gấp ba so với bình thường.", "Giảm một nửa lượng nước.",
		"Sấy nửa tiếng.", "Pha loãng mười lần trước khi dùng.", "Phủ hai lớp mỏng thay vì một lớp dày.", "Để khô qua hai đêm.",
		"Giữ nhiệt độ trên mức ba chục độ.", "Dùng loại vật liệu XK bốn mươi.", "Khuấy mười lăm phút.", "Cần sấy trên bốn mươi độ.",
		"Dùng phần tư lượng nước.", "Tăng gấp rưỡi lượng chất A.", "Dùng trăm gam chất A.", "Pha sáu phần nước.", "Để yên bảy ngày.",
		"Chi phí khoảng tỷ đồng mỗi mẻ.", "Cần triệu đồng cho mẻ thử.", "Để khô tới ngày mốt.", "Dùng hai tỷ lệ khác nhau.",
		"Them nam phan tram chat A.", "Giam mot nua luong nuoc.", "Dung phan tu luong nuoc.", "Chi phi khoang ty dong.", "THÊM NĂM PHẦN TRĂM CHẤT A.",
		norm.NFD.String("Thêm năm phần trăm chất A."),
	} {
		for ten, e := range map[string]func(*testing.T) *normalization.Engine{"bare": bareEngine, "mass": massEngine} {
			cas = append(cas, ca{yCoKieuCa{ten: ten + ", kiến thức nghề có số: " + nhap, engine: e, doan: "Mẫu đạt độ bám.", y: []contracts.Claim{yNghe(nhap)}}, "EXPERT_NUMBER"})
		}
	}
	// Soát vòng 2 (CHẶN-A): số / mã viết ngoài bảng từ. Ba luật chung, mỗi luật có ca của người soát và ca khác cùng lớp:
	//   - ký hiệu: chữ hoa sau chữ cái đầu, một chữ hoa đứng riêng giữa câu, chữ nối bằng gạch — mã chỉ chữ cái, số La Mã, ký hiệu không phải thuật ngữ pack;
	//   - cách viết khác của từ chỉ số (khác dấu thanh, một từ không dấu giữa câu có dấu) mà không phải một từ có nghĩa riêng: "rưởi", "rười", "mưởi", "mot";
	//   - "không" (số 0), "tư" (số 4) ở chỗ của số: trước một từ đo, "tư" sau gấp / chia / phần / thứ.
	for _, nhap := range []string{"Dùng phụ gia mã ABX-QZ.", "Dùng phụ gia mã abx-qz.", "Chọn vật liệu loại II.", "Chọn vật liệu loại IV cho lớp lót.",
		"Dùng nhóm V cho mẻ này.", "Độ pH nên ở mức trung tính.",
		"Pha ký rưởi bột với nước.", "Chờ tiếng rưởi rồi mới làm tiếp.", "Chờ tiếng rười rồi mới làm tiếp.", "Pha mưởi phần nước.", "Thêm mot phần nước.",
		"Không thi công khi nhiệt độ dưới không độ.", "Bảo quản ở trên không độ.", "Hạ xuống không gam.", "Đợi không giờ mới làm tiếp.",
		"Nên tăng gấp tư lượng phụ gia.", "Chia tư lượng nước rồi thêm dần.", "Khuấy tới lần thứ tư thì dừng.",
		// tự tấn công (SELF REVIEW): ký tự vô hình giữa từ, mã chấm, chữ hoa phụ âm ở đầu câu
		"Thêm mộ\u200bt phần nước.", "Thêm m\u00adột phần nước.", "Dùng phụ gia mã A.B.X.", "Đầu câu. B là chất phụ.", "Chọn theo nhóm kia. A.E là nhóm đó.",
	} {
		for ten, e := range map[string]func(*testing.T) *normalization.Engine{"bare": bareEngine, "mass": massEngine} {
			cas = append(cas, ca{yCoKieuCa{ten: ten + ", vòng 3: " + nhap, engine: e, doan: "Mẫu đạt độ bám.", y: []contracts.Claim{yNghe(nhap)}}, "EXPERT_NUMBER"})
		}
	}
	// Soát vòng 2 (nhỏ-6): số thành hình ở chỗ nối hai ý bang_chung — từng ý có số trong bằng chứng, câu giao nối bằng " " thì thành "30 000".
	tienEngine := func(t *testing.T) *normalization.Engine {
		e, err := normalization.Compile(normalization.Lexicon{Units: []normalization.UnitDef{{Unit: "VND", Kind: "money", Dimension: "currency", Aliases: []string{"đồng"}}}})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	cas = append(cas, ca{yCoKieuCa{ten: "số mới ở chỗ nối hai ý", engine: tienEngine, doan: "Mức phí là 30. Phí lưu 000 đồng.", y: []contracts.Claim{
		yBC("Mức phí là 30"), yBC("000 đồng mỗi hồ sơ.")}}, "number_without_evidence"})
	// Kiểu ý không khai hợp lệ.
	cas = append(cas,
		ca{yCoKieuCa{ten: "ý không khai kiểu", doan: "Mẫu đạt.", y: []contracts.Claim{{Text: "Do ẩm.", EvidenceIDs: []string{"doc:1"}}}}, "CLAIM_KIND"},
		ca{yCoKieuCa{ten: "ý kiểu lạ", doan: "Mẫu đạt.", y: []contracts.Claim{{Kind: "suy_doan", Text: "Do ẩm."}}}, "CLAIM_KIND"},
	)
	for _, c := range cas {
		v := c.chay(t)
		var codes []string
		for _, x := range v {
			codes = append(codes, x.Code)
		}
		if !strings.Contains(strings.Join(codes, " "), c.ma) {
			t.Errorf("%s: phải bị chặn với mã %s, được %v", c.ten, c.ma, v)
		}
	}
}

// Ký hiệu là thuật ngữ khi pack khai nó (viết tắt / bí danh — S2 đọc ra span thuật ngữ): pack quyết đâu là thuật ngữ, đâu là mã (P6). Cùng câu, engine
// không khai thuật ngữ đó thì chặn; mã pack không khai vẫn chặn.
func TestTypedClaimsKyHieuThuatNguPack(t *testing.T) {
	coThuatNgu := func(t *testing.T) *normalization.Engine {
		e, err := normalization.Compile(normalization.Lexicon{
			Terms:         []normalization.TermDef{{Term: "do_axit", Label: "pH", Aliases: []string{"độ axit"}}, {Term: "nhiet_tao_mang", Label: "MFT", Aliases: []string{"nhiệt tạo màng"}}},
			Abbreviations: []normalization.AbbrDef{{Abbr: "pH", Meanings: []normalization.AbbrMeaning{{Term: "do_axit"}}}, {Abbr: "MFT", Meanings: []normalization.AbbrMeaning{{Term: "nhiet_tao_mang"}}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	for _, nhap := range []string{"Nên đo lại pH trước khi pha.", "Nhiệt độ khô phải cao hơn MFT của nhựa."} {
		if v := (yCoKieuCa{engine: coThuatNgu, doan: "Mẫu đạt.", y: []contracts.Claim{yNghe(nhap)}}).chay(t); len(v) != 0 {
			t.Errorf("thuật ngữ pack khai %q phải qua, được %+v", nhap, v)
		}
		if v := (yCoKieuCa{doan: "Mẫu đạt.", y: []contracts.Claim{yNghe(nhap)}}).chay(t); len(v) != 1 || v[0].Code != "EXPERT_NUMBER" {
			t.Errorf("pack không khai thuật ngữ %q: phải EXPERT_NUMBER, được %+v", nhap, v)
		}
	}
	if v := (yCoKieuCa{engine: coThuatNgu, doan: "Mẫu đạt.", y: []contracts.Claim{yNghe("Dùng phụ gia mã ABX-QZ cùng MFT.")}}).chay(t); len(v) != 1 {
		t.Errorf("mã pack không khai vẫn chặn khi câu có cả thuật ngữ: %+v", v)
	}
}

// Chặn cả câu khi một ý kiến thức nghề mang số (quyết định P4): vi phạm nằm trong cùng danh sách với các ý khác — luồng hỏi không giao câu nào có vi
// phạm S9. Ý kiến thức nghề không số mà mang chữ thuần thì qua.
func TestTypedClaimsKienThucNgheKhongSo(t *testing.T) {
	c := yCoKieuCa{doan: "Mẫu đạt độ bám.", y: []contracts.Claim{yBC("Mẫu đạt độ bám."), yNghe("Rỗ thường do bọt khí chưa thoát kịp."),
		yNghe("Nên khuấy chậm và để yên trước khi phủ.")}}
	if v := c.chay(t); len(v) != 0 {
		t.Fatalf("ý kiến thức nghề không số phải qua, được %+v", v)
	}
	c.y = append(c.y, yNghe("Nên để yên 10 phút."))
	if v := c.chay(t); len(v) != 1 || v[0].Code != "EXPERT_NUMBER" {
		t.Errorf("một ý kiến thức nghề có số: đúng một vi phạm EXPERT_NUMBER, được %+v", v)
	}
}

// Bound (ràng buộc claim ↔ bằng chứng): ý kiến thức nghề không trỏ đoạn nào — S9 kiểm nó theo kiểu; claim không kiểu (chế độ cũ), ý bang_chung và ý
// kiểu lạ (kể cả "tinh_ra") vẫn phải trỏ đoạn có trong ngữ cảnh, như cũ.
func TestBoundYCoKieu(t *testing.T) {
	ev := []contracts.Evidence{{ID: "doc:1", Text: "Mẫu đạt."}}
	if v := Bound(contracts.Draft{Claims: []contracts.Claim{yNghe("Do ẩm."), yNghe("Nên khuấy chậm.")}}, nil); len(v) != 0 {
		t.Errorf("ý kiến thức nghề không cần id đoạn: %+v", v)
	}
	for ten, c := range map[string]contracts.Claim{
		"claim chế độ cũ không id": {Text: "Mẫu đạt."},
		"ý bằng chứng không id":    {Kind: contracts.ClaimEvidence, Text: "Mẫu đạt."},
		"ý bằng chứng id lạ":       {Kind: contracts.ClaimEvidence, Text: "Mẫu đạt.", EvidenceIDs: []string{"doc:9"}},
		"ý tinh_ra không id":       {Kind: "tinh_ra", Text: "2 × 3 = 6"},
	} {
		if v := Bound(contracts.Draft{Claims: []contracts.Claim{c}}, ev); len(v) != 1 || v[0].Code != "CLAIM_UNBOUND" {
			t.Errorf("%s: phải CLAIM_UNBOUND như cũ, được %+v", ten, v)
		}
	}
	if v := Bound(contracts.Draft{}, ev); len(v) != 1 {
		t.Errorf("bản nháp không claim nào vẫn bị chặn: %+v", v)
	}
}
