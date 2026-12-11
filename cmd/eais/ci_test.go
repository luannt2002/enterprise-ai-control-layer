package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runSkipGate(t *testing.T, input string, args ...string) (int, string, string) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Fatalf("cần python3 để kiểm cổng SKIP: %v", err)
	}
	in := filepath.Join(t.TempDir(), "test.json")
	if err := os.WriteFile(in, []byte(input), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", append([]string{"-I", repoPath("scripts/kiem-skip-test.py")}, append(args, in)...)...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, out.String(), errb.String()
}

const (
	evPass = `{"Action":"pass","Package":"p","Test":"TestB","Elapsed":0}` + "\n"
	evSkip = `{"Action":"run","Package":"p","Test":"TestA"}` + "\n" +
		`{"Action":"output","Package":"p","Test":"TestA","Output":"    a_test.go:12: chưa có EAIS_PG_DSN\n"}` + "\n" +
		`{"Action":"skip","Package":"p","Test":"TestA","Elapsed":0}` + "\n"
	evPkgSkip = `{"Action":"skip","Package":"p/khongcotest"}` + "\n"
	evFail    = `{"Action":"run","Package":"p","Test":"TestC"}` + "\n" +
		`{"Action":"output","Package":"p","Test":"TestC","Output":"    c_test.go:7: lệch\n"}` + "\n" +
		`{"Action":"fail","Package":"p","Test":"TestC","Elapsed":0}` + "\n"
	evPkgFail = `{"Action":"fail","Package":"q","Elapsed":0,"FailedBuild":"q"}` + "\n"
)

func TestSkipGateScript(t *testing.T) {
	if code, out, errb := runSkipGate(t, evPass+evPkgSkip); code != 0 || !strings.Contains(out, "XANH") {
		t.Errorf("chỉ pass: %d %s%s, muốn 0", code, out, errb)
	}
	code, out, errb := runSkipGate(t, evPass+evSkip)
	if code != 1 || !strings.Contains(out, "SKIP: p TestA: chưa có EAIS_PG_DSN") || !strings.Contains(errb, "1 test SKIP ngoài danh sách") {
		t.Errorf("có test SKIP: %d\n%s%s\nmuốn 1 và nêu TestA kèm lý do", code, out, errb)
	}
	code, out, errb = runSkipGate(t, evPass+evFail)
	if code != 1 || !strings.Contains(out, "FAIL: p TestC") || !strings.Contains(errb, "1 test FAIL") {
		t.Errorf("có test FAIL: %d\n%s%s\nmuốn 1 và nêu TestC", code, out, errb)
	}
	code, out, errb = runSkipGate(t, evPass+evPkgFail)
	if code != 1 || !strings.Contains(out, "FAIL (gói): q") || !strings.Contains(errb, "1 gói FAIL") {
		t.Errorf("có gói FAIL (không dịch được): %d\n%s%s\nmuốn 1 và nêu gói q", code, out, errb)
	}
	allow := filepath.Join(t.TempDir(), "cho-phep.txt")
	os.WriteFile(allow, []byte("# lý do ghi ở đây\np TestA # cần PG của máy khác\n"), 0o644)
	if code, out, errb := runSkipGate(t, evPass+evSkip, "--cho-phep", allow); code != 0 || !strings.Contains(out, "được phép: p TestA") {
		t.Errorf("SKIP có trong danh sách cho phép: %d %s%s, muốn 0", code, out, errb)
	}
	if code, _, errb := runSkipGate(t, evPass, "--cho-phep", allow); code != 1 || !strings.Contains(errb, "THỪA: p TestA") {
		t.Errorf("mục cho phép không còn khớp: %d %s, muốn 1 (THỪA)", code, errb)
	}
	if code, _, errb := runSkipGate(t, ""); code != 2 || !strings.Contains(errb, "không có test nào") {
		t.Errorf("đầu vào rỗng: %d %s, muốn 2", code, errb)
	}
	if code, _, _ := runSkipGate(t, "không phải JSON\n"+evPass); code != 0 {
		t.Errorf("dòng rác lẫn trong luồng không được làm đỏ cổng khi vẫn có test pass: %d", code)
	}
}
