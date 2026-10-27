package rag

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// Biết im: chủ đề của lượt (KnowledgeQuery.Topic) mà từ nửa số từ nội dung trở lên không có trong đoạn nào người hỏi thấy thì kho
// không nói tới điều được hỏi — không đoạn nào là bằng chứng, dù một chữ trùng hợp vượt MinScore. Không có Topic thì như cũ.
func TestRetrieveChuDeNgoaiKho(t *testing.T) {
	d := Document{ID: "BP", Tenant: "a", Title: "Biện pháp thi công trụ cầu", ACL: []string{"r"},
		Body: "1. Bê tông trụ đổ liên tục theo từng lớp dày không quá 50 cm.\n2. Bảo dưỡng ẩm ít nhất 7 ngày."}
	ix := NewMemoryIndex("a", []Document{d})
	pr := principal("a", "r")
	q := "thủ tục xin giấy phép đổ thải gồm những gì?"
	ctx := func(topic string) context.Context {
		return contracts.WithKnowledgeQuery(context.Background(), contracts.KnowledgeQuery{AsOf: time.Now(), Topic: topic})
	}
	if ev, err := ix.Retrieve(ctx(""), pr, q, 3); err != nil || len(ev) == 0 {
		t.Fatalf("không Topic: hành vi cũ (khớp 'tục' + 'đổ' của dòng 1, vượt MinScore) phải còn để so, được %v / %v", ev, err)
	}
	if ev, err := ix.Retrieve(ctx(q), pr, q, 3); err != nil || len(ev) != 0 {
		t.Errorf("chủ đề ngoài kho: muốn 0 đoạn, được %v / %v", ev, err)
	}
	if ev, err := ix.Retrieve(ctx("đổ bê tông trụ mỗi lớp dày bao nhiêu"), pr, "đổ bê tông trụ mỗi lớp dày bao nhiêu", 3); err != nil || len(ev) == 0 {
		t.Errorf("chủ đề có trong kho: phải có đoạn, được %v / %v", ev, err)
	}
}

// Ranh giới đã chốt trước khi đo: ĐÚNG một nửa số từ của chủ đề ngoài kho thì đã im (≥ 1/2, không phải > 1/2); dưới một nửa thì không.
func TestRetrieveChuDeNuaNgoaiKho(t *testing.T) {
	d := Document{ID: "BP", Tenant: "a", Title: "Biện pháp thi công trụ cầu", ACL: []string{"r"},
		Body: "1. Bê tông trụ đổ liên tục theo từng lớp dày không quá 50 cm.\n2. Bảo dưỡng ẩm ít nhất 7 ngày."}
	ix := NewMemoryIndex("a", []Document{d})
	hoi := func(topic string) int {
		ctx := contracts.WithKnowledgeQuery(context.Background(), contracts.KnowledgeQuery{AsOf: time.Now(), Topic: topic})
		ev, err := ix.Retrieve(ctx, principal("a", "r"), "bê tông trụ thải rác", 3)
		if err != nil {
			t.Fatal(err)
		}
		return len(ev)
	}
	if n := hoi("bê tông thải"); n == 0 {
		t.Error("1/3 từ của chủ đề ngoài kho: chưa tới ngưỡng, phải còn đoạn")
	}
	if n := hoi("bê tông thải rác"); n != 0 {
		t.Errorf("đúng 2/4 từ của chủ đề ngoài kho: phải im, được %d đoạn", n)
	}
}

// Từ CHUNG (có ở MỌI tài liệu người hỏi thấy, kho ≥ 2 tài liệu — "quy trình" trong tiêu đề mọi tài liệu) không phải bằng chứng chủ đề có trong kho: câu
// hỏi chỉ trùng kho ở từ chung và vài từ lẻ thì vẫn im. Đối chứng: câu về tài liệu có thật, cùng từ chung, vẫn có đoạn.
func TestRetrieveChuDeTuChungKhongLaBangChung(t *testing.T) {
	d := func(id, title, body string) Document {
		return Document{ID: id, Tenant: "a", Title: title, ACL: []string{"r"}, Body: body}
	}
	ix := NewMemoryIndex("a", []Document{
		d("A", "Quy trình đặt phòng họp", "1. Người đặt gửi yêu cầu trên lịch chung trước một ngày.\n2. Thư ký xác nhận phòng trong buổi sáng."),
		d("B", "Quy trình hoàn ứng công tác", "1. Nộp chứng từ cho kế toán trong năm ngày sau chuyến đi.\n2. Kế toán chuyển khoản sau khi trưởng phòng ký."),
		d("C", "Quy trình đăng ký ca trực", "1. Nhân viên đăng ký ca với tổ trưởng vào thứ sáu.\n2. Tổ trưởng cấp lịch trực cho tuần sau."),
	})
	hoi := func(q string) ([]contracts.Evidence, contracts.RetrievalReport) {
		var rep contracts.RetrievalReport
		ctx := contracts.WithKnowledgeQuery(context.Background(), contracts.KnowledgeQuery{AsOf: time.Now(), Topic: q, Report: &rep})
		ev, err := ix.Retrieve(ctx, principal("a", "r"), q, 3)
		if err != nil {
			t.Fatal(err)
		}
		return ev, rep
	}
	// [quy, trình] chung; [cấp, gửi] có (nghĩa khác); [thẻ, xe] không có: 2 / 4 từ không chung vắng mặt ⇒ im.
	if ev, rep := hoi("Quy trình cấp thẻ gửi xe thế nào?"); len(ev) != 0 || !strings.Contains(rep.Silence, "2 / 4") || !strings.Contains(rep.Silence, "2 từ chung") {
		t.Errorf("chủ đề ngoài kho (từ chung không tính): muốn 0 đoạn, im '2 / 4' kèm '2 từ chung', được %v %q", ids(ev), rep.Silence)
	}
	if ev, _ := hoi("Quy trình đặt phòng họp cần xác nhận khi nào?"); len(ev) == 0 || ev[0].Source.DocumentID != "A" {
		t.Errorf("chủ đề có trong kho: phải có đoạn của A, được %v", ids(ev))
	}
}

// Chữ chung phải có ở MỌI tài liệu người hỏi thấy: chữ ở quá nửa mà không ở mọi tài liệu vẫn tính là có trong kho — nếu không, câu hỏi
// khẩu ngữ (nhiều chữ đệm không có trong kho) về một tài liệu có thật bị im oan.
func TestRetrieveChuDeTuChungPhaiCoOMoiTaiLieu(t *testing.T) {
	d := func(id, title, body string) Document {
		return Document{ID: id, Tenant: "a", Title: title, ACL: []string{"r"}, Body: body}
	}
	ix := NewMemoryIndex("a", []Document{
		d("A", "Quy trình đặt phòng họp", "1. Người đặt gửi yêu cầu trên lịch chung trước một ngày.\n2. Thư ký xác nhận phòng trong buổi sáng."),
		d("B", "Quy trình hoàn ứng công tác", "1. Nộp chứng từ cho kế toán trong năm ngày sau chuyến đi.\n2. Kế toán chuyển khoản sau khi trưởng phòng ký."),
		d("C", "Hướng dẫn ca trực", "1. Nhân viên đăng ký ca với tổ trưởng vào thứ sáu."),
	})
	// [quy, trình] ở 2 / 3 tài liệu: không phải chữ chung; 4 / 9 từ vắng mặt < nửa ⇒ không im.
	q := "Quy trình đặt phòng họp gấp thì liên hệ ai?"
	ctx := contracts.WithKnowledgeQuery(context.Background(), contracts.KnowledgeQuery{AsOf: time.Now(), Topic: q})
	if ev, err := ix.Retrieve(ctx, principal("a", "r"), q, 3); err != nil || len(ev) == 0 || ev[0].Source.DocumentID != "A" {
		t.Errorf("chữ ở 2 / 3 tài liệu không được coi là chữ chung: muốn đoạn của A, được %v %v", ids(ev), err)
	}
}

// Kho chỉ có HAI tài liệu người hỏi thấy: chữ có ở cả hai chỉ là một lần trùng, không phải chữ khung của kho — không được bỏ khỏi hai vế.
// Ví dụ: "số" (của "số báo cáo hiện trường" và của "số liệu") bị coi là chữ chung ⇒ 3 / 6 từ vắng mặt ⇒ câu đúng chủ đề bị im; tính "số" thì 3 / 7 < nửa.
func TestRetrieveChuDeHaiTaiLieuKhongCoTuChung(t *testing.T) {
	d := func(id, title, body string) Document {
		return Document{ID: id, Tenant: "a", Title: title, ACL: []string{"r"}, Body: body}
	}
	ix := NewMemoryIndex("a", []Document{
		d("SOP-FUEL-01", "Quy trình xử lý chênh lệch nhiên liệu", "1. Khi lượng xuất kho và lượng tiêu thụ đo được của một máy lệch nhau quá dung sai trong một ngày, tổ trưởng kho lập biên bản đối soát trong vòng 24 giờ.\n2. Phiếu xuất kho là chứng từ có thẩm quyền cho lượng xuất; số báo cáo hiện trường chỉ dùng để tham khảo."),
		d("GHI-CHU", "Ghi chú nội bộ", "Số liệu tồn kho cập nhật vào cuối tuần."),
	})
	q := "theo quy trình số đội báo có giá trị gì?"
	var rep contracts.RetrievalReport
	ctx := contracts.WithKnowledgeQuery(context.Background(), contracts.KnowledgeQuery{AsOf: time.Now(), Topic: q, Report: &rep})
	if ev, err := ix.Retrieve(ctx, principal("a", "r"), q, 3); err != nil || len(ev) == 0 || ev[0].ID != "SOP-FUEL-01#1" {
		t.Errorf("hai tài liệu: \"số\" không phải chữ chung, phải có đoạn 2 của SOP-FUEL-01; được %v %v im %q", ids(ev), err, rep.Silence)
	}
}
