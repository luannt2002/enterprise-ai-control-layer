package validation

import (
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

// passage dựng bằng chứng đoạn tài liệu như luồng hỏi (core/pipeline/ask.go valuesOf): Values là span số mà S2 đọc được từ chính đoạn đó.
func passage(e *normalization.Engine, text string) contracts.ContextPackage {
	var vals []contracts.Value
	for _, sp := range e.Normalize(text, normalization.Options{Now: now}).Spans {
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
			vals = append(vals, sp.Value)
		}
	}
	return contracts.ContextPackage{Evidence: []contracts.Evidence{{ID: "doc:1", Kind: contracts.EvidencePassage, Text: text, Values: vals}}}
}

// Ca âm của bước 2 (S2 đọc số theo ngữ pháp cụm số) — đổi bộ đọc không được nới S9:
//   - hàng ghép là MỘT số: "100 nghìn tỷ" khi bằng chứng chỉ có "100 nghìn" vẫn vi phạm (soát K vòng 1: bỏ "tỷ" đứng riêng mà không ghép thì lọt);
//   - "tỷ" của "tỷ lệ" trong bằng chứng không nuôi số bịa "1 Tỷ" (trước bước 2 nó là 1e9).
func TestFidelityCumSoKhongNoiS9(t *testing.T) {
	e := testEngine(t)
	for _, c := range []struct{ evidence, answer string }{
		{"Doanh thu quý 3 đạt 100 nghìn đồng; chi phí 1,2 nghìn đồng; lãi 50 ngàn đồng.", "Doanh thu quý 3 đạt 100 nghìn tỷ đồng."},
		{"Doanh thu quý 3 đạt 100 nghìn đồng; chi phí 1,2 nghìn đồng; lãi 50 ngàn đồng.", "Chi phí 1,2 nghìn tỷ."},
		{"Doanh thu quý 3 đạt 100 nghìn đồng; chi phí 1,2 nghìn đồng; lãi 50 ngàn đồng.", "Lãi 50 ngàn tỷ đồng."},
		{"Tỷ lệ 15%.", "Vốn 1 Tỷ."},
		{"Giữ tỷ lệ 15 % theo khối lượng.", "Doanh thu 1tỷ."},
		{"Giữ tỷ lệ 15 % theo khối lượng.", "Doanh thu một tỷ."},
	} {
		if v := Fidelity(e, contracts.Draft{Text: c.answer}, passage(e, c.evidence), nil, now); len(v) != 1 || v[0].Code != "number_without_evidence" {
			t.Errorf("bằng chứng %q, câu %q: số bịa phải bị bắt đúng một lần, được %+v", c.evidence, c.answer, v)
		}
	}
	// hàng đứng một mình trước đơn vị tiền là số (nói tắt): độ lớn bịa vẫn bị kiểm khi lexicon khai đơn vị tiền
	money := moneyEngine(t)
	for _, answer := range []string{"Vốn tỷ đồng.", "Chi khoảng trăm triệu đồng.", "Doanh thu nghìn tỷ đồng."} {
		if v := Fidelity(money, contracts.Draft{Text: answer}, passage(money, "Vốn 500 triệu đồng; doanh thu 2 tỷ đồng."), nil, now); len(v) != 1 || v[0].Code != "number_without_evidence" {
			t.Errorf("câu %q: độ lớn không có bằng chứng phải bị bắt đúng một lần, được %+v", answer, v)
		}
	}
	if v := Fidelity(money, contracts.Draft{Text: "Vốn tỷ đồng."}, passage(money, "Vốn 1 tỷ đồng."), nil, now); len(v) != 0 {
		t.Errorf("\"tỷ đồng\" = 1 tỷ có bằng chứng bị chặn oan: %+v", v)
	}
	// chiều xuôi: số có thật trong bằng chứng vẫn qua, kể cả cạnh "tỷ lệ"
	for _, c := range []struct{ evidence, answer string }{
		{"Tỷ lệ 15%.", "Tỷ lệ là 15%."},
		{"Doanh thu đạt 100 nghìn tỷ đồng.", "Doanh thu 100 nghìn tỷ đồng."},
		{"Doanh thu đạt 100 nghìn tỷ đồng.", "Doanh thu một trăm nghìn tỷ đồng."},
	} {
		if v := Fidelity(e, contracts.Draft{Text: c.answer}, passage(e, c.evidence), nil, now); len(v) != 0 {
			t.Errorf("bằng chứng %q, câu %q: số có bằng chứng bị chặn oan: %+v", c.evidence, c.answer, v)
		}
	}
}

// moneyEngine: lexicon mẫu của testEngine thêm đơn vị tiền — DỮ LIỆU test.
func moneyEngine(t *testing.T) *normalization.Engine {
	t.Helper()
	e, err := normalization.Compile(normalization.Lexicon{
		Units: []normalization.UnitDef{
			{Unit: "L", Kind: "quantity", Dimension: "volume", ToBase: "1", Aliases: []string{"L", "lít"}},
			{Unit: "VND", Kind: "money", Dimension: "currency", Aliases: []string{"đồng"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return e
}
