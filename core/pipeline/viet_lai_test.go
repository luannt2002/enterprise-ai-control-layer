package pipeline

import (
	"context"
	"errors"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// vietLaiGia là lớp viết lại GIẢ, tất định: tra câu hỏi → kết quả; ghi lại mọi yêu cầu (để đếm lần gọi và xem model thấy gì).
type vietLaiGia struct {
	bang map[string]RewriteResult
	loi  error
	reqs []RewriteRequest
}

func (v *vietLaiGia) Rewrite(_ context.Context, req RewriteRequest) (RewriteResult, error) {
	v.reqs = append(v.reqs, req)
	return v.bang[req.Question], v.loi
}

func viet(qs ...string) RewriteResult { return RewriteResult{Questions: qs} }

// S4 phải kể có / không dùng câu viết lại và vì sao.
func s4Co(t *testing.T, out Outcome, chu ...string) {
	t.Helper()
	s4 := strings.Join(out.Decision.Why.Intent.Reasons, "\n")
	for _, c := range chu {
		if !strings.Contains(s4, c) {
			t.Errorf("S4 thiếu %q:\n%s", c, s4)
		}
	}
}

// B3: câu nói tự nhiên không có từ khoá của pack — luật S4 không nhận ra; lớp viết lại đề xuất câu độc lập có từ khoá, chạy lại S2–S4 trên
// câu đó, trả lời TỪ TÀI LIỆU (S8 trích). Đúng một lần gọi; bản ghi giữ câu hỏi gốc; vết S4 kể câu gốc, câu viết lại, đã dùng.
func TestVietLaiCauKhongTuKhoa(t *testing.T) {
	a, _ := soTayAsk(t)
	v := &vietLaiGia{bang: map[string]RewriteResult{
		"Muốn nghỉ 3 ngày thì phải báo trước mấy hôm?": viet("Theo quy trình nghỉ phép, nhân viên phải gửi đơn trước mấy ngày?"),
		"Laptop hỏng thì xin mua cái mới ra sao?":      viet("Theo quy trình mua sắm thiết bị, người cần mua phải làm gì?"),
	}}
	a.Deps.Rewriter = v
	for cau, chua := range map[string]string{"Muốn nghỉ 3 ngày thì phải báo trước mấy hôm?": "5 ngày làm việc", "Laptop hỏng thì xin mua cái mới ra sao?": "phiếu đề nghị"} {
		v.reqs = nil
		out := hoiSoTay(t, a, "nhan-vien", "c1", cau)
		if out.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(out.Response.Answer, chua) || len(out.Response.Citations) == 0 {
			t.Errorf("%q: muốn RESOLVED chứa %q có trích dẫn, được %s %q", cau, chua, out.Response.Outcome, out.Response.Answer)
		}
		if len(v.reqs) != 1 || v.reqs[0].Question != cau || len(v.reqs[0].History) != 0 {
			t.Errorf("%q: muốn đúng 1 lần gọi với câu gốc, không lịch sử; được %+v", cau, v.reqs)
		}
		if out.Decision.Question != cau {
			t.Errorf("bản ghi phải giữ câu hỏi gốc, được %q", out.Decision.Question)
		}
		s4Co(t, out, "viết lại câu hỏi", contracts.Quote(cau), contracts.Quote(v.bang[cau].Questions[0]), "→ dùng:")
	}
}

// B3: câu NỐI TIẾP — lịch sử của cùng hội thoại đi vào yêu cầu viết lại; cả câu luật đã nhận ra ý định tri thức ("mật khẩu …") mà hội thoại có
// lượt trước cũng được viết lại. Lượt nào có câu trả lời cũng được ghi vào lịch sử (câu gốc, câu giao). Người khác / hội thoại khác không thấy lịch sử này.
func TestVietLaiNoiTiep(t *testing.T) {
	a, _ := soTayAsk(t)
	h := NewMemoryHistory(5)
	v := &vietLaiGia{bang: map[string]RewriteResult{
		"Còn nghỉ ốm đột xuất thì sao?":      viet("Theo quy trình nghỉ phép, nghỉ ốm đột xuất thì báo ai?"),
		"Thế còn mật khẩu quản trị thì sao?": viet("Mật khẩu tài khoản quản trị phải đổi sau bao lâu?"),
	}}
	a.Deps.Rewriter, a.Deps.History = v, h
	dau := "Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?"
	l1 := hoiSoTay(t, a, "quan-tri", "c-noi", dau)
	if len(v.reqs) != 0 {
		t.Fatalf("lượt đầu: ý định tri thức đã rõ, chưa có lượt trước — không gọi model; đã gọi %d lần", len(v.reqs))
	}
	l2 := hoiSoTay(t, a, "quan-tri", "c-noi", "Còn nghỉ ốm đột xuất thì sao?")
	if l2.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(l2.Response.Answer, "trưởng nhóm") {
		t.Errorf("câu nối tiếp: %s %q", l2.Response.Outcome, l2.Response.Answer)
	}
	want := []Turn{{Question: dau, Answer: l1.Response.Answer}}
	if len(v.reqs) != 1 || !slices.Equal(v.reqs[0].History, want) {
		t.Errorf("model phải thấy lượt trước của cùng hội thoại: %+v", v.reqs)
	}
	l3 := hoiSoTay(t, a, "quan-tri", "c-noi", "Thế còn mật khẩu quản trị thì sao?")
	if l3.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(l3.Response.Answer, "90 ngày") || len(v.reqs) != 2 || len(v.reqs[1].History) != 2 {
		t.Errorf("câu luật đã nhận ra + có lượt trước: muốn viết lại với 2 lượt trước, được %s %q, %d lần gọi", l3.Response.Outcome, l3.Response.Answer, len(v.reqs))
	}
	tn := contracts.TenantID(a.RT.Meta.Tenant)
	got, _ := h.Recent(context.Background(), tn, "u-quan-tri", "c-noi", 10)
	if len(got) != 3 || got[1] != (Turn{Question: "Còn nghỉ ốm đột xuất thì sao?", Answer: l2.Response.Answer}) {
		t.Errorf("lịch sử phải giữ câu gốc + câu giao của mọi lượt: %+v", got)
	}
	for _, k := range [][2]string{{"u-nhan-vien", "c-noi"}, {"u-quan-tri", "c-khac"}} {
		if x, _ := h.Recent(context.Background(), tn, k[0], k[1], 10); len(x) != 0 {
			t.Errorf("%v đọc được lịch sử của người / hội thoại khác: %+v", k, x)
		}
	}
	if x, _ := h.Recent(context.Background(), "tenant-khac", "u-quan-tri", "c-noi", 10); len(x) != 0 {
		t.Errorf("tenant khác đọc được lịch sử: %+v", x)
	}
}

// Rào của câu viết lại: chữ số không có trong câu gốc hay lịch sử (số là dữ kiện), quá 3 câu, câu quá 300 ký tự, câu rỗng, danh sách rỗng ⇒ KHÔNG dùng, đi tiếp như
// cũ (OUT_OF_SCOPE như khi không có lớp viết lại), vết S4 nói lý do. Câu viết lại không nhận ra ý định tri thức nào ⇒ cũng giữ câu gốc.
func TestVietLaiBiLoai(t *testing.T) {
	cau := "Còn bản trước đó thì sao?"
	goc, _ := soTayAsk(t)
	ref := hoiSoTay(t, goc, "nhan-vien", "c-x", cau).Response
	if ref.Outcome != contracts.OutcomeOutOfScope {
		t.Fatalf("tiền đề: không lớp viết lại thì %q là OUT_OF_SCOPE, được %s", cau, ref.Outcome)
	}
	dai := strings.Repeat("quy trình nghỉ phép ", 16) + "bao lâu?"
	for _, c := range []struct {
		ten string
		kq  RewriteResult
		ly  string
	}{
		{"chèn số lạ", viet("Năm 2025, quy trình nghỉ phép phải gửi đơn trước bao lâu?"), "2025"},
		{"quá 3 câu", viet("Quy trình nghỉ phép?", "Quy trình mua sắm?", "Quy định bảo mật?", "Quy trình làm thêm?"), "quá trần 3"},
		{"câu quá dài", viet(dai), "quá trần 300"},
		{"câu rỗng", viet("Quy trình nghỉ phép bao lâu?", "  "), "rỗng"},
		{"danh sách rỗng", viet(), "không đề xuất câu nào"},
		{"không nhận ra ý định", viet("Bản trước đó thì sao?"), "không nhận ra ý định tri thức nào"},
	} {
		a, _ := soTayAsk(t)
		h := NewMemoryHistory(5)
		_ = h.Append(context.Background(), contracts.TenantID(a.RT.Meta.Tenant), "u-nhan-vien", "c-x", Turn{Question: "Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?", Answer: "Theo …: 5 ngày làm việc."})
		a.Deps.Rewriter, a.Deps.History = &vietLaiGia{bang: map[string]RewriteResult{cau: c.kq}}, h
		out := hoiSoTay(t, a, "nhan-vien", "c-x", cau)
		if out.Response.Outcome != ref.Outcome || out.Response.Answer != ref.Answer {
			t.Errorf("%s: phải đi tiếp như cũ (%s %q), được %s %q", c.ten, ref.Outcome, ref.Answer, out.Response.Outcome, out.Response.Answer)
		}
		s4Co(t, out, "viết lại câu hỏi", "→ không dùng:", c.ly)
	}
}

// Lỗi BÊN THỨ BA của lớp viết lại (hết hạn mức, quá giờ, đầu ra rác) không đổi thành "không có" hay lỗi lượt: giữ đường cũ, ghi vết. Lỗi khác (mã, hạ tầng)
// làm hỏng lượt như ở dự phòng S4.
func TestVietLaiLoi(t *testing.T) {
	cau := "Muốn nghỉ 3 ngày thì phải báo trước mấy hôm?"
	a, _ := soTayAsk(t)
	a.Deps.Rewriter = &vietLaiGia{loi: contracts.Errorf(contracts.ThirdParty("kenh-thu", contracts.KindTimeout), "quá giờ")}
	out := hoiSoTay(t, a, "nhan-vien", "c1", cau)
	if out.Response.Outcome != contracts.OutcomeOutOfScope {
		t.Errorf("lỗi bên thứ ba: muốn giữ đường cũ (OUT_OF_SCOPE), được %s", out.Response.Outcome)
	}
	s4Co(t, out, "viết lại câu hỏi lỗi", contracts.ThirdParty("kenh-thu", contracts.KindTimeout))
	a.Deps.Rewriter = &vietLaiGia{loi: contracts.Label(contracts.Infra("kho"), errors.New("hỏng"))}
	if _, err := a.Handle(context.Background(), soTayNguoi(a, "nhan-vien"), contracts.AskRequest{ConversationID: "c1", MessageID: "m", Text: cau}); contracts.FaultOf(err) != contracts.Infra("kho") {
		t.Errorf("lỗi hạ tầng phải làm hỏng lượt, được %v", err)
	}
}

// Không cần thì không gọi model (route không cần model không gọi model, CLAUDE.md §11): câu tri thức luật đã nhận ra mà chưa có lượt trước; câu số liệu kể cả khi
// hội thoại có lượt trước. Lớp viết lại nil (mặc định) và lịch sử nil: hành vi y như cũ.
func TestVietLaiKhongGoiKhiKhongCan(t *testing.T) {
	a, _ := soTayAsk(t)
	v := &vietLaiGia{}
	a.Deps.Rewriter = v
	hoiSoTay(t, a, "nhan-vien", "c1", "Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?")
	hoiSoTay(t, a, "nhan-vien", "c1", "Giá vàng hôm nay bao nhiêu?") // không nhận ra ý định: được gọi
	if len(v.reqs) != 1 {
		t.Errorf("chỉ câu luật không nhận ra mới gọi viết lại khi chưa có lịch sử: %d lần", len(v.reqs))
	}

	s := vetAsk(t)
	sv := &vietLaiGia{}
	s.Deps.Rewriter, s.Deps.History = sv, NewMemoryHistory(5)
	for range 2 {
		out, err := s.Handle(context.Background(), vetDirector, contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: "RL-02 hôm nay được cấp bao nhiêu lít dầu?"})
		if err != nil || out.Plan.Route != contracts.RouteSQLQuery {
			t.Fatalf("tiền đề: câu số liệu route SQL_QUERY, được %s %v", out.Plan.Route, err)
		}
	}
	if len(sv.reqs) != 0 {
		t.Errorf("route số liệu không được gọi model viết lại, đã gọi %d lần", len(sv.reqs))
	}

	goc, _ := soTayAsk(t)
	moi, _ := soTayAsk(t)
	moi.Deps.History = NewMemoryHistory(5)
	for _, cau := range []string{"Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?", "Giá vàng hôm nay bao nhiêu?", "Theo quy định, nghỉ phép năm được bao nhiêu ngày một năm?"} {
		x, y := hoiSoTay(t, goc, "nhan-vien", "c1", cau), hoiSoTay(t, moi, "nhan-vien", "c1", cau)
		if fmt.Sprint(x.Response.Outcome, x.Response.Answer, x.Response.Citations) != fmt.Sprint(y.Response.Outcome, y.Response.Answer, y.Response.Citations) {
			t.Errorf("%q: chỉ có lịch sử (không lớp viết lại) phải như cũ: %+v ≠ %+v", cau, x.Response, y.Response)
		}
	}
}

// Câu viết lại NHIỀU câu: trả lời theo cơ chế nhiều ý (B2), vết S6 nói các ý đến từ câu viết lại.
func TestVietLaiNhieuCau(t *testing.T) {
	a, _ := soTayAsk(t)
	cau := "Xin nghỉ với đổi pass admin thì sao?" // không từ khoá nào của pack: luật không nhận ra
	a.Deps.Rewriter = &vietLaiGia{bang: map[string]RewriteResult{cau: viet("Quy trình nghỉ phép phải gửi đơn trước bao lâu?", "Mật khẩu tài khoản quản trị phải đổi sau bao nhiêu ngày?")}}
	out := hoiSoTay(t, a, "quan-tri", "c1", cau)
	if out.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(out.Response.Answer, "5 ngày làm việc") || !strings.Contains(out.Response.Answer, "90 ngày") {
		t.Errorf("hai câu viết lại: %s %q", out.Response.Outcome, out.Response.Answer)
	}
	if ex := strings.Join(out.Decision.Why.Execute.Reasons, "\n"); !strings.Contains(ex, "câu hỏi nhiều ý (câu viết lại") {
		t.Errorf("S6 phải nói các ý đến từ câu viết lại: %q", out.Decision.Why.Execute.Reasons)
	}
}

// Phát lại không ghi vào lịch sử hội thoại (không đẻ hội thoại "replay").
func TestReplayKhongGhiLichSu(t *testing.T) {
	a, _ := soTayAsk(t)
	h := NewMemoryHistory(5)
	a.Deps.History = h
	out := hoiSoTay(t, a, "nhan-vien", "c1", "Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?")
	if diff, err := a.Replay(context.Background(), out.Decision); err != nil || len(diff) != 0 {
		t.Fatalf("phát lại: %v %v", diff, err)
	}
	if x, _ := h.Recent(context.Background(), contracts.TenantID(a.RT.Meta.Tenant), "u-nhan-vien", "replay", 10); len(x) != 0 {
		t.Errorf("phát lại đã ghi lịch sử: %+v", x)
	}
}

// Lịch sử trong bộ nhớ: giữ maxTurns lượt gần nhất theo thứ tự cũ → mới; quá trần số hội thoại thì bỏ hội thoại lâu nhất không có lượt mới.
func TestMemoryHistory(t *testing.T) {
	ctx := context.Background()
	h := NewMemoryHistory(2)
	h.maxConvs = 2
	for i := range 3 {
		_ = h.Append(ctx, "t", "u", "c1", Turn{Question: fmt.Sprint("q", i)})
	}
	if got, _ := h.Recent(ctx, "t", "u", "c1", 5); !slices.Equal(got, []Turn{{Question: "q1"}, {Question: "q2"}}) {
		t.Errorf("giữ 2 lượt gần nhất: %+v", got)
	}
	if got, _ := h.Recent(ctx, "t", "u", "c1", 1); !slices.Equal(got, []Turn{{Question: "q2"}}) {
		t.Errorf("n = 1: %+v", got)
	}
	_ = h.Append(ctx, "t", "u", "c2", Turn{Question: "x"})
	_ = h.Append(ctx, "t", "u", "c1", Turn{Question: "q3"}) // c1 mới có lượt: c2 thành hội thoại lâu nhất
	_ = h.Append(ctx, "t", "u", "c3", Turn{Question: "y"})
	if got, _ := h.Recent(ctx, "t", "u", "c2", 5); len(got) != 0 {
		t.Errorf("quá trần 2 hội thoại: c2 phải bị bỏ, còn %+v", got)
	}
	if got, _ := h.Recent(ctx, "t", "u", "c1", 5); len(got) != 2 {
		t.Errorf("c1 vừa có lượt mới phải còn: %+v", got)
	}
}

// Câu viết lại mà luật nhận ra là ý định SỐ LIỆU thì không dùng (như dự phòng S4: model không đẩy câu sang route số liệu) — lượt đi như khi không có lớp viết lại.
func TestVietLaiKhongDayVaoSoLieu(t *testing.T) {
	cau := "Còn hôm nay thì sao?"
	goc := vetAsk(t)
	ref, err := goc.Handle(context.Background(), vetDirector, contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: cau})
	if err != nil {
		t.Fatal(err)
	}
	s := vetAsk(t)
	h := NewMemoryHistory(5)
	_ = h.Append(context.Background(), vetDirector.TenantID, vetDirector.ID, "c", Turn{Question: "RL-02 hôm qua được cấp bao nhiêu lít dầu?", Answer: "…"})
	v := &vietLaiGia{bang: map[string]RewriteResult{cau: viet("RL-02 hôm nay được cấp bao nhiêu lít dầu?")}}
	s.Deps.Rewriter, s.Deps.History = v, h
	out, err := s.Handle(context.Background(), vetDirector, contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: cau})
	if err != nil || len(v.reqs) != 1 {
		t.Fatalf("tiền đề: câu không nhận ra ý định phải gọi viết lại đúng 1 lần: %d lần, %v", len(v.reqs), err)
	}
	if out.Plan.Route != ref.Plan.Route || out.Response.Outcome != ref.Response.Outcome || out.Response.Answer != ref.Response.Answer {
		t.Errorf("câu viết lại thành câu số liệu không được dùng: muốn %s %s %q, được %s %s %q", ref.Plan.Route, ref.Response.Outcome, ref.Response.Answer,
			out.Plan.Route, out.Response.Outcome, out.Response.Answer)
	}
	s4Co(t, out, "→ không dùng:", "không nhận ra ý định tri thức nào")
}

// Không gọi / không dùng lớp viết lại cho câu hỏi LƯỢNG mà luật không nhận ra (tài liệu không phải nguồn của số, P4 — như dự phòng S4), và không dùng câu viết lại
// thành ý định người hỏi không có capability: câu "ngoài phạm vi" không được đổi thành câu "không có quyền" (lộ ý định, S4AS-08).
func TestVietLaiCauLuongVaQuyen(t *testing.T) {
	s := vetAsk(t)
	sv := &vietLaiGia{bang: map[string]RewriteResult{"Giá vàng hôm nay bao nhiêu?": viet("Quy trình xử lý chênh lệch nhiên liệu là gì?")}}
	s.Deps.Rewriter = sv
	if _, err := s.Handle(context.Background(), vetDirector, contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: "Giá vàng hôm nay bao nhiêu?"}); err != nil || len(sv.reqs) != 0 {
		t.Errorf("câu hỏi lượng không được gọi viết lại: %d lần, %v", len(sv.reqs), err)
	}

	cau := "Muốn nghỉ 3 ngày thì phải báo trước mấy hôm?"
	goc, _ := soTayAsk(t)
	ref := hoiSoTay(t, goc, "khach", "c1", cau).Response
	a, _ := soTayAsk(t)
	v := &vietLaiGia{bang: map[string]RewriteResult{cau: viet("Theo quy trình nghỉ phép, nhân viên phải gửi đơn trước mấy ngày?")}}
	a.Deps.Rewriter = v
	out := hoiSoTay(t, a, "khach", "c1", cau)
	if out.Response.Outcome != ref.Outcome || out.Response.Answer != ref.Answer {
		t.Errorf("người không có capability tri thức: muốn như cũ %s %q, được %s %q", ref.Outcome, ref.Answer, out.Response.Outcome, out.Response.Answer)
	}
}

// lichSuHong là lịch sử luôn lỗi hạ tầng.
type lichSuHong struct{}

func (lichSuHong) Recent(context.Context, contracts.TenantID, string, string, int) ([]Turn, error) {
	return nil, contracts.Label(contracts.Infra("lich-su"), errors.New("hỏng"))
}
func (lichSuHong) Append(context.Context, contracts.TenantID, string, string, Turn) error {
	return contracts.Label(contracts.Infra("lich-su"), errors.New("hỏng"))
}

// Lịch sử lỗi: đọc lỗi (trước khi có câu trả lời) làm hỏng lượt như lỗi hạ tầng khác; ghi lỗi (câu trả lời đã có) thì vẫn giao câu, vết S10 nói rõ.
func TestLichSuLoi(t *testing.T) {
	a, _ := soTayAsk(t)
	a.Deps.Rewriter, a.Deps.History = &vietLaiGia{}, lichSuHong{}
	if _, err := a.Handle(context.Background(), soTayNguoi(a, "nhan-vien"), contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: "Giá vàng hôm nay bao nhiêu?"}); contracts.FaultOf(err) != contracts.Infra("lich-su") {
		t.Errorf("đọc lịch sử lỗi phải làm hỏng lượt, được %v", err)
	}
	a.Deps.Rewriter = nil
	out := hoiSoTay(t, a, "nhan-vien", "c", "Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?")
	if out.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(strings.Join(out.Decision.Why.Respond.Reasons, "\n"), "không ghi được lượt vào lịch sử hội thoại (infra:lich-su)") {
		t.Errorf("ghi lịch sử lỗi: câu vẫn giao, S10 nói rõ; được %s %q", out.Response.Outcome, out.Decision.Why.Respond.Reasons)
	}
}

// Lớp viết lại nhận từ khoá các ý định tri thức người hỏi được dùng (từ vựng của pack) — đo thật 26/10: thiếu nó, model viết "xin nghỉ" / "ai ký"
// đúng nghĩa mà luật S4 không nhận ra.
func TestVietLaiNhanTuVungCuaPack(t *testing.T) {
	a, _ := soTayAsk(t)
	v := &vietLaiGia{bang: map[string]RewriteResult{}}
	a.Deps.Rewriter = v
	hoiSoTay(t, a, "nhan-vien", "c1", "Laptop hỏng thì xin mua cái mới ra sao?")
	if len(v.reqs) != 1 || !slices.Contains(v.reqs[0].Vocabulary, "nghỉ phép") || !slices.Contains(v.reqs[0].Vocabulary, "ai phê duyệt") {
		t.Fatalf("muốn từ vựng của ý định tri thức, được %+v", v.reqs)
	}
}

// Thứ tự S4 khi bật cả dự phòng S4 lẫn lớp viết lại: câu MỞ hội thoại mà luật không nhận ra thì dò chỉ mục TRƯỚC — dò bắt được thì KHÔNG gọi model
// (đo 26/10: viết lại trước dò đổi 2 câu đúng thành sai trên bộ phát triển). Câu NỐI TIẾP (có lịch sử) thì viết lại trước.
func TestVietLaiSauDuPhongKhiMoHoiThoai(t *testing.T) {
	a, _ := soTayAsk(t)
	const cau = "Nghỉ ốm đột xuất thì báo cho ai?" // không từ khoá ý định; chỉ mục có đoạn trả lời
	v := &vietLaiGia{bang: map[string]RewriteResult{cau: viet("Theo quy trình nghỉ phép, nghỉ ốm đột xuất thì báo ai?")}}
	a.Deps.Rewriter, a.Deps.History = v, NewMemoryHistory(5)
	a.Deps.IntentFallback = KnowledgeProbe{Knowledge: a.Deps.Knowledge, Name: "hoi_so_tay"}
	out := hoiSoTay(t, a, "nhan-vien", "mo", cau)
	if out.Response.Outcome != contracts.OutcomeResolved || len(v.reqs) != 0 {
		t.Fatalf("câu mở hội thoại dò bắt được: muốn RESOLVED, 0 lần gọi model; được %s, %d lần", out.Response.Outcome, len(v.reqs))
	}
	hoiSoTay(t, a, "nhan-vien", "noi", "Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?")
	v.reqs = nil
	hoiSoTay(t, a, "nhan-vien", "noi", cau)
	if len(v.reqs) != 1 || len(v.reqs[0].History) != 1 {
		t.Fatalf("câu nối tiếp: muốn viết lại trước (1 lần, kèm 1 lượt trước), được %+v", v.reqs)
	}
}

// Soát độc lập 26/10 — rào của lớp viết lại và lịch sử:
// - chữ số ngoài 0–9 (toàn chiều rộng) trong câu viết lại bị loại;
// - câu viết lại tự thêm mốc thời gian không làm đổi ngày hỏi tài liệu (mốc chỉ lấy từ câu người hỏi gõ);
// - người hỏi không dùng được ý định tri thức nào thì không gọi model; câu mang chuỗi giống bí mật không gửi ra ngoài;
// - chỉ lượt route tri thức vào lịch sử (lượt khác có thể mang số nghiệp vụ); phát lại không gọi model.
func TestVietLaiRaoSoatDocLap(t *testing.T) {
	if _, why := checkRewrite("câu", nil, []string{"Quy trình nghỉ phép năm ２０２５ thế nào?"}); !strings.Contains(why, "ngoài 0–9") {
		t.Errorf("chữ số toàn chiều rộng phải bị loại, được %q", why)
	}
	a, _ := soTayAsk(t)
	const goc = "Muốn nghỉ thì phải báo trước mấy hôm?"
	// mốc do model thêm vào câu viết lại không đổi ngày hỏi: knowledgeAsOf chỉ nhận mốc có trong câu người hỏi gõ
	now := time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC)
	in := a.RT.Normalizer.Normalize("Năm 2025, quy trình nghỉ phép phải gửi đơn trước bao lâu?", normalization.Options{Now: now})
	if d, _ := knowledgeAsOf(in, now, in.Raw); d.Year() != 2025 {
		t.Fatalf("tiền đề: người hỏi tự nêu mốc thì ngày hỏi là cuối mốc, được %v", d)
	}
	if d, m := knowledgeAsOf(in, now, "Muốn nghỉ thì phải báo trước mấy hôm?"); !d.Equal(now) || m != "" {
		t.Errorf("mốc không có trong câu người hỏi gõ: muốn hôm nay, được %v %q", d, m)
	}
	v := &vietLaiGia{bang: map[string]RewriteResult{}}
	h := NewMemoryHistory(5)
	a.Deps.Rewriter, a.Deps.History = v, h
	v.reqs = nil
	hoiSoTay(t, a, "khach", "c2", goc)
	if len(v.reqs) != 0 {
		t.Errorf("người hỏi không có capability tri thức: không được gọi model, được %d lần", len(v.reqs))
	}
	const biMat = "Cho hỏi password=Abcd1234xyz dùng cho cổng nhân sự được không?"
	if traces.Sanitize(biMat) == biMat {
		t.Fatal("tiền đề: bộ che phải nhận chuỗi này là bí mật")
	}
	hoiSoTay(t, a, "nhan-vien", "c3", biMat)
	if len(v.reqs) != 0 {
		t.Errorf("câu mang bí mật không được gửi ra model, được %d lần", len(v.reqs))
	}
	hoiSoTay(t, a, "nhan-vien", "c4", "Thời tiết hôm nay thế nào?") // ngoài phạm vi: route không phải tri thức
	if got, _ := h.Recent(context.Background(), contracts.TenantID(a.RT.Meta.Tenant), "u-nhan-vien", "c4", 5); len(got) != 0 {
		t.Errorf("lượt không phải route tri thức không được vào lịch sử, được %+v", got)
	}
}

// Câu nêu năm làm ĐIỀU KIỆN bên trong ("vào làm năm 2025") không đổi ngày hỏi: trả bản đang hiệu lực (soát độc lập 26/10).
func TestMocLamDieuKienKhongDoiNgayHoi(t *testing.T) {
	a, _ := soTayAsk(t)
	out := hoiSoTay(t, a, "nhan-vien", "c", "Nhân viên vào làm năm 2025 thì nghỉ phép phải gửi đơn trước bao lâu?")
	if r := out.Response; !strings.Contains(r.Answer, "5 ngày làm việc") || len(r.Citations) == 0 || r.Citations[0].Source.DocumentVersion != 2 {
		t.Errorf("muốn bản 2 (5 ngày), được %s %q %+v", r.Outcome, r.Answer, r.Citations)
	}
}

// Soát độc lập 26/10, vòng 2: (A) trả theo mốc thì câu giao NÓI RA; câu viết lại đưa năm điều kiện lên đầu không đổi ngày hỏi (xét "đứng đầu" trên câu người
// hỏi gõ). (B) câu viết lại qua CÙNG cổng độ phủ như dự phòng S4 — chèn từ khoá của pack không giúp câu ngoài kho lọt; câu nối tiếp đúng vẫn được dùng.
func TestVietLaiMocVaDoPhu(t *testing.T) {
	a, _ := soTayAsk(t)
	out := hoiSoTay(t, a, "nhan-vien", "m0", "Năm 2025, quy trình nghỉ phép phải gửi đơn trước bao lâu?")
	if r := out.Response.Answer; !strings.Contains(r, "3 ngày làm việc") || !strings.HasPrefix(r, "Theo mốc “Năm 2025” trong câu hỏi") {
		t.Errorf("trả theo mốc phải nói ra mốc: %q", r)
	}
	const dieuKien = "Nhân viên vào làm năm 2025 thì nghỉ phép phải gửi đơn trước bao lâu?"
	v := &vietLaiGia{bang: map[string]RewriteResult{
		dieuKien: viet("Năm 2025, nhân viên vào làm phải gửi đơn nghỉ phép trước bao lâu?"),
		"Lãi suất tiết kiệm kỳ hạn dài hiện nay thế nào?": viet("Quy định về lãi suất tiết kiệm kỳ hạn dài là gì?"),
		"Thế trưởng nhóm không duyệt thì sao?":            viet("Nếu trưởng nhóm không duyệt đơn xin nghỉ phép năm thì xử lý thế nào?"),
	}}
	a.Deps.Rewriter, a.Deps.History = v, NewMemoryHistory(5)
	a.Deps.IntentFallback = KnowledgeProbe{Knowledge: a.Deps.Knowledge, Name: "hoi_so_tay", MinCover: ProbeMinCover}
	hoiSoTay(t, a, "nhan-vien", "m1", "Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?")
	if r := hoiSoTay(t, a, "nhan-vien", "m1", dieuKien).Response.Answer; !strings.Contains(r, "5 ngày làm việc") || strings.Contains(r, "Theo mốc") {
		t.Errorf("năm làm điều kiện, model đưa lên đầu: muốn bản 2 không mốc, được %q", r)
	}
	if r := hoiSoTay(t, a, "nhan-vien", "m2", "Lãi suất tiết kiệm kỳ hạn dài hiện nay thế nào?").Response; r.Outcome == contracts.OutcomeResolved {
		t.Errorf("câu ngoài kho, model chèn từ khoá: không được trả lời bằng tài liệu, được %q", r.Answer)
	}
	if r := hoiSoTay(t, a, "nhan-vien", "m1", "Thế trưởng nhóm không duyệt thì sao?").Response; r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "2 ngày làm việc") {
		t.Errorf("câu nối tiếp đúng vẫn qua cổng độ phủ: được %s %q", r.Outcome, r.Answer)
	}
}

// (B) cổng độ phủ của câu viết lại trên kho mà chỉ mục LUÔN trả một đoạn (văn bản dài: "chữ nào cũng có"): đoạn chứa từ vựng của pack ("quy định") nhưng
// không phủ nội dung câu hỏi ⇒ câu viết lại không được dùng; đếm cả từ vựng thì đoạn lại "phủ" ≥ 50% — vì vậy phải trừ từ vựng.
func TestVietLaiDoPhuTruTuVung(t *testing.T) {
	a, _ := soTayAsk(t)
	r := truyDoan{"Quy định chung: hợp đồng kỳ hạn dài phải được lưu trữ."}
	const goc = "Lãi suất tiết kiệm kỳ hạn dài hiện nay thế nào?"
	v := &vietLaiGia{bang: map[string]RewriteResult{goc: viet("Quy định về lãi suất tiết kiệm kỳ hạn dài là gì?")}}
	a.Deps.Knowledge, a.Deps.Rewriter = r, v
	a.Deps.IntentFallback = KnowledgeProbe{Knowledge: r, Name: "hoi_so_tay", MinCover: ProbeMinCover}
	if out := hoiSoTay(t, a, "nhan-vien", "c", goc); out.Response.Outcome == contracts.OutcomeResolved || len(v.reqs) != 1 {
		t.Errorf("câu viết lại không phủ câu hỏi: không được trả lời bằng đoạn lạc (gọi model %d lần), được %s %q", len(v.reqs), out.Response.Outcome, out.Response.Answer)
	}
}

// Câu viết lại NHIỀU Ý: mỗi ý qua rào riêng — ý không qua độ phủ không được trả lời bằng tài liệu; câu giao nói rõ ý đó chưa có (soát độc lập 26/10, vòng 3).
func TestVietLaiNhieuYBoYKhongPhu(t *testing.T) {
	a, _ := soTayAsk(t)
	const dung, lac = "Theo quy trình nghỉ phép, nghỉ ốm đột xuất thì báo ai?", "Quy định giờ mở cửa căng tin là gì?"
	r := truyTheoCau{dung: "Nghỉ ốm đột xuất: báo trưởng nhóm trong buổi sáng của ngày nghỉ.", lac: "Quy định chung: hồ sơ lưu tại phòng hành chính."}
	const goc = "Nghỉ ốm báo ai và căng tin mở cửa mấy giờ?"
	v := &vietLaiGia{bang: map[string]RewriteResult{goc: viet(lac, dung)}}
	a.Deps.Knowledge, a.Deps.Rewriter = r, v
	a.Deps.IntentFallback = KnowledgeProbe{Knowledge: r, Name: "hoi_so_tay", MinCover: ProbeMinCover}
	out := hoiSoTay(t, a, "nhan-vien", "c", goc)
	if ans := out.Response.Answer; !strings.Contains(ans, "báo trưởng nhóm") || strings.Contains(ans, "phòng hành chính") || !strings.Contains(ans, "Còn 1 ý khác trong câu hỏi") ||
		strings.Contains(ans, "căng tin") {
		t.Errorf("ý lạc phải bị loại và nói rõ còn ý chưa có (không chép chữ model), ý đúng vẫn trả lời: %s %q", out.Response.Outcome, ans)
	}
	s4Co(t, out, "→ bỏ “"+lac+"”") // vết S4 kể lý do bỏ ý lạc dù nó đứng TRƯỚC câu được dùng
	v.bang[goc] = viet(dung, lac)
	s4Co(t, hoiSoTay(t, a, "nhan-vien", "c2", goc), "→ bỏ “"+lac+"”") // và khi nó đứng SAU
}

// truyTheoCau trả đúng một đoạn cho câu truy vấn khớp khoá (không khớp: không đoạn nào).
type truyTheoCau map[string]string

func (r truyTheoCau) Retrieve(_ context.Context, _ contracts.Principal, q string, _ int) ([]contracts.Evidence, error) {
	if s, ok := r[q]; ok {
		return []contracts.Evidence{{ID: "D#" + q, Kind: contracts.EvidencePassage, Text: s, Source: contracts.SourceRef{SourceType: "document", Name: "Sổ tay", DocumentID: "D", DocumentVersion: 1}}}, nil
	}
	return nil, nil
}

// Ngưỡng phủ 0 (pack khai knowledge_fallback_min_cover: 0) chỉ tắt LUẬT PHỦ CHỮ: câu viết lại mà chỉ mục không trả đoạn nào vẫn bị bỏ
// (cổng "không đoạn nào qua ngưỡng" của hoi_thoai.go) — soát độc lập 04/11: điều kiện cũ MinCover > 0 tắt luôn cả cổng này.
func TestVietLaiDoPhu0VanCanDoan(t *testing.T) {
	a, _ := soTayAsk(t)
	const goc = "Nghỉ ốm đột xuất thì báo cho ai?"
	r := truyTheoCau{} // chỉ mục không trả đoạn nào
	v := &vietLaiGia{bang: map[string]RewriteResult{goc: viet("Theo quy trình nghỉ phép, nghỉ ốm đột xuất thì báo ai?")}}
	a.Deps.Knowledge, a.Deps.Rewriter = r, v
	a.Deps.IntentFallback = KnowledgeProbeFor(r, "hoi_so_tay", new(float64))
	s4Co(t, hoiSoTay(t, a, "nhan-vien", "c", goc), "không đoạn nào qua ngưỡng")
}
