package main

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// docsOnlyFixture chép pack CHỈ TÀI LIỆU của examples/01-knowledge-base (không có sources.yaml) và tài liệu của nó vào <dataRoot>/<tenant>/docs,
// đổi dòng tenant của pack.yaml thành tenantID.
func docsOnlyFixture(t *testing.T, tenantID string) (packDir, dataRoot string) {
	t.Helper()
	tmp := t.TempDir()
	packDir, dataRoot = filepath.Join(tmp, "pack"), filepath.Join(tmp, "data")
	copyTree(t, repoPath("examples/01-knowledge-base/pack"), packDir)
	copyTree(t, repoPath("examples/01-knowledge-base/docs"), filepath.Join(dataRoot, tenantID, "docs"))
	if _, err := os.Stat(filepath.Join(packDir, "sources.yaml")); err == nil {
		t.Fatal("pack ví dụ 01 có sources.yaml — test này không còn thử pack chỉ tài liệu")
	}
	p := filepath.Join(packDir, "pack.yaml")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	out := strings.Replace(string(b), "tenant: so-tay-mau", "tenant: "+tenantID, 1)
	if out == string(b) && tenantID != "so-tay-mau" {
		t.Fatal("pack.yaml không có dòng tenant để đổi")
	}
	if err := os.WriteFile(p, []byte(out), 0o644); err != nil {
		t.Fatal(err)
	}
	return packDir, dataRoot
}

// askDocsOnly dựng server HTTP của app với một principal vai nhan-vien rồi hỏi hai câu: câu có trong kho phải trích QT-NGHI-PHEP, câu ngoài kho
// phải OUT_OF_SCOPE.
func askDocsOnly(t *testing.T, a *app) {
	t.Helper()
	pr := contracts.Principal{ID: "u-nv", TenantID: contracts.TenantID(a.tenantID()), Kind: contracts.PrincipalUser, Roles: []string{"nhan-vien"}}
	ts := httptest.NewServer(newServer(a, map[string]contracts.Principal{"t-nv": pr}, slog.New(slog.NewTextHandler(io.Discard, nil))).handler())
	t.Cleanup(ts.Close)
	e := &env{t: t, ts: ts}
	r := decodeAs[contracts.AskResponse](t, e.ask("t-nv", "Đơn nghỉ phép năm gửi trước mấy ngày?"))
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "trước ít nhất 5 ngày làm việc") || len(r.Citations) == 0 ||
		r.Citations[0].Source.DocumentID != "QT-NGHI-PHEP" {
		t.Errorf("câu trong kho: muốn RESOLVED trích QT-NGHI-PHEP bản 2, được %s → %q %+v", r.Outcome, r.Answer, r.Citations)
	}
	if r := decodeAs[contracts.AskResponse](t, e.ask("t-nv", "Căng tin mở cửa vào cuối tuần không?")); r.Outcome != contracts.OutcomeOutOfScope {
		t.Errorf("câu ngoài kho: muốn OUT_OF_SCOPE, được %s → %q", r.Outcome, r.Answer)
	}
}

// T2-3: pack CHỈ TÀI LIỆU (không có sources.yaml) nạp và phục vụ được qua đúng đường của `eais ingest` / `eais serve` (newApp → ingest →
// server): không quan sát số liệu nào, tài liệu trả lời được, câu ngoài kho ngoài phạm vi. Ca âm: pack CÓ chỉ số mà mất sources.yaml vẫn bị
// chặn (không phục vụ số liệu rỗng trong im lặng); pack có sources.yaml giữ hành vi cũ (newEnv của các test khác đi qua đó).
func TestPackChiTaiLieu(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	packDir, dataRoot := docsOnlyFixture(t, "so-tay-mau")
	a, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), log)
	if err != nil {
		t.Fatalf("newApp với pack chỉ tài liệu: %v", err)
	}
	rep, err := a.ingest(context.Background())
	if err != nil || rep.Observations != 0 || rep.Quarantined != 0 || rep.Held != 0 || rep.Documents != 5 {
		t.Fatalf("ingest pack chỉ tài liệu: muốn 5 bản tài liệu, 0 quan sát; được %+v %v", rep, err)
	}
	askDocsOnly(t, a)

	ct := filepath.Join(t.TempDir(), "pack")
	copyTree(t, repoPath("tenants/construction/pack"), ct)
	if err := os.Remove(filepath.Join(ct, "sources.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, err := newApp(config{Pack: ct, Data: dataRoot}, newMemStore(), log); err == nil || !strings.Contains(err.Error(), "sources.yaml") {
		t.Errorf("pack có chỉ số mà thiếu sources.yaml phải bị chặn, được %v", err)
	}
}

// Pack KHÔNG khai chỉ số mà CÓ sources.yaml hỏng hoặc sai: vẫn bị chặn như mọi pack, không lặng lẽ thành pack chỉ tài liệu.
func TestPackChiTaiLieuSourcesHong(t *testing.T) {
	for name, body := range map[string]string{
		"yaml hỏng":           "entities_file: [\n",
		"trường lạ":           "entities_file: e.json\nentity_lists: [{list: a, type: b}]\nkhong_co: 1\n",
		"thiếu entities_file": "sources: []\n",
	} {
		packDir, dataRoot := docsOnlyFixture(t, "so-tay-mau")
		if err := os.WriteFile(filepath.Join(packDir, "sources.yaml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := newApp(config{Pack: packDir, Data: dataRoot}, newMemStore(), slog.New(slog.NewTextHandler(io.Discard, nil))); err == nil ||
			!strings.Contains(err.Error(), "sources.yaml") {
			t.Errorf("%s: newApp phải lỗi nhắc sources.yaml, được %v", name, err)
		}
	}
}

// Pack chỉ tài liệu mà docs/ không còn tài liệu .md nào (chỉ acl.json): ingest LỖI và kho giữ nguyên tài liệu của lần nạp trước — nạp là
// THAY toàn bộ dữ liệu của tenant, nạp rỗng là xoá kho trong im lặng.
func TestPackChiTaiLieuKhongTaiLieuThiKhongNap(t *testing.T) {
	packDir, dataRoot := docsOnlyFixture(t, "so-tay-mau")
	a, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.ingest(context.Background()); err != nil {
		t.Fatal(err)
	}
	mds, _ := filepath.Glob(filepath.Join(dataRoot, "so-tay-mau", "docs", "*.md"))
	for _, p := range mds {
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	if rep, err := a.ingest(context.Background()); err == nil || !strings.Contains(err.Error(), "không có tài liệu") {
		t.Fatalf("docs/ chỉ còn acl.json: muốn ingest lỗi, được %+v %v", rep, err)
	}
	askDocsOnly(t, a) // kho vẫn là lần nạp trước
}

// Cùng pack qua lệnh `eais ingest` thật trên PG (sổ nạp, giao dịch thay dữ liệu) rồi hỏi qua app dựng trên chính kho đó.
func TestPackChiTaiLieuQuaPG(t *testing.T) {
	st, _ := openPG(t)
	tn := uniqTenant("chi-tai-lieu")
	packDir, dataRoot := docsOnlyFixture(t, tn)
	rc, out, errOut := runCLI("ingest", "-pack", packDir, "-data", dataRoot)
	if rc != 0 || !strings.Contains(out, "NẠP "+tn+": 0 quan sát, 0 cách ly") || !strings.Contains(out, "tài liệu đã nạp: 5 bản") {
		t.Fatalf("eais ingest pack chỉ tài liệu: rc=%d\n%s%s", rc, out, errOut)
	}
	a, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	askDocsOnly(t, a)
}
