package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
)

// POST /v1/evidence: đoạn tài liệu người hỏi được đọc cho một câu (S2 + S6, không sinh câu). Quyền như lượt tri thức: vai có capability của ý định
// tri thức đọc được; vai không có capability ⇒ 0 đoạn (không lỗi, không lộ có hay không); principal tenant khác ⇒ chặn; thân chặt như /v1/ask.
func TestBangChungHTTP(t *testing.T) {
	const tn = "so-tay-bang-chung"
	rt := loadExamplePack(t, tn)
	// quan-ly có trong ACL của QT-NGHI-PHEP nhưng (riêng test này) không có capability đọc tài liệu: chỉ Policy.Holding chặn được — ACL thì cho qua
	rt.Policy.Roles["quan-ly"] = policy.RoleDef{Scope: "all"}
	a := exampleApp(t, newMemStore(), rt, repoPath("examples/01-knowledge-base/docs"))
	user := func(id, tenant, role string) contracts.Principal {
		return contracts.Principal{ID: id, TenantID: contracts.TenantID(tenant), Kind: contracts.PrincipalUser, Roles: []string{role}}
	}
	srv := newServer(a, map[string]contracts.Principal{
		"tok-nv":    user("u-nv", tn, "nhan-vien"),
		"tok-khach": user("u-khach", tn, "khach"),
		"tok-ql":    user("u-ql", tn, "quan-ly"),
		"tok-khac":  user("u-khac", "tenant-khac", "nhan-vien"),
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)
	post := func(tok, body string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/evidence", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	evidence := func(body string) []contracts.Evidence {
		t.Helper()
		var out struct {
			Evidence []contracts.Evidence `json:"evidence"`
		}
		if err := json.Unmarshal([]byte(body), &out); err != nil || out.Evidence == nil {
			t.Fatalf("thân trả về: %v %s", err, body)
		}
		return out.Evidence
	}

	code, body := post("tok-nv", `{"text":"Nghỉ ốm đột xuất thì báo cho ai?","k":3}`)
	if ev := evidence(body); code != http.StatusOK || len(ev) == 0 || len(ev) > 3 || ev[0].Source.DocumentID != "QT-NGHI-PHEP" ||
		!strings.Contains(ev[0].Text, "trưởng nhóm") {
		t.Errorf("vai có quyền: %d %s", code, body)
	}
	if code, body = post("tok-khach", `{"text":"Nghỉ ốm đột xuất thì báo cho ai?"}`); code != http.StatusOK || len(evidence(body)) != 0 {
		t.Errorf("vai không có capability đọc tài liệu: muốn 200 và 0 đoạn, được %d %s", code, body)
	}
	if code, body = post("tok-ql", `{"text":"Nghỉ ốm đột xuất thì báo cho ai?"}`); code != http.StatusOK || len(evidence(body)) != 0 {
		t.Errorf("vai có trong ACL mà không có capability: muốn 0 đoạn (Policy.Holding), được %d %s", code, body)
	}
	if code, _ = post("tok-khac", `{"text":"Nghỉ ốm đột xuất thì báo cho ai?"}`); code != http.StatusForbidden {
		t.Errorf("principal tenant khác: muốn 403, được %d", code)
	}
	for name, tc := range map[string]struct {
		tok, body string
		want      int
	}{
		"thiếu token":        {"", `{"text":"x"}`, http.StatusUnauthorized},
		"trường tenant":      {"tok-nv", `{"text":"x","tenant":"khac"}`, http.StatusBadRequest},
		"k quá trần":         {"tok-nv", `{"text":"x","k":99}`, http.StatusBadRequest},
		"k âm":               {"tok-nv", `{"text":"x","k":-1}`, http.StatusBadRequest},
		"text rỗng":          {"tok-nv", `{"text":"  "}`, http.StatusBadRequest},
		"text quá dài":       {"tok-nv", `{"text":"` + strings.Repeat("a", 2001) + `"}`, http.StatusBadRequest},
		"thừa sau đối tượng": {"tok-nv", `{"text":"x"} {}`, http.StatusBadRequest},
		"sai kiểu nội dung":  {"tok-nv", ``, http.StatusBadRequest},
	} {
		if code, body := post(tc.tok, tc.body); code != tc.want {
			t.Errorf("%s: muốn %d, được %d %s", name, tc.want, code, body)
		}
	}
	tat := *rt
	tat.KnowledgeFallback = ""
	a2 := exampleApp(t, newMemStore(), &tat, repoPath("examples/01-knowledge-base/docs"))
	ts2 := httptest.NewServer(newServer(a2, map[string]contracts.Principal{"tok-nv": user("u-nv", tn, "nhan-vien")}, slog.New(slog.NewTextHandler(io.Discard, nil))).handler())
	t.Cleanup(ts2.Close)
	req, _ := http.NewRequest(http.MethodPost, ts2.URL+"/v1/evidence", strings.NewReader(`{"text":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer tok-nv")
	if res, err := http.DefaultClient.Do(req); err != nil || res.StatusCode != http.StatusNotFound {
		t.Errorf("pack không khai ý định tri thức: muốn 404, được %v %v", res, err)
	}
}
