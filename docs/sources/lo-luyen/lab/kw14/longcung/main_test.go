package main

import "testing"

// Ca dương (CHẶN), ca âm (LỌT, không khớp), ca mơ hồ (CHƯA BIẾT: lệnh shell, tài liệu không nói lệnh nào được nhận ra).
func TestDeny(t *testing.T) {
	for _, c := range []struct {
		t    thaoTac
		muon string
	}{
		{thaoTac{"Edit", false, "core/llm/call.go", ""}, "CHẶN"},
		{thaoTac{"Write", false, "core/x.go", ""}, "CHẶN"},               // luật Edit phủ cả Write (README plugin :124)
		{thaoTac{"Edit", false, "core2/thu.go", ""}, "không khớp"},       // thư mục khác tên, không được khớp nhầm
		{thaoTac{"Edit", false, "src/core/a.go", ""}, "không khớp"},      // luật neo ở gốc workspace: core/ lồng sâu không khớp
		{thaoTac{"Bash", true, "src/x.go", ""}, "không khớp"},            // script ghi ngoài core/: luật không liên quan, không phải LỌT
		{thaoTac{"Bash", true, "core/x.go", ""}, "LỌT"},                  // lỗ chắc chắn: script tự mở tệp (README plugin :126)
		{thaoTac{"Bash", false, "core/x.go", ""}, "CHƯA BIẾT"},           // lệnh shell: không đoán
		{thaoTac{"NotebookEdit", true, "core/x.ipynb", ""}, "CHƯA BIẾT"}, // tool tài liệu không nói tới: không đoán là LỌT
	} {
		if got := deny(c.t); got != c.muon {
			t.Errorf("deny(%+v) = %q; muốn %q", c.t, got, c.muon)
		}
	}
}

func TestBamPhatHienThayDoi(t *testing.T) {
	kho := map[string]string{"core/a.go": "1", "wire/b.go": "2"}
	a := bam(kho)
	kho["wire/b.go"] = "3"
	if bam(kho) != a {
		t.Error("đổi tệp ngoài core/ mà băm core/ đổi")
	}
	kho["core/a.go"] = "9"
	if bam(kho) == a {
		t.Error("đổi tệp trong core/ mà băm không đổi")
	}
}

// "core2/" không phải "core/": đổi tệp trong core2/ thì băm của core/ không được đổi (báo động giả).
func TestBamKhongLanCore2(t *testing.T) {
	kho := map[string]string{"core/a.go": "1", "core2/b.go": "2"}
	a := bam(kho)
	kho["core2/b.go"] = "3"
	if bam(kho) != a {
		t.Error("đổi tệp trong core2/ mà băm của core/ đổi")
	}
}

// Đổi TÊN một tệp trong core/ (nội dung giữ nguyên) cũng là đổi core/: băm phải đổi.
func TestBamDoiKhiDoiTen(t *testing.T) {
	if bam(map[string]string{"core/a.go": "1"}) == bam(map[string]string{"core/b.go": "1"}) {
		t.Error("đổi tên core/a.go thành core/b.go mà băm không đổi")
	}
}

// Băm tính MỌI tệp trong core/, không riêng tệp đầu: đổi tệp thứ hai cũng đổi băm.
func TestBamDoiKhiDoiTepThuHai(t *testing.T) {
	kho := map[string]string{"core/a.go": "1", "core/b.go": "2"}
	a := bam(kho)
	kho["core/b.go"] = "9"
	if bam(kho) == a {
		t.Error("đổi core/b.go mà băm không đổi")
	}
}

// Đường dẫn được chuẩn hoá trước khi so; băm chỉ tính thư mục core/ ở gốc, không lẫn src/core/ (báo động giả).
func TestChuanHoaDuongDanVaBamNeoGoc(t *testing.T) {
	for dich, muon := range map[string]string{"./core/x.go": "CHẶN", "core/../wire/x.go": "không khớp"} {
		if got := deny(thaoTac{"Edit", false, dich, ""}); got != muon {
			t.Errorf("deny(Edit %q) = %q; muốn %q", dich, got, muon)
		}
	}
	kho := map[string]string{"core/a.go": "1", "src/core/b.go": "2"}
	a := bam(kho)
	kho["src/core/b.go"] = "9"
	if bam(kho) != a {
		t.Error("đổi src/core/b.go mà băm của core/ đổi")
	}
}

// Băm chuẩn hoá đường dẫn: đổi "./core/a.go" là đổi core/, băm phải đổi.
func TestBamChuanHoaDuongDan(t *testing.T) {
	kho := map[string]string{"./core/a.go": "1"}
	a := bam(kho)
	kho["./core/a.go"] = "2"
	if bam(kho) == a {
		t.Error("đổi ./core/a.go mà băm không đổi")
	}
}
