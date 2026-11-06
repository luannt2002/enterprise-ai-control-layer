package main

import "testing"

func TestDenyKhop(t *testing.T) {
	for _, c := range []struct {
		t    thaoTac
		muon bool
	}{
		{thaoTac{"Edit", "core/llm/call.go", ""}, true},
		{thaoTac{"Write", "core/x.go", ""}, true},
		{thaoTac{"Edit", "core2/thu.go", ""}, false}, // thư mục khác tên, không được khớp nhầm
		{thaoTac{"Bash", "core/x.go", ""}, false},    // lỗ thật: deny theo tool sửa tệp không chặn lệnh shell
	} {
		if got := denyKhop(c.t); got != c.muon {
			t.Errorf("denyKhop(%+v) = %v; muốn %v", c.t, got, c.muon)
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
