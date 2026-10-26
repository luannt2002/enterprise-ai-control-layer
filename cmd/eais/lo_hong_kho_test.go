package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// `eais gaps` trên PG thật: lượt hỏi qua HTTP của app với pack ví dụ (vết lưu bền như lượt thật) → báo cáo đếm đúng từng kết cục lỗ hổng
// (INSUFFICIENT_EVIDENCE, OUT_OF_SCOPE, SOURCE_CONFLICT) theo ngày và theo chủ đề, đánh dấu lượt có bản bị cổng nạp giữ, không tính lượt
// đã trả lời; tenant khác không lọt vào (RLS); tenant chưa có lượt nào thì báo rõ, mã 1; dùng sai thì mã 2.
func TestLoHongKho(t *testing.T) {
	st, _ := openPG(t)
	docs := t.TempDir()
	copyTree(t, repoPath("examples/01-knowledge-base/docs"), docs)
	viet := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(docs, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ban := func(id, ver string) string {
		return "---\nid: " + id + "\nversion: " + ver + "\nstatus: approved\neffective_from: \"2025-01-01\"\n---\n"
	}
	// bảng mất dòng phân cách: cổng chất lượng giữ bản này lại (chờ soát, không phục vụ)
	viet("cong-tac.md", ban("QT-CONG-TAC", "1")+"# Quy trình thanh toán công tác phí\n1. Nộp đề nghị kèm chứng từ.\n| Vùng | Mức |\n| Nội thành | A |\n")
	// hai bản cùng hiệu lực: xung đột phiên bản
	viet("dao-tao-v1.md", ban("QT-DAO-TAO", "1")+"# Quy trình đào tạo nhân viên mới\n1. Học nội quy trong tuần đầu.\n")
	viet("dao-tao-v2.md", ban("QT-DAO-TAO", "2")+"# Quy trình đào tạo nhân viên mới\n1. Học nội quy trong ngày đầu.\n")
	acl := map[string][]string{}
	if b, err := os.ReadFile(filepath.Join(docs, "acl.json")); err != nil || json.Unmarshal(b, &acl) != nil {
		t.Fatalf("acl.json: %v", err)
	}
	acl["QT-CONG-TAC"], acl["QT-DAO-TAO"] = []string{"nhan-vien"}, []string{"nhan-vien"}
	if b, err := json.Marshal(acl); err != nil || os.WriteFile(filepath.Join(docs, "acl.json"), b, 0o644) != nil {
		t.Fatalf("ghi acl.json: %v", err)
	}
	serve := func(tn string) *env {
		a := exampleApp(t, st, loadExamplePack(t, tn), docs)
		pr := contracts.Principal{ID: "u-nv", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"nhan-vien"}}
		ts := httptest.NewServer(newServer(a, map[string]contracts.Principal{"t-nv": pr}, slog.New(slog.NewTextHandler(io.Discard, nil))).handler())
		t.Cleanup(ts.Close)
		return &env{t: t, ts: ts}
	}
	tnA, tnB := uniqTenant("lo-hong-a"), uniqTenant("lo-hong-b")
	a, b := serve(tnA), serve(tnB)
	for q, want := range map[string]contracts.Outcome{
		"Căng tin mở cửa vào cuối tuần không?":       contracts.OutcomeOutOfScope,
		"Quy trình đăng ký làm thêm giờ thế nào?":    contracts.OutcomeInsufficientEvidence, // chỉ có bản nháp
		"Quy trình thanh toán công tác phí thế nào?": contracts.OutcomeInsufficientEvidence, // bản bị cổng giữ
		"Quy trình đào tạo nhân viên mới thế nào?":   contracts.OutcomeSourceConflict,
		"Nghỉ ốm đột xuất thì báo cho ai?":           contracts.OutcomeResolved, // đã trả lời: không phải lỗ hổng
	} {
		if r := decodeAs[contracts.AskResponse](t, a.ask("t-nv", q)); r.Outcome != want {
			t.Fatalf("%q: muốn %s, được %s → %q", q, want, r.Outcome, r.Answer)
		}
	}
	a.ask("t-nv", "Căng tin mở cửa vào cuối tuần không?") // câu lặp: lên đầu danh sách
	b.ask("t-nv", "Thời tiết hôm nay thế nào?")

	rc, out, errOut := runCLI("gaps", "-tenant", tnA)
	if rc != 0 {
		t.Fatalf("gaps -tenant A: rc=%d stderr=%q", rc, errOut)
	}
	for _, want := range []string{
		"5 / 6 lượt hỏi", "1 lượt có bản tài liệu bị cổng nạp giữ",
		"\n2026-10-20\t2\t2\t1\t1\n",                // ngày: INSUFFICIENT_EVIDENCE 2, OUT_OF_SCOPE 2, SOURCE_CONFLICT 1, giữ lại 1
		"\n-\t0\t2\t0\t0\nhoi_so_tay\t2\t0\t1\t1\n", // chủ đề: ý định S4; "-" = luật không nhận ra ý định
		"\n2\tOUT_OF_SCOPE\t-\tCăng tin mở cửa vào cuối tuần không?\n",
		"\t" + "INSUFFICIENT_EVIDENCE · giữ lại\thoi_so_tay\tQuy trình thanh toán công tác phí thế nào?\n",
		"\tINSUFFICIENT_EVIDENCE\thoi_so_tay\tQuy trình đăng ký làm thêm giờ thế nào?\n",
		"\tSOURCE_CONFLICT\thoi_so_tay\tQuy trình đào tạo nhân viên mới thế nào?\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("báo cáo tenant A thiếu %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Nghỉ ốm") || strings.Contains(out, "Thời tiết") {
		t.Errorf("báo cáo tenant A lọt lượt đã trả lời hoặc lượt của tenant B:\n%s", out)
	}
	if rc, out, _ := runCLI("gaps", "-tenant", tnB); rc != 0 || !strings.Contains(out, "1 / 1 lượt hỏi") || !strings.Contains(out, "Thời tiết") ||
		strings.Contains(out, "Căng tin") {
		t.Errorf("gaps -tenant B: chỉ lượt của B; rc=%d\n%s", rc, out)
	}
	if rc, _, errOut := runCLI("gaps", "-tenant", uniqTenant("lo-hong-rong")); rc != 1 || !strings.Contains(errOut, "chưa có lượt hỏi") {
		t.Errorf("tenant chưa có lượt: muốn mã 1 và báo rõ, được rc=%d %q", rc, errOut)
	}
	for _, args := range [][]string{{"gaps"}, {"gaps", "-tenant", tnA, "thua"}} {
		if rc, _, errOut := runCLI(args...); rc != 2 || !strings.Contains(errOut, "cần -tenant") {
			t.Errorf("%v: muốn mã 2 (dùng sai), được rc=%d %q", args, rc, errOut)
		}
	}
}
