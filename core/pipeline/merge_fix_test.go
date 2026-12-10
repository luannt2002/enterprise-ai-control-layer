package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

func TestProbeMaDungTron(t *testing.T) {
	p := KnowledgeProbe{MinCover: ProbeMinCover}
	words := []string{"sơn", "liều", "pha", "loãng"}
	for chu, want := range map[string]bool{
		"Sơn MT-0241 màu xám.": false,
		"Sơn SMT-024 màu xám.": false,
		"Sơn MT 0245 màu xám.": false,
		"Sơn MT-024 màu xám.":  true,
		"sơn mt024 màu xám":    true,
		"Sơn MT- 024 màu xám.": true,
	} {
		_, via := p.cover([]contracts.Evidence{{ID: "D#1", Text: chu}}, words, "MT-024")
		if got := strings.Contains(via, "qua mã"); got != want {
			t.Errorf("%q: qua mã MT-024 = %v, muốn %v (vết %q)", chu, got, want, via)
		}
	}
}

func TestProbeGomSoHieuBang(t *testing.T) {
	a, _ := soTayAsk(t)
	in := a.RT.Normalizer.Normalize("bảng 3.9 khác bảng 3.8 chỗ nào", normalization.Options{Now: time.Now()})
	kho := khoDoan{doanBang("B39", "Bảng 3.9. Công thức sơn phủ mờ lần 2", "| Nhựa | 85 |")}
	ok, _, why, _ := KnowledgeProbe{Knowledge: kho, Name: "hoi_so_tay", MinCover: ProbeMinCover}.Fallback(context.Background(), contracts.Principal{}, in, intent.Result{})
	if !ok || !strings.Contains(why, "qua mã / số hiệu "+contracts.Quote("bang 3.9")) {
		t.Errorf("đoạn mang số hiệu bảng 3.9 của câu: phải qua, vết nêu số hiệu; được %v %q", ok, why)
	}
}

func TestLenientOnlyWhenWithAndChildBlocks(t *testing.T) {
	const hoi = "Theo quy trình, pha 500 g mẫu thì cân bao nhiêu g chất A?"
	const vetLenient = "S9 số: không đòi đoạn chứa"
	for _, c := range []struct {
		ten         string
		numberKinds bool
		nhap, doan  string
		want        contracts.Outcome
	}{
		{"tắt number_kinds", false, "Với 500 g mẫu: cân 435 g chất A.", "| Chất A (%) | 87 |\n| Số mẻ thử | 2 |", contracts.OutcomeSystemFailure},
		{"TypedFidelity đã nhận", true, "Cân 500 g × 87 % = 435 g chất A.", "| Thành phần | % |\n|---|---|\n| Chất A | 87 |", contracts.OutcomeResolved},
	} {
		out := hoiSoTay(t, loaiSoAsk(t, c.numberKinds, false, c.nhap, c.doan), "nhan-vien", "c1", hoi)
		if r := out.Response; r.Outcome != c.want {
			t.Errorf("%s: muốn %s, được %s %+v", c.ten, c.want, r.Outcome, r.Verdict.Violations)
		}
		if v := strings.Join(out.Decision.Why.Validate.Reasons, "\n"); strings.Contains(v, vetLenient) {
			t.Errorf("%s: lenient không được chạy / ghi vết:\n%s", c.ten, v)
		}
	}
}

type truyTheoCauDoan map[string][]contracts.Evidence

func (r truyTheoCauDoan) Retrieve(_ context.Context, _ contracts.Principal, q string, _ int) ([]contracts.Evidence, error) {
	return r[q], nil
}

func TestCoverageQueryRewriteExcludesSourceName(t *testing.T) {
	a, _ := soTayAsk(t)
	const goc = "Lãi suất tiết kiệm kỳ hạn dài hiện nay thế nào?"
	const q = "Quy định về lãi suất tiết kiệm kỳ hạn dài là gì?"
	r := truyTheoCauDoan{q: {doanBang("LS", "Lãi suất tiết kiệm kỳ hạn dài", "Quy định chung: hồ sơ lưu tại phòng hành chính.")}}
	v := &vietLaiGia{bang: map[string]RewriteResult{goc: viet(q)}}
	a.Deps.Knowledge, a.Deps.Rewriter = r, v
	a.Deps.IntentFallback = KnowledgeProbe{Knowledge: r, Name: "hoi_so_tay", MinCover: ProbeMinCover}
	s4Co(t, hoiSoTay(t, a, "nhan-vien", "c", goc), "→ bỏ "+contracts.Quote(q))

	in := contracts.NormalizedInput{Raw: "công thức sơn phủ bóng điều chỉnh thế nào"}
	kho := khoDoan{doanBang("B34", "Bảng 3.4. Công thức sơn phủ bóng điều chỉnh lần 3", "| Nhựa | 85 |")}
	if ok, _, why, _ := (KnowledgeProbe{Knowledge: kho, Name: "hoi_so_tay", MinCover: ProbeMinCover}).Fallback(context.Background(), contracts.Principal{}, in, intent.Result{}); !ok {
		t.Errorf("bước dò S4 tính tên nguồn: phải qua, được %q", why)
	}
}
