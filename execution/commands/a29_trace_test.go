package commands

import (
	"reflect"
	"strings"
	"testing"
)

func TestA29CTracePermissionDeniedNoSplitNoBalanceLoadAndOutOfScope(t *testing.T) {
	w := newWorld(t)
	pm := user("p-3", "project_manager", "PRJ-A")
	notFound := w.run(pm, req(1, "EX-99", day1))
	outOfScope := w.run(pm, req(2, "EX-09", day1))
	wantFail(t, notFound, StatusFailed, ReasonPermissionDenied)
	wantFail(t, outOfScope, StatusFailed, ReasonPermissionDenied)

	a, b := notFound.Result, outOfScope.Result
	a.TraceID, b.TraceID = "", ""
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("kết quả hai lượt phải y hệt (trừ trace_id): %+v với %+v", a, b)
	}
	if notFound.Entity != "" || outOfScope.Entity != "" {
		t.Fatalf("vết không được nêu khoá máy nào là tồn tại: %q, %q", notFound.Entity, outOfScope.Entity)
	}
	if len(notFound.Steps) != len(outOfScope.Steps) {
		t.Fatalf("số bước khác nhau: %d và %d", len(notFound.Steps), len(outOfScope.Steps))
	}
	for i := range notFound.Steps {
		x, y := notFound.Steps[i], outOfScope.Steps[i]
		x.Input, y.Input = nil, nil
		if !reflect.DeepEqual(x, y) {
			t.Errorf("bước %s khác nhau ngoài đầu vào: %+v với %+v", x.Code, x, y)
		}
		for _, s := range append(append([]string{x.Decision, x.Reason, x.Error}, x.Output...), y.Reason) {
			for _, real := range []string{"ngoài phạm vi", "không có trong danh mục", "không tồn tại"} {
				if strings.Contains(strings.ToLower(s), real) {
					t.Errorf("bước %s lộ lý do thật %q trong %q (chỉ audit được giữ lý do thật)", x.Code, real, s)
				}
			}
		}
	}
}
