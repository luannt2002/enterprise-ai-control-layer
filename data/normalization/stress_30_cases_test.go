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

func loadConstructionEngine(t *testing.T) *normalization.Engine {
	t.Helper()
	rawYAML, err := os.ReadFile(filepath.Join("..", "..", "tenants", "construction", "pack", "lexicon.yaml"))
	if err != nil {
		t.Fatalf("đọc lexicon.yaml: %v", err)
	}
	var lex normalization.Lexicon
	if err := yaml.Unmarshal(rawYAML, &lex); err != nil {
		t.Fatalf("unmarshal lexicon.yaml: %v", err)
	}
	eng, err := normalization.Compile(lex)
	if err != nil {
		t.Fatalf("Compile lexicon: %v", err)
	}
	return eng
}

func TestNormalization30RealWorldCases(t *testing.T) {
	eng := loadConstructionEngine(t)
	now := time.Date(2026, 10, 20, 9, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	opt := normalization.Options{Now: now}

	// Nhóm 1: Tiếng Việt bẩn, không dấu, NFD macOS, dấu cũ/mới, full-width, ZWSP
	t.Run("01_NoAccentVietnamese", func(t *testing.T) {
		in := eng.Normalize("hom qua cap 4k dau cho ex03", opt)
		if len(in.SpansOf(contracts.ValueDate)) != 1 || len(in.SpansOf(contracts.ValueCode)) != 1 {
			t.Fatalf("thiếu date/code: %+v", in.Spans)
		}
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || qtys[0].Value.Number != "4000" || qtys[0].Value.Unit != "L" {
			t.Fatalf("qtys = %+v; muốn 4000 L", qtys)
		}
	})

	t.Run("02_MacOS_NFD_WithDStroke", func(t *testing.T) {
		in := eng.Normalize(norm.NFD.String("Đường ống dài 2,5 mét"), opt)
		if in.Folded != "duong ong dai 2,5 met" {
			t.Fatalf("Folded = %q", in.Folded)
		}
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || qtys[0].Value.Number != "2.5" || qtys[0].Value.Unit != "m" {
			t.Fatalf("qtys = %+v; muốn 2.5 m", qtys)
		}
	})

	t.Run("03_OldVsNewTonePlacement", func(t *testing.T) {
		if normalization.ToneKey("hoá") != normalization.ToneKey("hóa") {
			t.Fatal("ToneKey('hoá') != ToneKey('hóa')")
		}
		if normalization.ToneKey("thuỷ") != normalization.ToneKey("thủy") {
			t.Fatal("ToneKey('thuỷ') != ToneKey('thủy')")
		}
		if normalization.ToneKey("bí") == normalization.ToneKey("bị") {
			t.Fatal("ToneKey('bí') không được bằng ToneKey('bị')")
		}
	})

	t.Run("04_FullWidthAndNBSP", func(t *testing.T) {
		in := eng.Normalize("４．０００\u00a0Ｌ\tcho\tEX-03", opt)
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || qtys[0].Value.Number != "4000" || qtys[0].Value.Unit != "L" {
			t.Fatalf("qtys = %+v; muốn 4000 L", qtys)
		}
	})

	t.Run("05_InvisibleZWSPInsideNumbers", func(t *testing.T) {
		in := eng.Normalize("cấp 3\u200b850 L giá 1\u200b602\u200b000 đồng", opt)
		qtys := in.SpansOf(contracts.ValueQuantity)
		moneys := in.SpansOf(contracts.ValueMoney)
		if len(qtys) != 1 || qtys[0].Value.Number != "3850" {
			t.Fatalf("qtys = %+v; muốn 3850", qtys)
		}
		if len(moneys) != 1 || moneys[0].Value.Number != "1602000" || moneys[0].Value.Unit != "VND" {
			t.Fatalf("moneys = %+v; muốn 1602000 VND", moneys)
		}
	})

	// Nhóm 2: Định dạng số liệu, hệ số nhân khẩu ngữ & số viết bằng chữ
	t.Run("06_VietnameseThousandsDot", func(t *testing.T) {
		in := eng.Normalize("thanh toán 1.602.000 đồng", opt)
		moneys := in.SpansOf(contracts.ValueMoney)
		if len(moneys) != 1 || moneys[0].Value.Number != "1602000" {
			t.Fatalf("moneys = %+v", moneys)
		}
	})

	t.Run("07_VietnameseDecimalCommaAndConvert", func(t *testing.T) {
		in := eng.Normalize("nhập 2,5 tấn thép", opt)
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || qtys[0].Value.Unit != "t" {
			t.Fatalf("qtys = %+v", qtys)
		}
		kg, err := eng.Convert(qtys[0].Value, "kg")
		if err != nil || kg.Number != "2500" || kg.Unit != "kg" {
			t.Fatalf("Convert(2.5 t → kg) = %+v, err=%v", kg, err)
		}
	})

	t.Run("08_ColloquialMultipliers_k_tr_cu", func(t *testing.T) {
		in := eng.Normalize("giá 15tr, cọc 2 củ, cấp 4k dầu", opt)
		moneys := in.SpansOf(contracts.ValueMoney)
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(moneys) < 1 || moneys[0].Value.Number != "15000000" {
			t.Fatalf("moneys = %+v", moneys)
		}
		if len(qtys) != 1 || qtys[0].Value.Number != "4000" || qtys[0].Value.Unit != "L" {
			t.Fatalf("qtys = %+v", qtys)
		}
	})

	t.Run("09_VietnameseNumberWords", func(t *testing.T) {
		in := eng.Normalize("cấp bốn nghìn năm trăm lít và trả hai mươi lăm nghìn đồng", opt)
		qtys := in.SpansOf(contracts.ValueQuantity)
		moneys := in.SpansOf(contracts.ValueMoney)
		if len(qtys) != 1 || qtys[0].Value.Number != "4500" || qtys[0].Value.Unit != "L" {
			t.Fatalf("qtys = %+v; muốn 4500 L", qtys)
		}
		if len(moneys) != 1 || moneys[0].Value.Number != "25000" || moneys[0].Value.Unit != "VND" {
			t.Fatalf("moneys = %+v; muốn 25000 VND", moneys)
		}
	})

	t.Run("10_InferredUnitFromAdjacentTerm", func(t *testing.T) {
		in := eng.Normalize("dầu 4k", opt)
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || qtys[0].Value.Number != "4000" || qtys[0].Value.Unit != "L" || qtys[0].Confidence >= 1 {
			t.Fatalf("kỳ vọng suy luận 4000 L với Confidence < 1, nhận: %+v", qtys)
		}
	})

	// Nhóm 3: Dấu ước lượng Approx vs Số đo chính thức
	t.Run("11_ApproxWord_Khoang", func(t *testing.T) {
		in := eng.Normalize("khoảng 4k dầu", opt)
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || !qtys[0].Value.Approx {
			t.Fatalf("kỳ vọng Approx=true: %+v", qtys)
		}
	})

	t.Run("12_ApproxSymbol_Tilde", func(t *testing.T) {
		in := eng.Normalize("~ 2,6 m3", opt)
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || !qtys[0].Value.Approx || qtys[0].Value.Number != "2.6" {
			t.Fatalf("kỳ vọng Approx=true, 2.6 m3: %+v", qtys)
		}
	})

	t.Run("13_ApproxSymbol_AlmostEqual", func(t *testing.T) {
		in := eng.Normalize("≈ 3500 L", opt)
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || !qtys[0].Value.Approx {
			t.Fatalf("kỳ vọng Approx=true cho '≈ 3500 L': %+v", qtys)
		}
	})

	t.Run("14_ApproxWord_Tam", func(t *testing.T) {
		in := eng.Normalize("tầm 500 kg", opt)
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || !qtys[0].Value.Approx {
			t.Fatalf("kỳ vọng Approx=true cho 'tầm 500 kg': %+v", qtys)
		}
	})

	t.Run("15_ExactMeasuredValue_NotApprox", func(t *testing.T) {
		in := eng.Normalize("đồng hồ báo 3850 L", opt)
		qtys := in.SpansOf(contracts.ValueQuantity)
		if len(qtys) != 1 || qtys[0].Value.Approx {
			t.Fatalf("số đo chính thức phải có Approx=false: %+v", qtys)
		}
	})

	// Nhóm 4: Ngày tháng, khoảng thời gian, giờ & bắt cứng ngày phi lý
	t.Run("16_RelativeDate_Yesterday", func(t *testing.T) {
		in := eng.Normalize("hôm qua cấp bao nhiêu dầu?", opt)
		dates := in.SpansOf(contracts.ValueDate)
		if len(dates) != 1 || dates[0].Value.Text != "2026-10-19" {
			t.Fatalf("dates = %+v; muốn 2026-10-19", dates)
		}
	})

	t.Run("17_ExplicitNumericAndDayMonthDate", func(t *testing.T) {
		in := eng.Normalize("từ 15/10/2026 đến ngày 19 tháng 10", opt)
		dates := in.SpansOf(contracts.ValueDate)
		if len(dates) != 2 || dates[0].Value.Text != "2026-10-15" || dates[1].Value.Text != "2026-10-19" {
			t.Fatalf("dates = %+v", dates)
		}
	})

	t.Run("18_RelativePeriod_ThisMonth", func(t *testing.T) {
		in := eng.Normalize("tổng dầu tháng này", opt)
		periods := in.SpansOf(contracts.ValuePeriod)
		if len(periods) != 1 {
			t.Fatalf("periods = %+v", periods)
		}
		if err := periods[0].Validate(); err != nil {
			t.Fatalf("period không hợp lệ: %v", err)
		}
	})

	t.Run("19_ClockTime", func(t *testing.T) {
		in := eng.Normalize("giao lúc 08:30 sáng", opt)
		times := in.SpansOf(contracts.ValueTime)
		if len(times) != 1 || times[0].Value.Text != "08:30" {
			t.Fatalf("times = %+v; muốn 08:30", times)
		}
	})

	t.Run("20_InvalidCalendarDatesBlocked", func(t *testing.T) {
		for _, q := range []string{"ngày 31/02", "ngày 32/10/2026", "ngày 31/09/2026"} {
			in := eng.Normalize(q, opt)
			if !in.HasBlockingIssues() || len(in.InvalidDates) == 0 {
				t.Errorf("%q phải bị ghi vào InvalidDates", q)
			}
		}
	})

	// Nhóm 5: Viết tắt đa nghĩa, Mã định danh & Chống nhận nhầm
	t.Run("21_AbbrDisambiguatedByNextDimension", func(t *testing.T) {
		in := eng.Normalize("DA 4.000L", opt)
		terms := in.SpansOf(contracts.ValueTerm)
		if len(terms) != 1 || terms[0].Value.Text != "diesel_fuel" {
			t.Fatalf("kỳ vọng DA + 4.000L → diesel_fuel, nhận: %+v", terms)
		}
	})

	t.Run("22_AbbrDefaultWhenNotBeforeBareNumber", func(t *testing.T) {
		in := eng.Normalize("DA cầu A", opt)
		terms := in.SpansOf(contracts.ValueTerm)
		if len(terms) != 1 || terms[0].Value.Text != "project" {
			t.Fatalf("kỳ vọng DA cầu A → project, nhận: %+v", terms)
		}
	})

	t.Run("23_AbbrAmbiguousBeforeBareNumber", func(t *testing.T) {
		in := eng.Normalize("DA: 4.000", opt)
		if !in.HasBlockingIssues() || len(in.Ambiguities) != 1 {
			t.Fatalf("kỳ vọng Ambiguity cho 'DA: 4.000', nhận: %+v", in.Ambiguities)
		}
	})

	t.Run("24_CodeNormalizationFormat", func(t *testing.T) {
		in := eng.Normalize("máy ex03 phiếu px0912", opt)
		codes := in.SpansOf(contracts.ValueCode)
		if len(codes) != 2 || codes[0].Value.Text != "ex-03" || codes[1].Value.Text != "PX-0912" {
			t.Fatalf("codes = %+v; muốn ex-03 (Upper=false) và PX-0912 (Upper=true)", codes)
		}
	})

	t.Run("25_LongestMatchPreventsMisclassification", func(t *testing.T) {
		in := eng.Normalize("thay dầu nhớt 20 L", opt)
		terms := in.SpansOf(contracts.ValueTerm)
		if len(terms) != 1 || terms[0].Value.Text != "other_oil" {
			t.Fatalf("kỳ vọng 'dầu nhớt' khớp other_oil (không phải diesel_fuel), nhận: %+v", terms)
		}
	})

	// Nhóm 6: Đa ngành Zero-Hardcode & Toán học biên core/decimal
	t.Run("26_SpaDomainUnitConversion", func(t *testing.T) {
		spaEng, err := normalization.Compile(normalization.Lexicon{
			Units: []normalization.UnitDef{
				{Unit: "session", Kind: "quantity", Dimension: "treatment", ToBase: "1", Aliases: []string{"buổi"}},
				{Unit: "course", Kind: "quantity", Dimension: "treatment", ToBase: "10", Aliases: []string{"liệu trình"}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		in := spaEng.Normalize("mua 3 liệu trình", opt)
		res, err := spaEng.Convert(in.SpansOf(contracts.ValueQuantity)[0].Value, "session")
		if err != nil || res.Number != "30" {
			t.Fatalf("3 liệu trình → session = %+v, err=%v", res, err)
		}
	})

	t.Run("27_FnBDomainUnitConversion", func(t *testing.T) {
		fnbEng, err := normalization.Compile(normalization.Lexicon{
			Units: []normalization.UnitDef{
				{Unit: "can", Kind: "quantity", Dimension: "pack", ToBase: "1", Aliases: []string{"lon"}},
				{Unit: "case", Kind: "quantity", Dimension: "pack", ToBase: "24", Aliases: []string{"thùng"}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		in := fnbEng.Normalize("xuất 5 thùng", opt)
		res, err := fnbEng.Convert(in.SpansOf(contracts.ValueQuantity)[0].Value, "can")
		if err != nil || res.Number != "120" {
			t.Fatalf("5 thùng → can = %+v, err=%v", res, err)
		}
	})

	t.Run("28_CrossCurrencyConversionRejected", func(t *testing.T) {
		in := eng.Normalize("phí 250 USD", opt)
		moneys := in.SpansOf(contracts.ValueMoney)
		if len(moneys) != 1 || moneys[0].Value.Unit != "USD" {
			t.Fatalf("moneys = %+v", moneys)
		}
		if _, err := eng.Convert(moneys[0].Value, "VND"); err == nil {
			t.Fatal("không được phép tự đổi USD sang VND khi không có tỷ giá")
		}
	})

	t.Run("29_DecimalExactMathAndDivByZero", func(t *testing.T) {
		sum, err := decimal.Add("0.1", "0.2")
		if err != nil || sum != "0.3" {
			t.Fatalf("0.1 + 0.2 = %q, err=%v; muốn 0.3", sum, err)
		}
		if _, err := decimal.Quo("10", "0"); err == nil {
			t.Fatal("chia cho 0 phải báo lỗi")
		}
		if decimal.Format(nil) != "" {
			t.Fatal("Format(nil) phải trả rỗng không panic")
		}
	})

	t.Run("30_DecimalWithinExactNoIntermediateRounding", func(t *testing.T) {
		ok, err := decimal.Within("1.0000001", "1.0000002", "0.0000001")
		if err != nil || !ok {
			t.Fatalf("Within(1.0000001, 1.0000002, 1e-7) = %v, %v; muốn true", ok, err)
		}
		ok, err = decimal.Within("1.0000001", "1.0000002", "0.00000005")
		if err != nil || ok {
			t.Fatalf("Within(1.0000001, 1.0000002, 5e-8) = %v, %v; muốn false", ok, err)
		}
		if _, err := decimal.Within("1", "1", "-0.1"); err == nil {
			t.Fatal("Within với tol âm phải báo lỗi")
		}
	})

	// Nhóm 7: Biến tướng đa ngành mở rộng (Y tế, Logistics, E-commerce, Fail-Fast Compile)
	t.Run("31_Healthcare_CaseInsensitiveCodeAndUnits", func(t *testing.T) {
		medEng, err := normalization.Compile(normalization.Lexicon{
			Units: []normalization.UnitDef{
				{Unit: "pill", Kind: "quantity", Dimension: "dosage", ToBase: "1", Aliases: []string{"viên", "vien"}},
				{Unit: "blister", Kind: "quantity", Dimension: "dosage", ToBase: "10", Aliases: []string{"vỉ", "vi"}},
				{Unit: "box", Kind: "quantity", Dimension: "dosage", ToBase: "100", Aliases: []string{"hộp", "hop"}},
			},
			Codes: []normalization.CodeDef{
				{Type: "patient", Pattern: `BN-?(?P<n>\d{5})`, Format: "BN-{n}", Upper: true},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		in := medEng.Normalize("benh nhan bn00123 mua 2 hop thuoc", opt)
		if codes := in.SpansOf(contracts.ValueCode); len(codes) != 1 || codes[0].Value.Text != "BN-00123" {
			t.Fatalf("codes = %+v; muốn BN-00123 dù pattern không ghi (?i)", codes)
		}
		pills, err := medEng.Convert(in.SpansOf(contracts.ValueQuantity)[0].Value, "pill")
		if err != nil || pills.Number != "200" {
			t.Fatalf("2 hộp → pill = %+v, err=%v", pills, err)
		}
	})

	t.Run("32_Logistics_ContainerAndWeight", func(t *testing.T) {
		logEng, err := normalization.Compile(normalization.Lexicon{
			Units: []normalization.UnitDef{
				{Unit: "kg", Kind: "quantity", Dimension: "mass", ToBase: "1", Aliases: []string{"kg"}},
				{Unit: "ton", Kind: "quantity", Dimension: "mass", ToBase: "1000", Aliases: []string{"tấn", "tan"}},
			},
			Codes: []normalization.CodeDef{
				{Type: "container", Pattern: `(?P<o>[A-Z]{4})(?P<n>\d{7})`, Format: "{o}-{n}", Upper: true},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		in := logEng.Normalize("cont mscu1234567 nang 12,5 tan", opt)
		if codes := in.SpansOf(contracts.ValueCode); len(codes) != 1 || codes[0].Value.Text != "MSCU-1234567" {
			t.Fatalf("codes = %+v", codes)
		}
		kg, err := logEng.Convert(in.SpansOf(contracts.ValueQuantity)[0].Value, "kg")
		if err != nil || kg.Number != "12500" {
			t.Fatalf("12.5 tấn → kg = %+v, err=%v", kg, err)
		}
	})

	t.Run("33_Ecommerce_CaseSensitiveCodeOptIn", func(t *testing.T) {
		ecEng, err := normalization.Compile(normalization.Lexicon{
			Codes: []normalization.CodeDef{
				{Type: "short_id", Pattern: `ID-[A-Z]{3}\d{2}`, CaseSensitive: true},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(ecEng.Normalize("id-abc01", opt).SpansOf(contracts.ValueCode)) != 0 {
			t.Fatal("CaseSensitive=true không được khớp chữ thường")
		}
		if len(ecEng.Normalize("ID-ABC01", opt).SpansOf(contracts.ValueCode)) != 1 {
			t.Fatal("CaseSensitive=true phải khớp đúng chữ hoa")
		}
	})

	t.Run("34_CompileRejectsBlankApproxMarker", func(t *testing.T) {
		if _, err := normalization.Compile(normalization.Lexicon{ApproxMarkers: []string{"  "}}); err == nil {
			t.Fatal("Compile phải từ chối approx_markers chứa chuỗi rỗng")
		}
	})

	t.Run("35_CompileRejectsDuplicateAliasConflict", func(t *testing.T) {
		_, err := normalization.Compile(normalization.Lexicon{
			Units: []normalization.UnitDef{
				{Unit: "L", Kind: "quantity", Dimension: "vol", ToBase: "1", Aliases: []string{"l"}},
				{Unit: "m", Kind: "quantity", Dimension: "len", ToBase: "1", Aliases: []string{"L"}},
			},
		})
		if err == nil {
			t.Fatal("Compile phải từ chối 2 đơn vị dùng trùng alias (không phân biệt hoa/thường)")
		}
	})
}
