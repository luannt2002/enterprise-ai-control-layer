package rag

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	pdfTT26 = "" +
		"      Điều 1. Phạm vi điều chỉnh\n" +
		"      Thông tư này hướng dẫn việc lập danh mục văn bản quy định chi tiết và\n" +
		"nội dung được giao quy định, đăng ký xây dựng văn bản quy phạm pháp luật;\n" +
		"xây dựng nội dung chính sách, đánh giá tác động của chính sách; đánh giá tác\n" +
		"động của thủ tục hành chính và một số nội dung khác có liên quan đến xây\n" +
		"dựng, ban hành văn bản quy phạm pháp luật.\n" +
		"      Điều 2. Đăng tải hồ sơ dự án luật, pháp lệnh, nghị quyết trình Quốc\n" +
		"hội, Ủy ban Thường vụ Quốc hội trên Cổng Pháp luật quốc gia\n" +
		"       Cơ quan trình đăng tải hồ sơ dự án luật, pháp lệnh, nghị quyết trình Quốc\n" +
		"hội, Ủy ban Thường vụ Quốc hội trên Cổng Pháp luật quốc gia kể từ ngày gửi\n" +
		"hồ sơ theo quy định tại khoản 1 Điều 37 của Luật Ban hành văn bản quy phạm\n" +
		"pháp luật số 64/2025/QH15 được sửa đổi, bổ sung bởi Luật số 87/2025/QH15\n" +
		"(sau đây gọi chung là Luật) cho đến khi dự án luật, pháp lệnh, nghị quyết được thông\n" +
		"\f                                        2\n\n" +
		"qua. Đối với các hồ sơ dự án do Chính phủ trình, Bộ, cơ quan ngang Bộ chủ trì soạn\n" +
		"thảo có trách nhiệm đăng tải.\n" +
		"      Điều 12. Đánh giá tác động kinh tế - xã hội của chính sách\n" +
		"      Việc đánh giá tác động kinh tế - xã hội của chính sách được thực hiện\n" +
		"      2. Việc lập danh mục văn bản quy định chi tiết và nội dung được giao\n" +
		"quy định thuộc thẩm quyền ban hành của chính quyền địa phương được thực\n" +
		"hiện như sau:\n" +
		"       a) Cơ quan chuyên môn thuộc Ủy ban nhân dân, cơ quan quân sự, công an\n" +
		"cấp tỉnh, trong phạm vi lĩnh vực quản lý nhà nước của mình, căn cứ văn bản quy\n" +
		"phạm pháp luật của cơ quan nhà nước cấp trên để đề xuất danh mục văn bản quy\n" +
		"định chi tiết và nội dung được giao quy định thuộc thẩm quyền ban hành của\n" +
		"chính quyền cấp tỉnh theo Mẫu số 01 Phụ lục I ban hành kèm theo Thông tư này,\n" +
		"gửi Sở Tư pháp để tổng hợp, báo cáo Ủy ban nhân dân cấp tỉnh theo quy định tại\n" +
		"Điều 42 của Nghị định số 78/2025/NĐ-CP;\n" +
		"\f                                      3\n\n" +
		"      b) Phòng chuyên môn thuộc Ủy ban nhân dân cấp xã, cơ quan quân sự,\n" +
		"công an cấp xã, trong phạm vi lĩnh vực quản lý nhà nước của mình, căn cứ quy\n"
	pdfTHA = "" +
		"đổi tùy theo từng cách đo huyết áp (Bảng 1).\n" +
		"Bảng 1. Các ngưỡng chẩn đoán tăng huyết áp theo từng cách đo\n" +
		"                                    Huyết áp tâm\n" +
		"                                                        Huyết áp tâm trương\n" +
		"                                        thu\n" +
		"1. Cán bộ y tế đo theo đúng quy      ≥ 140                   ≥ 90 mmHg\n" +
		"trình                                mmHg                    ≥ 80 mmHg\n" +
		"- Siêu âm tim, siêu âm mạch:\n" +
		"o Siêu âm Doppler tim\n" +
		"o Siêu âm Doppler mạch cảnh.\n" +
		"\f                                        PHỤ LỤC 1\n" +
		" NGUYÊN NHÂN GÂY TĂNG HUYẾT ÁP THỨ PHÁT, CÁC YẾU TỐ NGUY CƠ\n" +
		"- Thừa cân/béo phì; béo bụng.\n" +
		"\f                                      PHỤ LỤC 2\n" +
		"                      QUY TRÌNH ĐO HUYẾT ÁP ĐÚNG\n" +
		"\f                                        PHỤ LỤC 3\n" +
		"           QUY TRÌNH 4 BƯỚC ĐIỀU TRỊ TĂNG HUYẾT ÁP TẠI TUYẾN CƠ SỞ\n" +
		"(Ban hành kèm theo Quyết định số 3192/QĐ-BYT ngày 31 tháng 8 năm 2010 của Bộ trưởng Bộ Y tế)\n" +
		"\f                                                    PHỤ LỤC 4\n" +
		"          CHIẾN LƯỢC ĐIỀU TRỊ TĂNG HUYẾT ÁP THEO ĐỘ HUYẾT ÁP VÀ NGUY CƠ TIM MẠCH\n"
)

func dongPDF(t *testing.T, text string, rules []HeadingRule) []string {
	t.Helper()
	res, err := headingRules(rules)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(pdfLines(text, res), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func TestPDFTextJoinsBrokenLines(t *testing.T) {
	luat := []HeadingRule{{Pattern: "^Chương", Level: 1}, {Pattern: "^Mục", Level: 2}, {Pattern: "^Điều", Level: 3}}
	got := dongPDF(t, pdfTT26, luat)
	for _, want := range []string{
		"Điều 1. Phạm vi điều chỉnh",
		"Thông tư này hướng dẫn việc lập danh mục văn bản quy định chi tiết và nội dung được giao quy định, đăng ký xây dựng văn bản quy phạm pháp luật; xây dựng nội dung chính sách, đánh giá tác động của chính sách; đánh giá tác động của thủ tục hành chính và một số nội dung khác có liên quan đến xây dựng, ban hành văn bản quy phạm pháp luật.",
		"Điều 2. Đăng tải hồ sơ dự án luật, pháp lệnh, nghị quyết trình Quốc hội, Ủy ban Thường vụ Quốc hội trên Cổng Pháp luật quốc gia",

		"Cơ quan trình đăng tải hồ sơ dự án luật, pháp lệnh, nghị quyết trình Quốc hội, Ủy ban Thường vụ Quốc hội trên Cổng Pháp luật quốc gia kể từ ngày gửi hồ sơ theo quy định tại khoản 1 Điều 37 của Luật Ban hành văn bản quy phạm pháp luật số 64/2025/QH15 được sửa đổi, bổ sung bởi Luật số 87/2025/QH15 (sau đây gọi chung là Luật) cho đến khi dự án luật, pháp lệnh, nghị quyết được thông qua. Đối với các hồ sơ dự án do Chính phủ trình, Bộ, cơ quan ngang Bộ chủ trì soạn thảo có trách nhiệm đăng tải.",
		"Điều 12. Đánh giá tác động kinh tế - xã hội của chính sách",
		"Việc đánh giá tác động kinh tế - xã hội của chính sách được thực hiện",
		"2. Việc lập danh mục văn bản quy định chi tiết và nội dung được giao quy định thuộc thẩm quyền ban hành của chính quyền địa phương được thực hiện như sau:",
		"a) Cơ quan chuyên môn thuộc Ủy ban nhân dân, cơ quan quân sự, công an cấp tỉnh, trong phạm vi lĩnh vực quản lý nhà nước của mình, căn cứ văn bản quy phạm pháp luật của cơ quan nhà nước cấp trên để đề xuất danh mục văn bản quy định chi tiết và nội dung được giao quy định thuộc thẩm quyền ban hành của chính quyền cấp tỉnh theo Mẫu số 01 Phụ lục I ban hành kèm theo Thông tư này, gửi Sở Tư pháp để tổng hợp, báo cáo Ủy ban nhân dân cấp tỉnh theo quy định tại",
		"Điều 42 của Nghị định số 78/2025/NĐ-CP;",
		"b) Phòng chuyên môn thuộc Ủy ban nhân dân cấp xã, cơ quan quân sự, công an cấp xã, trong phạm vi lĩnh vực quản lý nhà nước của mình, căn cứ quy",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("thiếu dòng %q\ncó: %q", want, got)
		}
	}
	if slices.Contains(got, "2") || slices.Contains(got, "3") {
		t.Errorf("số trang còn lại: %q", got)
	}

	if got := dongPDF(t, "phạm pháp luật của cơ quan nhà nước cấp trên để đề xuất danh mục văn bản quy\n\nđịnh chi tiết và nội dung được giao quy định thuộc thẩm quyền ban hành của\n", nil); len(got) != 2 {
		t.Errorf("nối qua dòng trống: %q", got)
	}

	if got := dongPDF(t, pdfTT26, nil); !slices.ContainsFunc(got, func(l string) bool {
		return strings.HasSuffix(l, "theo quy định tại Điều 42 của Nghị định số 78/2025/NĐ-CP;")
	}) {
		t.Errorf("không luật tiêu đề: câu gãy trước \"Điều 42 của …\" phải được nối: %q", got)
	}
}

func TestPDFTextPreservesTablesAndHeaders(t *testing.T) {
	got := dongPDF(t, pdfTHA, nil)
	for _, want := range []string{
		"Bảng 1. Các ngưỡng chẩn đoán tăng huyết áp theo từng cách đo",
		"Huyết áp tâm",
		"1. Cán bộ y tế đo theo đúng quy      ≥ 140                   ≥ 90 mmHg",
		"o Siêu âm Doppler tim",
		"o Siêu âm Doppler mạch cảnh.",
		"PHỤ LỤC 1", "PHỤ LỤC 2", "PHỤ LỤC 3", "PHỤ LỤC 4",
		"QUY TRÌNH 4 BƯỚC ĐIỀU TRỊ TĂNG HUYẾT ÁP TẠI TUYẾN CƠ SỞ",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("thiếu dòng %q\ncó: %q", want, got)
		}
	}

	var lap strings.Builder
	for _, cuoi := range []string{"liệu chính [1] và chương 2     cuối kỳ", "huống minh họa                           nghiên cứu", "kỳ"} {
		lap.WriteString("\f                                                        CĐR\n" +
			"Thời                                                                                           Minh        Mục tiêu chương\n" + cuoi + "\n")
	}
	if got := strings.Join(dongPDF(t, lap.String(), nil), "\n"); strings.Count(got, "CĐR") != 1 || strings.Count(got, "Thời") != 3 || !strings.Contains(got, "\nkỳ") {
		t.Errorf("đầu trang lặp ở 3 trang phải còn đúng một lần, dòng khác giữ nguyên: %q", got)
	}
}

func TestPDFCleanupAppliesOnlyToPDF(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"tt26.pdf", "tt26-txt.txt"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("Thông tư 26/2025/TT-BTP\n"+pdfTT26), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pdf := func(p string) (string, error) {
		b, err := os.ReadFile(p)
		return string(b), err
	}
	docs, err := Collect(context.Background(), []SourceSpec{{Kind: "files", Path: "tt26*", ACL: []string{"ks"}}}, FileKinds(pdf), "t", dir)
	if err != nil || len(docs) != 2 {
		t.Fatal(docs, err)
	}
	for _, d := range docs {
		if sach := strings.Contains(d.Body, "được thông qua. Đối với"); sach != (d.ID == "tt26") {
			t.Errorf("%s: làm sạch = %v, muốn chỉ tệp .pdf", d.ID, sach)
		}

		if want := []string{`trang 2: số trang "2"`, `trang 3: số trang "3"`}; d.ID == "tt26" && !slices.Equal(d.Dropped, want) || d.ID != "tt26" && d.Dropped != nil {
			t.Errorf("%s: dòng bỏ = %q, muốn %q (chỉ .pdf)", d.ID, d.Dropped, want)
		}
	}
}

func TestPDFPageNumbersRequireSequence(t *testing.T) {
	text := "Bảng 2. Định mức nhiên liệu\nMáy xúc EX-03, định mức lít mỗi ca:\n                         150\n" +
		"\fGhi chú: định mức trên áp dụng từ quý 3.\nMáy ủi DZ-01, định mức lít mỗi ca:\n                         95\n"
	out, bo := pdfClean(text, nil)
	if !strings.Contains(out, "\n                         150\n") || !strings.Contains(out, "\n                         95\n") || len(bo) != 0 {
		t.Errorf("số dữ liệu ở mép trang không thành dãy phải giữ, đứng riêng một dòng (không nối sang trang sau): ra %q, bỏ %q", out, bo)
	}

	text = "Máy xúc EX-03, định mức lít mỗi ca 150 lít.\n                         7\n\fMáy ủi DZ-01, định mức lít mỗi ca 95 lít.\n                         8\n"
	if out, bo := pdfClean(text, nil); strings.Contains(out, "7\n") || len(bo) != 2 {
		t.Errorf("số trang thành dãy phải bỏ và ghi lại: ra %q, bỏ %q", out, bo)
	}
}
