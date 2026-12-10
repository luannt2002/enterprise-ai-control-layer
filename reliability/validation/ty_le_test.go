package validation

import (
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestFidelityTyLeKhongPhaiSo(t *testing.T) {
	e := testEngine(t)
	pkg := contracts.ContextPackage{Evidence: []contracts.Evidence{{ID: "doc:1", Values: []contracts.Value{{Kind: contracts.ValueNumber, Number: "2"}}}}}
	for _, text := range []string{"Tỷ lệ bột mờ trong công thức ban đầu là 2.", "Đồ án tăng tỉ lệ chất tạo đặc lên 2."} {
		if v := Fidelity(e, contracts.Draft{Text: text}, pkg, nil, now); len(v) != 0 {
			t.Errorf("%q: tỷ lệ không phải số, không được chặn: %+v", text, v)
		}
	}
	if v := Fidelity(e, contracts.Draft{Text: "Vốn dự án là 3 tỷ."}, pkg, nil, now); len(v) != 1 || v[0].Code != "number_without_evidence" {
		t.Errorf("3 tỷ không có bằng chứng phải bị chặn đúng một lần: %+v", v)
	}
}
