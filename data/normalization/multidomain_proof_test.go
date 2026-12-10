package normalization_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"go.yaml.in/yaml/v3"
	"golang.org/x/text/unicode/norm"
)

func TestMultiDomainNormalizationProof(t *testing.T) {
	now := time.Date(2026, 10, 20, 9, 0, 0, 0, time.FixedZone("ICT", 7*3600))

	t.Run("Case1_Spa_ZeroHardcode", func(t *testing.T) {
		lex := normalization.Lexicon{
			Units: []normalization.UnitDef{
				{Unit: "session", Kind: "quantity", Dimension: "treatment", ToBase: "1", Aliases: []string{"buổi", "buoi"}},
				{Unit: "course", Kind: "quantity", Dimension: "treatment", ToBase: "10", Aliases: []string{"liệu trình", "lieu trinh"}},
				{Unit: "VND", Kind: "money", Dimension: "currency", ToBase: "1", Aliases: []string{"đ", "đồng", "vnd"}},
			},
			Multipliers:   []normalization.MultiplierDef{{Factor: "1000", Aliases: []string{"k"}}, {Factor: "1000000", Aliases: []string{"tr"}}},
			ApproxMarkers: []string{"khoảng", "khoang", "tầm", "~"},
			Terms: []normalization.TermDef{
				{Term: "treatment_pkg", Label: "liệu trình", Aliases: []string{"gói chăm sóc", "goi cham soc"}, DefaultUnit: "session"},
				{Term: "receptionist", Label: "lễ tân", Aliases: []string{"lễ tân", "le tan"}},
				{Term: "price", Label: "giá", Aliases: []string{"giá", "gia"}, DefaultUnit: "VND"},
			},
			Abbreviations: []normalization.AbbrDef{
				{Abbr: "LT", Meanings: []normalization.AbbrMeaning{
					{Term: "treatment_pkg", WhenNextDimension: "treatment"},
					{Term: "receptionist", Default: true},
				}},
			},
			Codes: []normalization.CodeDef{
				{Type: "customer", Pattern: `(?i)KH-?(?P<n>\d{4})`, Format: "KH-{n}", Upper: true},
			},
		}
		eng, err := normalization.Compile(lex)
		if err != nil {
			t.Fatalf("Compile Spa lexicon: %v", err)
		}

		// Input không dấu + ngày tương đối + mã KH + số ước lượng + quy đổi liệu trình + tiền viết tắt "tr"
		in := eng.Normalize("hom qua khach kh0123 mua khoang 2 lieu trinh gia 15tr", normalization.Options{Now: now})
		if in.HasBlockingIssues() {
			t.Fatalf("không kỳ vọng blocking issues: invalid=%v amb=%v", in.InvalidDates, in.Ambiguities)
		}
		for _, sp := range in.Spans {
			if err := sp.Validate(); err != nil {
				t.Fatalf("Span không hợp lệ %+v: %v", sp, err)
			}
		}

		dates := in.SpansOf(contracts.ValueDate)
		if len(dates) != 1 || dates[0].Value.Text != "2026-10-19" {
			t.Fatalf("date = %+v; muốn 2026-10-19", dates)
		}
		codes := in.SpansOf(contracts.ValueCode)
		if len(codes) != 1 || codes[0].Value.Text != "KH-0123" {
			t.Fatalf("code = %+v; muốn KH-0123", codes)
		}
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || !qtys[0].Value.Approx {
			t.Fatalf("quantity = %+v; muốn 1 span Approx=true", qtys)
		}
		converted, err := eng.Convert(qtys[0].Value, "session")
		if err != nil || converted.Number != "20" || converted.Unit != "session" {
			t.Fatalf("Convert(2 course → session) = %+v, err=%v; muốn 20 session", converted, err)
		}
		moneys := in.SpansOf(contracts.ValueMoney)
		if len(moneys) != 1 || moneys[0].Value.Number != "15000000" || moneys[0].Value.Unit != "VND" {
			t.Fatalf("money = %+v; muốn 15000000 VND", moneys)
		}

		// Viết tắt mơ hồ "LT: 5" → bắt buộc trả Ambiguities, không đoán bừa
		ambIn := eng.Normalize("LT: 5", normalization.Options{Now: now})
		if !ambIn.HasBlockingIssues() || len(ambIn.Ambiguities) != 1 {
			t.Fatalf("kỳ vọng bắt Ambiguity cho 'LT: 5', nhận: %+v", ambIn.Ambiguities)
		}

		// Ngày không có thật trên lịch → bắt buộc ghi vào InvalidDates
		badDateIn := eng.Normalize("dat lich ngay 31/02 cho KH-0123", normalization.Options{Now: now})
		if !badDateIn.HasBlockingIssues() || len(badDateIn.InvalidDates) != 1 {
			t.Fatalf("kỳ vọng bắt InvalidDates cho '31/02', nhận: %+v", badDateIn.InvalidDates)
		}
		t.Logf("[Spa OK] Canonical=%q | Converted=%s %s (Approx=%v) | Money=%s %s | Ambiguities=%d | InvalidDates=%v",
			in.Canonical, converted.Number, converted.Unit, qtys[0].Value.Approx, moneys[0].Value.Number, moneys[0].Value.Unit, len(ambIn.Ambiguities), badDateIn.InvalidDates)
	})

	t.Run("Case2_FnB_Warehouse_DecimalAndNumWords", func(t *testing.T) {
		lex := normalization.Lexicon{
			Units: []normalization.UnitDef{
				{Unit: "can", Kind: "quantity", Dimension: "pack", ToBase: "1", Aliases: []string{"lon"}},
				{Unit: "case", Kind: "quantity", Dimension: "pack", ToBase: "24", Aliases: []string{"thùng", "thung"}},
				{Unit: "VND", Kind: "money", Dimension: "currency", ToBase: "1", Aliases: []string{"đ", "đồng", "vnd"}},
				{Unit: "USD", Kind: "money", Dimension: "currency_usd", ToBase: "1", Aliases: []string{"usd", "đô"}},
			},
			Codes: []normalization.CodeDef{
				{Type: "po", Pattern: `(?i)PO-(?P<y>\d{4})-(?P<n>\d{3})`, Format: "PO-{y}-{n}", Upper: true},
			},
		}
		eng, err := normalization.Compile(lex)
		if err != nil {
			t.Fatalf("Compile F&B lexicon: %v", err)
		}

		// Số viết bằng chữ tiếng Việt + mã đơn hàng + quy đổi thùng → lon + cộng chính xác bằng decimal
		in := eng.Normalize("Đơn PO-2026-009 nhập 3 thùng cộng 12 lon, giá hai mươi lăm nghìn đồng, phí 250 USD", normalization.Options{Now: now})
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 2 {
			t.Fatalf("kỳ vọng 2 quantity spans (3 thùng, 12 lon), nhận: %+v", qtys)
		}
		c1, err := eng.Convert(qtys[0].Value, "can")
		if err != nil || c1.Number != "72" {
			t.Fatalf("3 thùng → can = %+v, err=%v", c1, err)
		}
		totalCans, err := decimal.Add(c1.Number, qtys[1].Value.Number)
		if err != nil || totalCans != "84" {
			t.Fatalf("72 + 12 = %q, err=%v; muốn 84", totalCans, err)
		}
		moneys := in.SpansOf(contracts.ValueMoney)
		if len(moneys) != 2 || moneys[0].Value.Number != "25000" || moneys[0].Value.Unit != "VND" || moneys[1].Value.Number != "250" || moneys[1].Value.Unit != "USD" {
			t.Fatalf("money spans sai: %+v", moneys)
		}
		// Tách biệt chiều tiền tệ: không cho đổi USD sang VND khi không có tỷ giá
		if _, err := eng.Convert(moneys[1].Value, "VND"); err == nil {
			t.Fatal("kỳ vọng Convert(USD → VND) báo lỗi khác dimension")
		}
		t.Logf("[F&B OK] TotalCans=%s | NumWords=%s %s | FX=%s %s | Canonical=%q",
			totalCans, moneys[0].Value.Number, moneys[0].Value.Unit, moneys[1].Value.Number, moneys[1].Value.Unit, in.Canonical)
	})

	t.Run("Case3_Construction_RealPack_DirtyUnicodeNFDAndZWSP", func(t *testing.T) {
		rawYAML, err := os.ReadFile(filepath.Join("..", "..", "tenants", "construction", "pack", "lexicon.yaml"))
		if err != nil {
			t.Fatalf("đọc lexicon.yaml thật: %v", err)
		}
		var lex normalization.Lexicon
		if err := yaml.Unmarshal(rawYAML, &lex); err != nil {
			t.Fatalf("unmarshal lexicon.yaml: %v", err)
		}
		eng, err := normalization.Compile(lex)
		if err != nil {
			t.Fatalf("Compile construction lexicon: %v", err)
		}

		// Chuỗi bẩn cực đoan: NFD macOS + ZWSP chen giữa chữ số (3\u200b850) + full-width (４ khối) + chữ đ/Đ + kiểu bỏ dấu cũ/mới
		dirty := norm.NFD.String("Hôm qua máy EX03 cấp 3\u200b850 ℓ và ４ khối dầu, phiếu PX912")
		in := eng.Normalize(dirty, normalization.Options{Now: now})
		for _, sp := range in.Spans {
			if err := sp.Validate(); err != nil {
				t.Fatalf("Span không hợp lệ %+v: %v", sp, err)
			}
		}
		if normalization.ToneKey("hoá") != normalization.ToneKey("hóa") {
			t.Fatal("ToneKey('hoá') phải bằng ToneKey('hóa')")
		}
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 2 || qtys[0].Value.Number != "3850" || qtys[0].Value.Unit != "L" {
			t.Fatalf("kỳ vọng bóc đúng 3850 L từ '3\\u200b850 ℓ', nhận: %+v", qtys)
		}
		volL, err := eng.Convert(qtys[1].Value, "L")
		if err != nil || volL.Number != "4000" {
			t.Fatalf("4 khối → L = %+v, err=%v", volL, err)
		}
		sumL, err := decimal.Add(qtys[0].Value.Number, volL.Number)
		if err != nil || sumL != "7850" {
			t.Fatalf("3850 + 4000 = %q; muốn 7850", sumL)
		}
		t.Logf("[Construction Real Pack OK] Folded=%q | SumL=%s L | Canonical=%q", in.Folded, sumL, in.Canonical)
	})
}
