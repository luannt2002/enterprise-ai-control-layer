package traces_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func TestTraceFullS6Knowledge(t *testing.T) {
	director := person("director", "")
	trung := stepOf(t, steps(t, director, "Quy trình xử lý chênh lệch nhiên liệu là gì?"), "S6")
	wantAll(t, "S6 trúng", text(trung), "đường truy xuất: từ khoá", "bản tài liệu / ", "đoạn người hỏi thấy", "SOP-FUEL-01", "hạng 1, điểm ")
	if traces.IsNotRecorded(trung.Reason) {
		t.Errorf("S6 tri thức không được để chưa ghi: %q", trung.Reason)
	}
	im := stepOf(t, steps(t, director, "Quy trình cấp phép bay flycam trên công trường là gì?"), "S6")
	wantAll(t, "S6 im", text(im), "không trả đoạn nào", "chủ đề ngoài kho")
	if sql := stepOf(t, steps(t, director, "EX-03 hôm nay được cấp bao nhiêu lít dầu?"), "S6"); strings.Contains(text(sql), "đường truy xuất") {
		t.Errorf("S6 route số liệu không được mang vết truy xuất tri thức: %q", text(sql))
	}

	hy := stepOf(t, steps(t, director, "EX-03 hôm nay được cấp bao nhiêu dầu, và theo quy trình thì khi lệch phải làm gì?"), "S6")
	wantAll(t, "S6 HYBRID có xung đột", text(hy), "issued_fuel|EX-03", "tri thức: đường truy xuất: từ khoá")
	hy2 := stepOf(t, steps(t, director, "EX-03 tuần này tiêu thụ bao nhiêu dầu, và theo quy trình thì khi lệch phải làm gì?"), "S6")
	if !traces.IsNotRecorded(hy2.Reason) || !strings.Contains(text(hy2), "tri thức: đường truy xuất") {
		t.Errorf("S6 HYBRID không xung đột: phải giữ ô chưa ghi của số liệu và thêm vết tri thức, được %q", text(hy2))
	}
}

func TestMaskTextEachChangOfWhy(t *testing.T) {
	var w traces.Why
	v := reflect.ValueOf(&w).Elem()
	for i := range v.NumField() {
		if n, ok := v.Field(i).Addr().Interface().(*traces.Notes); ok {
			n.Reasons, n.Rejected = []string{"câu " + contracts.Quote("BI-MAT-1")}, []string{"loại " + contracts.Quote("BI-MAT-2")}
		}
	}
	got := reflect.ValueOf(w.WithholdQuoted())
	for i := range got.NumField() {
		if n, ok := got.Field(i).Interface().(traces.Notes); ok && strings.Contains(strings.Join(append(n.Reasons, n.Rejected...), " "), "BI-MAT") {
			t.Errorf("chặng %s không được che: %+v", got.Type().Field(i).Name, n)
		}
	}
}
