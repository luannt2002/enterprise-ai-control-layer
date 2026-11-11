package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// B8: mỗi lần /v1/evidence ghi MỘT dòng log đủ tái hiện — câu tra (băm + 80 ký tự đầu), k, đường truy xuất, mã + điểm từng đoạn, thời gian — và KHÔNG
// chép chữ của đoạn tài liệu, không ghi khoá trong câu.
func TestBangChungLog(t *testing.T) {
	const tn = "so-tay-bang-chung-log"
	rt := loadExamplePack(t, tn)
	a := exampleApp(t, newMemStore(), rt, repoPath("examples/01-knowledge-base/docs"))
	var buf bytes.Buffer
	srv := newServer(a, map[string]contracts.Principal{
		"tok-nv": {ID: "u-nv", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"nhan-vien"}},
	}, slog.New(slog.NewTextHandler(&buf, nil)))
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)
	cau := "Nghỉ ốm đột xuất thì báo cho ai? " + strings.Repeat("nghỉ ốm ", 20) + "sk-abcdefghijklmnopqrstuvwxyz0123456789"
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/evidence", strings.NewReader(`{"text":"`+cau+`","k":3}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer tok-nv")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, res.Body)
	res.Body.Close()
	var dong string
	for _, l := range strings.Split(buf.String(), "\n") {
		if strings.Contains(l, "lấy đoạn tài liệu") {
			dong = l
		}
	}
	if dong == "" {
		t.Fatalf("không có dòng log lấy đoạn tài liệu: %s", buf.String())
	}
	for _, f := range []string{"câu_băm=", "câu_đầu=", "câu_tra=", "k=3", "đường=", "QT-NGHI-PHEP@", "ms="} {
		if !strings.Contains(dong, f) {
			t.Errorf("log thiếu %q: %s", f, dong)
		}
	}
	if strings.Contains(dong, "trưởng nhóm") {
		t.Errorf("log không được chép chữ của đoạn: %s", dong)
	}
	if strings.Contains(dong, "sk-abcdefghijklmnopqrstuvwxyz") || strings.Contains(dong, strings.Repeat("nghỉ ốm ", 12)) {
		t.Errorf("câu tra chỉ 80 ký tự đầu, không khoá: %s", dong)
	}
	// Khoá nằm TRONG 80 ký tự đầu: chỉ traces.Sanitize che được (cắt 80 ký tự không cứu) — soát vòng 2: khoá ở sau ký tự 80 thì bỏ Sanitize test vẫn xanh.
	buf.Reset()
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/v1/evidence", strings.NewReader(`{"text":"nghỉ ốm sk-abcdefghijklmnopqrstuvwxyz0123456789 báo ai","k":3}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer tok-nv")
	if res, err = http.DefaultClient.Do(req); err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if l := buf.String(); !strings.Contains(l, "lấy đoạn tài liệu") || !strings.Contains(l, "câu_đầu=") || strings.Contains(l, "abcdefghijklmnop") {
		t.Errorf("khoá trong 80 ký tự đầu phải bị che ở câu_đầu và câu_tra: %s", l)
	}
}
