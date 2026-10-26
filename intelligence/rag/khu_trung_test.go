package rag

import (
	"context"
	"slices"
	"testing"
)

// Hai đoạn cùng chữ (sau chuẩn hoá NFC, chữ thường, khoảng trắng) từ hai tài liệu khác nhau chỉ giữ đoạn xếp trước; đoạn bị bỏ không
// chiếm chỗ của top-k, cả trên đường từ khoá lẫn đường lai.
func TestKhuTrungNoiDungTruocTopK(t *testing.T) {
	d := func(id, body string) Document {
		return Document{ID: id, Tenant: "t", Title: "Quy trình giàn giáo", ACL: []string{"ks"}, Body: body}
	}
	docs := []Document{
		d("GG-A", "1. Kiểm tra giàn giáo trước mỗi ca làm việc."),
		d("GG-B", "1.  KIỂM TRA giàn giáo trước mỗi ca làm việc."), // bản chép sang mã khác: chỉ khác hoa thường / khoảng trắng
		d("GG-C", "1. Giàn giáo cao trên 6 m phải có lan can kiểm tra."),
	}
	const cau = "Kiểm tra giàn giáo khi nào?"
	tu := NewMemoryIndex("t", docs)
	lai := chiMucLai(t, docs, &nhungGia{khaiNiem: khaiNiemThu})
	for name, ix := range map[string]*MemoryIndex{"từ khoá": tu, "lai": lai} {
		ev, err := ix.Retrieve(context.Background(), ksLai(""), cau, 2)
		if got := ids(ev); err != nil || len(got) != 2 || !slices.Contains(got, "GG-C#0") || slices.Contains(got, "GG-B#0") {
			t.Errorf("%s: muốn một đoạn của cặp trùng (GG-A, xếp trước) + GG-C, được %v %v", name, got, err)
		}
	}
}
