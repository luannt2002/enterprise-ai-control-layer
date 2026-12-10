package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestLabelReferences(t *testing.T) {
	a, _ := soTayAsk(t)
	ev := []contracts.Evidence{doanBang("VN-A", "Đồ án khác", "x"), doanBang("KO-A", "Đồ án gốc", "y")}
	if got := a.labelReferences(ev); got[0].Source.Name != "Đồ án khác" {
		t.Errorf("pack không khai tiền tố: không được gắn nhãn, được %q", got[0].Source.Name)
	}
	a.RT.Meta.ReferencePrefixes = []string{"VN-"}
	got := a.labelReferences(ev)
	if got[0].Source.Name != ReferenceLabel+"Đồ án khác" || got[1].Source.Name != "Đồ án gốc" {
		t.Errorf("muốn chỉ VN-A mang nhãn, được %q / %q", got[0].Source.Name, got[1].Source.Name)
	}
	if ev[0].Source.Name != "Đồ án khác" {
		t.Errorf("không được sửa slice của chỉ mục")
	}
	if again := a.labelReferences(got); again[0].Source.Name != got[0].Source.Name {
		t.Errorf("gắn hai lần: %q", again[0].Source.Name)
	}
}

func TestEvidenceReturnTraceAndLabel(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.Meta.ReferencePrefixes = []string{"QT-NGHI"}
	pr := soTayNguoi(a, "nhan-vien")
	ev, rep, err := a.Evidence(context.Background(), pr, a.RT.KnowledgeFallback, "nghỉ phép năm phải gửi đơn trước bao lâu", 3)
	if err != nil || len(ev) == 0 {
		t.Fatalf("muốn đoạn, được %v / %v", ev, err)
	}
	if rep.Path == "" {
		t.Errorf("Evidence phải trả vết truy xuất (đường), được %+v", rep)
	}
	if !strings.HasPrefix(ev[0].Source.Name, ReferenceLabel) {
		t.Errorf("đoạn của tiền tố tham khảo phải mang nhãn: %q", ev[0].Source.Name)
	}

	if _, rep, _ = a.Evidence(context.Background(), pr, a.RT.KnowledgeFallback, "nghỉ phép năm theo Đ 5 gửi đơn trước bao lâu", 3); !strings.Contains(rep.Query, "Điều 5") {
		t.Errorf("rep.Query phải là câu sau mở viết tắt, được %q", rep.Query)
	}
}
