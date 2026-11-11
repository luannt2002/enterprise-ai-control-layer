package normalization

import (
	"slices"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// numSpan là một span số mong đợi: giá trị và đơn vị (rỗng = số trần).
type numSpan struct{ number, unit string }

// numberSpans lấy span số (số trần, lượng, tiền) của text.
func numberSpans(e *Engine, text string) []numSpan {
	var out []numSpan
	for _, sp := range e.Normalize(text, Options{Now: now}).Spans {
		switch sp.Kind {
		case contracts.ValueNumber, contracts.ValueQuantity, contracts.ValueMoney:
			out = append(out, numSpan{sp.Value.Number, sp.Value.Unit})
		}
	}
	return out
}

// Bộ nhãn span số của bước 2 (ngữ pháp cụm số): từ chỉ hàng chỉ là số khi nằm trong một cụm số có lõi (chữ số, "mười", "rưỡi"); hàng ghép
// là một span; chỉ so bỏ dấu khi cụm gõ không dấu; hàng đứng một mình chỉ là số (nói tắt) khi đơn vị đứng ngay sau. want là SỰ THẬT của câu,
// không phải cách bộ đọc đang đọc. noUnits: lexicon không khai đơn vị nào (như pack có units rỗng). known: lý do bộ đọc CỐ Ý lệch nhãn — reads
// ghim đúng cái bộ đọc trả (đổi là đỏ), ca vẫn tính vào precision / recall theo want.
var cumSoLabels = []struct {
	group, text string
	want        []numSpan
	noUnits     bool
	known       string
	reads       []numSpan
}{
	// 7 span sai đã biết trong câu hỏi thật (viết lại bằng chữ chung) và cùng lớp: từ chỉ hàng đứng ngoài cụm số
	{"sai-da-biet", "giữ nguyên tỷ lệ thành phần thì sản phẩm thế nào", nil, false, "", nil},
	{"sai-da-biet", "hoạt chất chiếm bao nhiêu phần trăm", nil, false, "", nil},
	{"sai-da-biet", "mặt nước nổi bọt li ti, có cách nào không", nil, false, "", nil},
	{"sai-da-biet", "liệt kê phiếu kiểm của công ty: mỗi nguyên liệu", nil, false, "", nil},
	{"sai-da-biet", "tỉ lệ pha chất A với chất B là bao nhiêu", nil, false, "", nil},
	{"sai-da-biet", "phiếu của công ty (cột A) là công thức cuối", nil, false, "", nil},
	{"sai-da-biet", "so phiếu của công ty giúp em", nil, false, "", nil},
	{"cung-lop", "Triệu chứng là sốt nhẹ.", nil, false, "", nil},
	{"cung-lop", "Tính theo phần trăm khối lượng.", nil, false, "lỗi có sẵn từ HEAD: \"trăm\" + đơn vị \"khối\" (của \"khối lượng\") thành 100 m3; tách \"phần trăm\" cần từ điển", []numSpan{{"100", "m3"}}},
	{"cung-lop", "Hàng nghìn mẫu đã thử.", nil, false, "", nil},
	{"cung-lop", "Doanh thu hàng tỷ.", nil, false, "", nil},
	{"cung-lop", "nguyên tố Ti trong mẫu", nil, false, "", nil},
	{"cung-lop", "tính theo phần trăm", nil, true, "", nil},
	// chỉ so bỏ dấu khi cụm gõ không dấu: "ty" cạnh "công" (có dấu) không phải "tỷ"
	{"khong-dau", "công ty hai thành viên", nil, false, "", nil},
	{"khong-dau", "bon nghin lit", []numSpan{{"4000", "L"}}, false, "", nil},
	{"khong-dau", "mot nghin hai lit", []numSpan{{"1200", "L"}}, false, "", nil},
	// "lẻ" / "linh" không có chữ số theo sau không phải lõi: "ty le" (gõ không dấu của "tỷ lệ") không thành "tỷ lẻ" = 1 tỷ
	{"khong-dau", "ty le 15 %", []numSpan{{"15", "%"}}, false, "", nil},
	{"khong-dau", "con le lit nao khong", nil, false, "", nil},
	// D-OP-14: hàng + rưỡi / chữ số theo sau (dạng có trong test hiện có)
	{"d-op-14", "nghìn rưỡi lít", []numSpan{{"1500", "L"}}, false, "", nil},
	{"d-op-14", "giá triệu hai đồng", []numSpan{{"1200000", "VND"}}, false, "", nil},
	{"d-op-14", "trăm hai", []numSpan{{"120", ""}}, false, "", nil},
	{"d-op-14", "một nghìn hai lít", []numSpan{{"1200", "L"}}, false, "", nil},
	{"d-op-14", "hai trăm năm lít", []numSpan{{"250", "L"}}, false, "", nil},
	{"d-op-14", "ba nghìn tám lít", []numSpan{{"3800", "L"}}, false, "", nil},
	{"d-op-14", "một tỷ hai", []numSpan{{"1200000000", ""}}, false, "", nil},
	{"d-op-14", "mười nghìn hai", []numSpan{{"10200", ""}}, false, "", nil},
	{"d-op-14", "ba nghìn tám rưỡi lít", []numSpan{{"3850", "L"}}, false, "", nil},
	{"d-op-14", "một trăm hai rưỡi", []numSpan{{"125", ""}}, false, "", nil},
	{"d-op-14", "hai triệu rưỡi", []numSpan{{"2500000", ""}}, false, "", nil},
	{"d-op-14", "ba trăm rưỡi", []numSpan{{"350", ""}}, false, "", nil},
	{"d-op-14", "nghìn lẻ một đêm", []numSpan{{"1001", ""}}, false, "", nil},
	{"d-op-14", "hai nghìn tỷ rưỡi", []numSpan{{"2500000000000", ""}}, false, "", nil},
	// chữ số + hàng / phần trăm / %, hàng ghép thành một span
	{"chu-so", "vốn 2 tỷ", []numSpan{{"2000000000", ""}}, false, "", nil},
	{"chu-so", "tăng 20 phần trăm", []numSpan{{"20", "%"}}, false, "", nil},
	{"chu-so", "thêm 15 %", []numSpan{{"15", "%"}}, false, "", nil},
	{"chu-so", "cho 0,2% chất A", []numSpan{{"0.2", "%"}}, false, "", nil},
	{"chu-so", "tăng 20 phần trăm", []numSpan{{"20", ""}}, true, "", nil},
	{"chu-so", "Doanh thu 100 nghìn tỷ đồng", []numSpan{{"100000000000000", "VND"}}, false, "", nil},
	{"chu-so", "Chi phí 1,2 nghìn tỷ.", []numSpan{{"1200000000000", ""}}, false, "", nil},
	{"chu-so", "Lãi 50 ngàn tỷ đồng.", []numSpan{{"50000000000000", "VND"}}, false, "", nil},
	{"chu-so", "dự toán 2 trăm triệu", []numSpan{{"200000000", ""}}, false, "", nil},
	{"chu-so", "hai nghìn tỷ", []numSpan{{"2000000000000", ""}}, false, "", nil},
	{"chu-so", "một trăm nghìn tỷ", []numSpan{{"100000000000000", ""}}, false, "", nil},
	{"chu-so", "ba tỷ hai trăm triệu", []numSpan{{"3200000000", ""}}, false, "", nil},
	{"chu-so", "giá 3 triệu đồng", []numSpan{{"3000000", "VND"}}, false, "", nil},
	{"chu-so", "4k lít", []numSpan{{"4000", "L"}}, false, "", nil},
	{"chu-so", "bốn ngàn lít", []numSpan{{"4000", "L"}}, false, "", nil},
	{"chu-so", "hai mươi mốt người", []numSpan{{"21", "person"}}, false, "", nil},
	{"chu-so", "Sau mười ngày thì đo lại", []numSpan{{"10", ""}}, false, "", nil},
	// "tỷ lệ" cạnh số
	{"ty-le", "tỷ lệ 15 %", []numSpan{{"15", "%"}}, false, "", nil},
	{"ty-le", "Tỷ lệ 15%.", []numSpan{{"15", "%"}}, false, "", nil},
	{"ty-le", "tỷ lệ 15%", []numSpan{{"15", ""}}, true, "", nil},
	{"ty-le", "pha theo một tỷ lệ nhất định", nil, false, `nợ P7: "<số> tỷ lệ" cần từ điển tách từ, chưa có ca thật`, []numSpan{{"1000000000", ""}}},
	{"ty-le", "Có 2 tỷ lệ cần xét.", []numSpan{{"2", ""}}, false, `nợ P7: "<số> tỷ lệ" cần từ điển tách từ, chưa có ca thật`, []numSpan{{"2000000000", ""}}},
	{"ty-le", "Có 2 triệu tỷ lệ cần xét.", []numSpan{{"2000000", ""}}, false, `nợ P7: "<số> tỷ lệ" cần từ điển tách từ, chưa có ca thật; ghép hàng sau chữ số giữ "100 nghìn tỷ đồng" khi pack không khai đơn vị tiền`, []numSpan{{"2000000000000000", ""}}},
	{"ty-le", "100 nghìn tỷ lệ", []numSpan{{"100000", ""}}, false, `nợ P7: "<số> tỷ lệ" cần từ điển tách từ, chưa có ca thật`, []numSpan{{"100000000000000", ""}}},
	// trộn dấu: cụm gõ không dấu trong câu có dấu vẫn đọc; trộn TRONG cụm thì không đọc (fail-closed), không đọc thành số khác.
	// "03", "02": số hiệu viết bằng chữ số — nhãn theo BỘ ĐỌC (S2 coi mọi dãy chữ số là span số; tầng sau che tên thực thể).
	{"tron-dau", "Máy 03 cấp ba nghin tam tram lit dầu", []numSpan{{"3", ""}, {"3800", "L"}}, false, "", nil},
	{"tron-dau", "Lu 02 nhận hai nghin ruoi lit", []numSpan{{"2", ""}, {"2500", "L"}}, false, "", nil},
	{"tron-dau", "Lãi hai trieu ruoi", []numSpan{{"2500000", ""}}, false, "", nil},
	{"tron-dau", "giá ba tram nghin", []numSpan{{"300000", "VND"}}, false, "", nil},
	// dấu không nhất quán trong cụm hay ở mép cụm: cụm có từ chỉ hàng và đơn vị đứng ngay sau thì vẫn đọc trên cả cụm (nói tắt); không đơn vị thì
	// không đọc (fail-closed) — và đuôi có dấu không được đọc lại thành số khác
	{"tron-dau", "cấp hai nghìn tam tram lít", []numSpan{{"2800", "L"}}, false, "", nil},
	{"tron-dau", "cấp hai nghin tám trăm lít", []numSpan{{"2800", "L"}}, false, "", nil},
	{"tron-dau", "cấp hai nghin tám trăm cho máy", []numSpan{{"2800", ""}}, false, "dấu không nhất quán, không có đơn vị theo sau: fail-closed (đuôi có dấu không thành 800)", nil},
	// không dấu + đơn vị có dấu
	{"khong-dau-don-vi", "cấp ba nghin tam tram lít", []numSpan{{"3800", "L"}}, false, "", nil},
	{"khong-dau-don-vi", "giá ba tram nghin đồng", []numSpan{{"300000", "VND"}}, false, "", nil},
	{"khong-dau-don-vi", "dùng dầu hết năm trăm nghin đồng à?", []numSpan{{"500000", "VND"}}, false, "", nil},
	{"khong-dau-don-vi", "dùng dầu hết hai nghin đồng à?", []numSpan{{"2000", "VND"}}, false, "", nil},
	{"khong-dau-don-vi", "dùng dầu hết hai trieu ruoi đ à?", []numSpan{{"2500000", "VND"}}, false, "", nil},
	{"khong-dau-don-vi", "dùng dầu hết hai trieu ruoi vnđ à?", []numSpan{{"2500000", "VND"}}, false, "", nil},
	{"khong-dau-don-vi", "dùng dầu hết trieu đồng à?", []numSpan{{"1000000", "VND"}}, false, "", nil},
	{"khong-dau-don-vi", "dùng dầu hết ty đồng à?", []numSpan{{"1000000000", "VND"}}, false, "", nil},
	// đại diện của ma trận vòng 4 (scratchpad b2/win/matran): chữ số + hàng gõ không dấu + đơn vị có dấu; "trăm" + đơn vị; lỗi có sẵn ghim nguyên
	{"ma-tran", "dùng hết trăm đồng dầu à?", []numSpan{{"100", "VND"}}, false, "", nil},
	{"ma-tran", "dùng hết tram đồng dầu à?", []numSpan{{"100", "VND"}}, false, "", nil},
	{"ma-tran", "dùng hết 2 triệu đồng dầu à?", []numSpan{{"2000000", "VND"}}, false, "", nil},
	{"ma-tran", "dùng hết 500 nghin đồng dầu à?", []numSpan{{"500000", "VND"}}, false, "lỗi có sẵn từ HEAD: hậu tố nhân không dấu trong câu có dấu không ghép vào chữ số — vẫn có span tiền như luật cũ", []numSpan{{"500", ""}, {"1000", "VND"}}},
	{"ma-tran", "dùng hết 2 ty đồng dầu à?", []numSpan{{"2000000000", "VND"}}, false, "lỗi có sẵn từ HEAD: như \"500 nghin đồng\"", []numSpan{{"2", ""}, {"1000000000", "VND"}}},
	{"ma-tran", "dùng hết 2 triệu rưỡi đồng dầu à?", []numSpan{{"2500000", "VND"}}, false, "lỗi có sẵn từ HEAD: \"rưỡi\" sau hậu tố nhân chặn đơn vị", []numSpan{{"2000000", ""}}},
	{"ma-tran", "dùng hết 2 nghìn dong dầu à?", []numSpan{{"2000", "VND"}}, false, "lỗi có sẵn từ HEAD: \"dong\" không dấu không khớp đơn vị trong câu có dấu", []numSpan{{"2000", ""}}},
	{"ma-tran", "cấp hai nghin dầu", []numSpan{{"2000", "L"}}, false, "dấu không nhất quán, sau là thuật ngữ chứ không phải đơn vị: fail-closed (luật cũ đọc 2.000 L)", nil},
	{"khong-dau-don-vi", "Công ty Đồng Tâm cấp dầu", nil, false, "\"công ty\" + tên riêng trùng đơn vị tiền: \"ty\" thành 1 tỷ đồng (0 lần ở kho / câu thật)", []numSpan{{"1000000000", "VND"}}},
	{"tron-dau", "về nhà sau giờ làm", nil, false, "", nil},
	{"tron-dau", "Sau công đoạn này", nil, false, "", nil},
	// hàng đứng một mình + đơn vị: nói tắt (1 × hàng), có cờ colloquial; "trăm" không thuộc lớp này
	{"hang-don-vi", "cấp nghìn lít dầu", []numSpan{{"1000", "L"}}, false, "", nil},
	{"hang-don-vi", "Vốn tỷ đồng.", []numSpan{{"1000000000", "VND"}}, false, "", nil},
	{"hang-don-vi", "dùng dầu hết triệu đồng à?", []numSpan{{"1000000", "VND"}}, false, "", nil},
	{"hang-don-vi", "khoảng trăm triệu đồng", []numSpan{{"100000000", "VND"}}, false, "", nil},
	{"hang-don-vi", "Doanh thu nghìn tỷ đồng", []numSpan{{"1000000000000", "VND"}}, false, "", nil},
	{"hang-don-vi", "Vốn tỷ đồng.", []numSpan{{"1000000000", ""}}, true, "lexicon không khai đơn vị tiền: hàng đứng một mình không có đơn vị theo sau", nil},
	{"hang-don-vi", "Doanh thu nghìn tỷ.", []numSpan{{"1000000000000", ""}}, false, "hàng đứng một mình chỉ là số khi đơn vị đứng ngay sau", nil},
	{"hang-don-vi", "đạt trăm phần trăm", []numSpan{{"100", "%"}}, false, "", nil},
	{"hang-don-vi", "tầm trăm lít", []numSpan{{"100", "L"}}, false, "", nil},
}

// TestCumSoBoNhan chấm bộ đọc số trên bộ nhãn: mọi ca (trừ ca hoãn) phải đúng tuyệt đối; in precision / recall của toàn bộ.
func TestCumSoBoNhan(t *testing.T) {
	full := mustEngine(t)
	bare, err := Compile(Lexicon{Multipliers: testLexicon.Multipliers})
	if err != nil {
		t.Fatal(err)
	}
	var tp, fp, fn int
	for _, c := range cumSoLabels {
		e := full
		if c.noUnits {
			e = bare
		}
		got := numberSpans(e, c.text)
		left := slices.Clone(c.want)
		var extra []numSpan
		for _, g := range got {
			if k := slices.Index(left, g); k >= 0 {
				tp++
				left = slices.Delete(left, k, k+1)
				continue
			}
			fp++
			extra = append(extra, g)
		}
		fn += len(left)
		if c.known != "" {
			if !slices.Equal(got, c.reads) {
				t.Errorf("[%s] GHIM %q: bộ đọc trả %v, ghim %v (%s)", c.group, c.text, got, c.reads, c.known)
			} else if len(extra)+len(left) > 0 {
				t.Logf("[%s] LỆCH CÓ CHỦ Ý %q: thừa %v, thiếu %v — %s", c.group, c.text, extra, left, c.known)
			}
			continue
		}
		if len(extra)+len(left) > 0 {
			t.Errorf("[%s] %q (noUnits=%v): đọc %v, nhãn %v — thừa %v, thiếu %v", c.group, c.text, c.noUnits, got, c.want, extra, left)
		}
	}
	t.Logf("bộ nhãn %d cụm: TP=%d FP=%d FN=%d precision=%.3f recall=%.3f", len(cumSoLabels), tp, fp, fn,
		float64(tp)/float64(tp+fp), float64(tp)/float64(tp+fn))
}

// Hàng đứng một mình trước đơn vị là cách nói tắt: span của nó mang cờ chưa đọc chắc, nên cổng phán quyết (ADR-0009 luật 5) không phán quyết,
// còn S4 / S9 vẫn thấy span tiền / lượng. Cụm có lõi thì không.
func TestCumSoHangDungMotMinhLaNoiTat(t *testing.T) {
	for _, c := range []struct {
		in   string
		want bool
	}{{"tỷ đồng", true}, {"nghìn lít", true}, {"trăm triệu đồng", true}, {"nghìn tỷ đồng", true}, {"hai tỷ đồng", false}, {"một nghìn lít", false}, {"nghìn rưỡi lít", false},
		{"1,2 nghìn", false}, {"3 tỷ đồng", false}, {"100 nghìn tỷ đồng", false},
		{"ba tram nghin đồng", true}, {"năm trăm nghin đồng", true}, {"ba nghin tam tram lit", false}} {
		if got := AmbiguousNumberWords(c.in); got != c.want {
			t.Errorf("AmbiguousNumberWords(%q) = %v, muốn %v", c.in, got, c.want)
		}
	}
}
