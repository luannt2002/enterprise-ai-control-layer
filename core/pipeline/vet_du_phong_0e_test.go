package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

// imCoLyDo là retriever trả 0 đoạn nhưng GHI lý do "im" vào Report của lượt (như semantic.go / rag.go làm):
// dùng để canh dự phòng S4 có truyền Report và nhặt lại lý do đó không.
type imCoLyDo struct{ ly string }

func (r imCoLyDo) Retrieve(ctx context.Context, _ contracts.Principal, _ string, _ int) ([]contracts.Evidence, error) {
	if kq, ok := contracts.KnowledgeQueryFrom(ctx); ok && kq.Report != nil {
		kq.Report.Silence = r.ly
	}
	return []contracts.Evidence{}, nil
}

// 0e: mọi nhánh im / chặn của dự phòng S4 phải ghi một lý do khác rỗng vào vết (cls.Why.Reasons), không im lặng.
func TestDuPhongS4GhiLyDoMoiNhanh(t *testing.T) {
	a, _ := soTayAsk(t)
	now := a.Deps.Now()
	norm := func(s string) contracts.NormalizedInput {
		return a.RT.Normalizer.Normalize(s, normalization.Options{Now: now})
	}
	probe := func(k KnowledgeRetriever) IntentFallback {
		return KnowledgeProbe{Knowledge: k, Name: a.RT.KnowledgeFallback}
	}
	for _, c := range []struct {
		ten  string
		vai  string
		cau  string
		k    KnowledgeRetriever
		chua string
		pre  func()
	}{
		{ten: "thiếu capability", vai: "khach", cau: "Nghỉ ốm đột xuất thì báo cho ai?", k: a.Deps.Knowledge, chua: "capability"},
		{ten: "câu hỏi lượng", vai: "nhan-vien", cau: "Quy trình này tốn bao nhiêu", k: a.Deps.Knowledge, chua: "hỏi lượng",
			pre: func() { a.RT.QuantityMarkers = []string{"bao nhiêu"} }},
		{ten: "dò ra 0 đoạn", vai: "nhan-vien", cau: "Nghỉ ốm đột xuất thì báo cho ai?", k: imCoLyDo{"chủ đề ngoài kho: 3 / 3 từ"}, chua: "chủ đề ngoài kho"},
		{ten: "dò ra 0 đoạn, chỉ mục không ghi lý do", vai: "nhan-vien", cau: "Nghỉ ốm đột xuất thì báo cho ai?", k: truyTheoCau{}, chua: "chỉ mục không trả đoạn"},
	} {
		t.Run(c.ten, func(t *testing.T) {
			if c.pre != nil {
				c.pre()
			}
			in := norm(c.cau)
			got, err := a.fallbackIntent(context.Background(), now, soTayNguoi(a, c.vai), in, intent.Result{}, probe(c.k))
			if err != nil {
				t.Fatalf("lỗi: %v", err)
			}
			if got.Intent.Name != "" {
				t.Fatalf("nhánh im không được đổi route, được ý định %q", got.Intent.Name)
			}
			if len(got.Why.Reasons) == 0 {
				t.Fatalf("nhánh im không ghi lý do nào")
			}
			last := got.Why.Reasons[len(got.Why.Reasons)-1]
			if last == "" || !strings.Contains(last, c.chua) {
				t.Errorf("lý do cuối %q, muốn chứa %q", last, c.chua)
			}
		})
	}
}

// Chuẩn bị bước 1: độ phủ tối thiểu của dự phòng S4 là dữ liệu pack. Không khai (nil) → giữ mặc định ProbeMinCover
// (chặn đoạn phủ < 50% từ câu hỏi); khai 0 → tắt luật phủ chữ (có đoạn là đổi route).
func TestKnowledgeProbeForDoPhuTheoPack(t *testing.T) {
	r := truyDoan{"Điều 52. Tổ chức phải có kế hoạch bảo đảm hoạt động liên tục hệ thống thông tin trong 12 tháng."}
	in := contracts.NormalizedInput{Raw: "Lãi suất tiết kiệm của ngân hàng hiện tại là bao nhiêu?"}
	if ok, _, why, _ := KnowledgeProbeFor(r, "sop_question", nil).Fallback(context.Background(), contracts.Principal{}, in, intent.Result{}); ok || !strings.Contains(why, "0 / 6") {
		t.Errorf("pack không khai: muốn chặn < 50%% (lý do 0 / 6); được %v %q", ok, why)
	}
	zero := 0.0
	if ok, _, _, _ := KnowledgeProbeFor(r, "sop_question", &zero).Fallback(context.Background(), contracts.Principal{}, in, intent.Result{}); !ok {
		t.Error("pack khai 0: muốn KHÔNG chặn (có đoạn → đổi route)")
	}
}

// Lượt luật S4 ĐÃ nhận ra ý định (hay đang hỏi lại) vẫn đi qua fallbackIntent (ask.go gọi probe với mọi kết quả của luật): giữ nguyên kết quả và
// KHÔNG ghi dòng "dự phòng S4" nào — chỉ mục chưa được dò, ghi "không đổi route" là vết sai (soát độc lập 04/11).
func TestDuPhongS4KhongGhiVetLuotDaKhop(t *testing.T) {
	a, _ := soTayAsk(t)
	now := a.Deps.Now()
	in := a.RT.Normalizer.Normalize("Quy trình nghỉ phép năm thế nào?", normalization.Options{Now: now})
	probe := KnowledgeProbe{Knowledge: imCoLyDo{"không được dùng"}, Name: a.RT.KnowledgeFallback}
	for ten, cls := range map[string]intent.Result{
		"đã khớp ý định": {Intent: contracts.Intent{Name: a.RT.KnowledgeFallback}, Why: intent.Why{Reasons: []string{"luật"}}},
		"đang hỏi lại":   {NeedMeaning: []string{"x"}, Why: intent.Why{Reasons: []string{"luật"}}},
		"hoà ý định":     {Ambiguous: []string{"x", "y"}, Why: intent.Why{Reasons: []string{"luật"}}},
	} {
		for _, vai := range []string{"nhan-vien", "khach"} { // cả người thiếu capability: nhánh "bỏ dò" cũng không được ghi lên lượt đã khớp
			got, err := a.fallbackIntent(context.Background(), now, soTayNguoi(a, vai), in, cls, probe)
			if err != nil || got.Intent.Name != cls.Intent.Name || strings.Contains(strings.Join(got.Why.Reasons, "|"), "dự phòng S4") {
				t.Errorf("%s / %s: muốn giữ nguyên, không vết dò; được %v %q %q", ten, vai, err, got.Intent.Name, got.Why.Reasons)
			}
		}
	}
}

// demDuPhong là dự phòng S4 giả đếm số lần được hỏi và không bao giờ đổi route.
type demDuPhong struct {
	ten string
	n   *int
}

func (d demDuPhong) Intent() string { return d.ten }
func (d demDuPhong) Fallback(context.Context, contracts.Principal, contracts.NormalizedInput, intent.Result) (bool, float64, string, error) {
	*d.n++
	return false, 0, "", nil
}

// Hợp đồng IntentFallback giữ như cũ: lượt luật ĐÃ khớp ý định vẫn được hỏi dự phòng (phương án đo B2–B4 ở evals/rag hỏi cả lượt đó) —
// 0e chỉ hạn chế DÒNG VẾT mới về câu ứng viên, không chặn lời gọi (soát độc lập 04/11, vòng 2).
func TestDuPhongS4VanHoiLuotDaKhop(t *testing.T) {
	a, _ := soTayAsk(t)
	now := a.Deps.Now()
	in := a.RT.Normalizer.Normalize("Quy trình nghỉ phép năm thế nào?", normalization.Options{Now: now})
	n := 0
	cls := intent.Result{Intent: contracts.Intent{Name: a.RT.KnowledgeFallback}, Why: intent.Why{Reasons: []string{"luật"}}}
	got, err := a.fallbackIntent(context.Background(), now, soTayNguoi(a, "nhan-vien"), in, cls, demDuPhong{a.RT.KnowledgeFallback, &n})
	if err != nil || n != 1 || got.Intent.Name != cls.Intent.Name || len(got.Why.Reasons) != 1 {
		t.Errorf("lượt đã khớp: dự phòng phải được hỏi đúng 1 lần, kết quả + vết giữ nguyên; được %v n=%d %q %q", err, n, got.Intent.Name, got.Why.Reasons)
	}
}

// loiTruy là retriever luôn trả lỗi err.
type loiTruy struct{ err error }

func (r loiTruy) Retrieve(context.Context, contracts.Principal, string, int) ([]contracts.Evidence, error) {
	return nil, r.err
}

// Bước 0d (04/11): chỉ lỗi TẠM của bên thứ ba được nuốt thành "giữ kết quả của luật" (có vết); lỗi kéo dài của bên thứ ba (tài khoản
// bị từ chối 402 / 403) và lỗi hạ tầng làm hỏng lượt — nuốt chúng là bot trả "ngoài phạm vi" hàng giờ mà không ai biết nhà cung cấp chết.
func TestDuPhongS4LoiBenThuBa(t *testing.T) {
	a, _ := soTayAsk(t)
	now := a.Deps.Now()
	in := a.RT.Normalizer.Normalize("Nghỉ ốm đột xuất thì báo cho ai?", normalization.Options{Now: now})
	for ten, c := range map[string]struct {
		err  error
		nuot bool
	}{
		"hết hạn mức (tạm)":   {contracts.Errorf(contracts.ThirdParty("embeddings", contracts.KindRateLimit), "429"), true},
		"sập tạm":             {contracts.Errorf(contracts.ThirdParty("embeddings", contracts.KindUnavailable), "503"), true},
		"hết số dư 403":       {contracts.Errorf(contracts.ThirdParty("embeddings", "http_403"), "403"), false},
		"chưa thanh toán 402": {contracts.Errorf(contracts.ThirdParty("rerank", "http_402"), "402"), false},
		"hạ tầng":             {contracts.Errorf(contracts.Infra("postgres"), "pg"), false},
	} {
		got, err := a.fallbackIntent(context.Background(), now, soTayNguoi(a, "nhan-vien"), in, intent.Result{}, KnowledgeProbe{Knowledge: loiTruy{c.err}, Name: a.RT.KnowledgeFallback})
		if c.nuot && (err != nil || !strings.Contains(strings.Join(got.Why.Reasons, "|"), "giữ kết quả của luật")) {
			t.Errorf("%s: muốn giữ kết quả của luật + vết, được %v %q", ten, err, got.Why.Reasons)
		}
		if !c.nuot && err == nil {
			t.Errorf("%s: muốn làm hỏng lượt (trả lỗi), được nuốt: %q", ten, got.Why.Reasons)
		}
	}
}
