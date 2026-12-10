package rag

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestRetrieveOutOfCorpusTopicSilenced(t *testing.T) {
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

func TestRetrieveHalfOutOfCorpusTopicSilenced(t *testing.T) {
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

func TestRetrieveCommonWordsNotEvidence(t *testing.T) {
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

	if ev, rep := hoi("Quy trình cấp thẻ gửi xe thế nào?"); len(ev) != 0 || !strings.Contains(rep.Silence, "2 / 4") || !strings.Contains(rep.Silence, "2 từ chung") {
		t.Errorf("chủ đề ngoài kho (từ chung không tính): muốn 0 đoạn, im '2 / 4' kèm '2 từ chung', được %v %q", ids(ev), rep.Silence)
	}
	if ev, _ := hoi("Quy trình đặt phòng họp cần xác nhận khi nào?"); len(ev) == 0 || ev[0].Source.DocumentID != "A" {
		t.Errorf("chủ đề có trong kho: phải có đoạn của A, được %v", ids(ev))
	}
}

func TestRetrieveCommonWordsRequireAllDocs(t *testing.T) {
	d := func(id, title, body string) Document {
		return Document{ID: id, Tenant: "a", Title: title, ACL: []string{"r"}, Body: body}
	}
	ix := NewMemoryIndex("a", []Document{
		d("A", "Quy trình đặt phòng họp", "1. Người đặt gửi yêu cầu trên lịch chung trước một ngày.\n2. Thư ký xác nhận phòng trong buổi sáng."),
		d("B", "Quy trình hoàn ứng công tác", "1. Nộp chứng từ cho kế toán trong năm ngày sau chuyến đi.\n2. Kế toán chuyển khoản sau khi trưởng phòng ký."),
		d("C", "Hướng dẫn ca trực", "1. Nhân viên đăng ký ca với tổ trưởng vào thứ sáu."),
	})

	q := "Quy trình đặt phòng họp gấp thì liên hệ ai?"
	ctx := contracts.WithKnowledgeQuery(context.Background(), contracts.KnowledgeQuery{AsOf: time.Now(), Topic: q})
	if ev, err := ix.Retrieve(ctx, principal("a", "r"), q, 3); err != nil || len(ev) == 0 || ev[0].Source.DocumentID != "A" {
		t.Errorf("chữ ở 2 / 3 tài liệu không được coi là chữ chung: muốn đoạn của A, được %v %v", ids(ev), err)
	}
}

func TestRetrieveTwoDocsHaveNoCommonWords(t *testing.T) {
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
