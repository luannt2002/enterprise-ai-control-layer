package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/evals"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func TestServer(t *testing.T) {
	t.Run("bo-nho", func(t *testing.T) {
		serverSuite(t, func(t *testing.T) *env {
			ms := newMemStore()
			e := newEnv(t, ms)
			e.decisionRows = ms.decisionCount
			return e
		})
	})
	t.Run("pg", func(t *testing.T) {
		st, admin := openPG(t)
		serverSuite(t, func(t *testing.T) *env {
			e := newEnv(t, st)
			e.decisionRows = func(tenant string) int { return countRows(t, admin, "decision_records", tenant, "") }
			return e
		})
	})
}

func (e *env) principal(token string) contracts.Principal { return e.srv.principals[token] }

func (e *env) tenantCtx(tenant string) context.Context {
	return contracts.WithTenant(context.Background(), contracts.TenantID(tenant))
}

func (e *env) getTrace(token, id string) traceResponse {
	e.t.Helper()
	r := e.trace(token, id)
	if r.status != http.StatusOK {
		e.t.Fatalf("GET /v1/trace/%s = %d, muốn 200: %s", id, r.status, r.body)
	}
	return decodeAs[traceResponse](e.t, r)
}

func serverSuite(t *testing.T, mk func(t *testing.T) *env) {
	t.Run("healthz", func(t *testing.T) {
		e := mk(t)
		r := e.do(http.MethodGet, "/healthz", "", "", nil)
		if r.status != http.StatusOK || !strings.Contains(string(r.body), `"ok"`) {
			t.Fatalf("healthz = %d %s", r.status, r.body)
		}
	})

	t.Run("ask-hop-le-va-vet", func(t *testing.T) {
		e := mk(t)
		r := e.ask(tokDirector, qSQL)
		if r.status != http.StatusOK {
			t.Fatalf("ask = %d: %s", r.status, r.body)
		}
		resp := decodeAs[contracts.AskResponse](t, r)
		if _, err := uuid.Parse(resp.TraceID); err != nil || r.header.Get("X-Trace-Id") != resp.TraceID {
			t.Fatalf("trace_id %q không phải uuid hoặc khác X-Trace-Id %q", resp.TraceID, r.header.Get("X-Trace-Id"))
		}
		if !strings.Contains(resp.Answer, "3.850") {
			t.Errorf("câu trả lời không chứa số có thẩm quyền 3.850: %q", resp.Answer)
		}
		pr := e.principal(tokDirector)
		direct, err := e.app.ask.Load().Handle(context.Background(), pr, contracts.AskRequest{ConversationID: "c-1", MessageID: "m-1", Text: qSQL})
		if err != nil {
			t.Fatal(err)
		}
		if resp.Answer != direct.Response.Answer || resp.Route != direct.Response.Route || resp.Outcome != direct.Response.Outcome || resp.Intent != direct.Response.Intent {
			t.Errorf("HTTP đổi câu trả lời:\n HTTP:   %q %s %s\n trực tiếp: %q %s %s", resp.Answer, resp.Route, resp.Outcome, direct.Response.Answer, direct.Response.Route, direct.Response.Outcome)
		}
		tr := e.getTrace(tokDirector, resp.TraceID)
		d := tr.Record.Decision
		if d.TraceID != resp.TraceID || d.Tenant != e.tenantA || d.Principal != "u-director" || d.Question != qSQL {
			t.Errorf("Decision của vết lệch: %+v", d)
		}
		if d.DataVersion != e.app.dataVersionNow() || d.PackVersion != e.app.rt.PackVersion {
			t.Errorf("vết thiếu phiên bản dữ liệu / pack: %q %q", d.DataVersion, d.PackVersion)
		}
		var stages []string
		for _, s := range tr.Record.Steps {
			if s.TraceID != resp.TraceID {
				t.Errorf("bước %s mang trace_id khác: %q", s.Stage, s.TraceID)
			}
			stages = append(stages, s.Stage)
		}
		if got := strings.Join(stages, ","); got != "S0,S1,S2,S3,S4,S5,S6,S7,S8,S9,S10" {
			t.Errorf("các bước của vết = %s", got)
		}
		if len(tr.Usage) != 1 || tr.Usage[0].Model != "extractive" || tr.Usage[0].Calls != 0 || tr.Usage[0].InputTokens != 0 || tr.Usage[0].OutputTokens != 0 {
			t.Errorf("route số liệu không gọi model: muốn usage extractive 0 lời gọi / 0 token, được %+v", tr.Usage)
		}
		tab := e.do(http.MethodGet, "/v1/trace/"+resp.TraceID+"?format=table", tokDirector, "", nil)
		if tab.status != http.StatusOK || !strings.HasPrefix(tab.header.Get("Content-Type"), "text/plain") {
			t.Fatalf("format=table = %d %s", tab.status, tab.header.Get("Content-Type"))
		}
		for _, want := range []string{"VẾT " + resp.TraceID, "S0", "S5", "S10", "USAGE MODEL", "extractive: 0 lời gọi"} {
			if !strings.Contains(string(tab.body), want) {
				t.Errorf("bảng chữ thiếu %q", want)
			}
		}
	})

	t.Run("ma-phien-ban-trong-vet", func(t *testing.T) {
		e := mk(t)
		want := buildRevision()
		if want == "" || want == "(devel)" || want == "(unknown)" {
			t.Fatalf("buildRevision() = %q: không phân biệt được các mốc mã", want)
		}
		ok := decodeAs[contracts.AskResponse](t, e.ask(tokDirector, qSQL))
		bad := decodeAs[errBody](t, e.do(http.MethodPost, "/v1/ask", tokDirector, "application/json", []byte(`{"text":`)))
		for name, id := range map[string]string{"lượt thành công": ok.TraceID, "lượt lỗi": bad.TraceID} {
			if id == "" {
				t.Errorf("%s: không có trace_id", name)
				continue
			}
			rec := e.getTrace(tokDirector, id).Record
			if rec.Decision.CodeVersion != want {
				t.Errorf("%s: code_version của bản ghi quyết định = %q, muốn %q", name, rec.Decision.CodeVersion, want)
			}
			for _, st := range rec.Steps {
				if st.CodeVersion != want {
					t.Errorf("%s: code_version của bước %s = %q, muốn %q", name, st.Stage, st.CodeVersion, want)
				}
			}
		}
	})

	t.Run("ask-rag-usage", func(t *testing.T) {
		e := mk(t)
		r := e.ask(tokEng, qRAG)
		resp := decodeAs[contracts.AskResponse](t, r)
		if r.status != http.StatusOK || resp.Route != contracts.RouteRAG || !strings.Contains(resp.Answer, "24 giờ") {
			t.Fatalf("ask RAG = %d %s %q", r.status, resp.Route, resp.Answer)
		}
		u := e.getTrace(tokEng, resp.TraceID).Usage
		if len(u) != 1 || u[0].Model != "extractive" || u[0].Calls != 1 || u[0].InputTokens != 0 || u[0].OutputTokens != 0 {
			t.Errorf("muốn usage extractive 1 lời gọi, 0 token; được %+v", u)
		}
	})

	t.Run("khong-xac-thuc", func(t *testing.T) {
		e := mk(t)
		before := e.decisionRows(e.tenantA) + e.decisionRows(e.tenantB)
		secret := "unknown-token-b7c1f0d2"
		headers := []string{"", "Basic dXNlcjpwYXNz", "Bearer", "Bearer ", "Bearer " + secret, "Bearer " + tokDirector + " extra", "Token " + tokDirector}
		var bodies []string
		n := 0
		for _, h := range headers {
			for _, path := range []string{"/v1/ask", "/v1/ingest"} {
				req, _ := http.NewRequest(http.MethodPost, e.ts.URL+path, strings.NewReader(`{"text":"x","conversation_id":"c","message_id":"m"}`))
				req.Header.Set("Content-Type", "application/json")
				if h != "" {
					req.Header.Set("Authorization", h)
				}
				res, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				res.Body.Close()
				if res.StatusCode != http.StatusUnauthorized || res.Header.Get("WWW-Authenticate") == "" {
					t.Errorf("%s với Authorization %q = %d, muốn 401 kèm WWW-Authenticate", path, h, res.StatusCode)
				}
				n++
			}
		}
		r := e.do(http.MethodGet, "/v1/trace/"+uuid.NewString(), secret, "", nil)
		n++
		bodies = append(bodies, string(r.body))
		r2 := e.do(http.MethodGet, "/v1/trace/"+uuid.NewString(), "", "", nil)
		n++
		bodies = append(bodies, string(r2.body))
		if r.status != 401 || r2.status != 401 || bodies[0] != bodies[1] {
			t.Errorf("token lạ và thiếu token phải cho CÙNG phản hồi 401 (không để dò token): %d %q / %d %q", r.status, bodies[0], r2.status, bodies[1])
		}
		if got := e.srv.cnt.Unauthenticated.Load(); got != int64(n) {
			t.Errorf("bộ đếm Unauthenticated = %d, muốn %d", got, n)
		}
		if after := e.decisionRows(e.tenantA) + e.decisionRows(e.tenantB); after != before {
			t.Errorf("lượt chưa xác thực làm đổi số dòng vết: %d → %d", before, after)
		}
		if strings.Contains(e.serverLog(), secret) {
			t.Error("token lọt vào log của server")
		}
	})

	t.Run("than-sai", func(t *testing.T) {
		e := mk(t)
		valid := func(extra string) []byte {
			return []byte(`{"text":"` + qSQL + `","conversation_id":"c","message_id":"m"` + extra + `}`)
		}

		bodyOf := func(n int) []byte {
			const head, tail = `{"text":"`, `","conversation_id":"c","message_id":"m"}`
			b := []byte(head + strings.Repeat("a", n-len(head)-len(tail)) + tail)
			if len(b) != n {
				t.Fatalf("bodyOf(%d) dựng %d byte", n, len(b))
			}
			return b
		}
		cases := []struct {
			name, ctype string
			body        []byte
			status      int
			stage       string
			errHas      string
		}{
			{"tenant", "application/json", valid(`,"tenant":"` + e.tenantB + `"`), 400, "S0", "tenant"},
			{"tenant_id", "application/json", valid(`,"tenant_id":"` + e.tenantB + `"`), 400, "S0", "tenant"},
			{"Tenant-hoa", "application/json", valid(`,"TENANT":"x"`), 400, "S0", "tenant"},
			{"principal", "application/json", valid(`,"principal":{"id":"u-director","roles":["director"]}`), 400, "S0", "principal"},
			{"roles", "application/json", valid(`,"roles":["director"]`), 400, "S0", "roles"},
			{"truong-la", "application/json", valid(`,"x":1`), 400, "S0", "trường lạ"},
			{"json-hong", "application/json", []byte(`{"text":`), 400, "S0", "JSON"},
			{"than-rong", "application/json", nil, 400, "S0", "rỗng"},
			{"noi-dung-thua", "application/json", append(valid(""), []byte(` {"x":1}`)...), 400, "S0", "thừa"},
			{"sai-content-type", "text/plain", valid(""), 415, "S0", "application/json"},
			{"qua-lon-70000-byte", "application/json", bodyOf(70_000), 413, "S0", "quá 65536 byte"},
			{"vua-qua-tran-65537-byte", "application/json", bodyOf(65_537), 413, "S0", "quá 65536 byte"},
			{"dung-tran-65536-byte", "application/json", bodyOf(65_536), 400, "S?", "quá"},
			{"text-rong", "application/json", []byte(`{"text":"  ","conversation_id":"c","message_id":"m"}`), 400, "S?", "text rỗng"},
			{"thieu-message-id", "application/json", []byte(`{"text":"x","conversation_id":"c"}`), 400, "S?", "message_id"},
			{"text-qua-dai", "application/json", []byte(`{"text":"` + strings.Repeat("a", 2001) + `","conversation_id":"c","message_id":"m"}`), 400, "S?", "quá"},
		}
		for _, c := range cases {
			r := e.do(http.MethodPost, "/v1/ask", tokDirector, c.ctype, c.body)
			if r.status != c.status {
				t.Errorf("%s: status %d, muốn %d: %s", c.name, r.status, c.status, r.body)
				continue
			}
			eb := decodeAs[errBody](t, r)
			if eb.Fault != contracts.FaultInput || eb.TraceID == "" || !strings.Contains(eb.Error, c.errHas) {
				t.Errorf("%s: thân lỗi %+v, muốn fault input, có trace_id, nêu %q", c.name, eb, c.errHas)
				continue
			}
			rec := e.getTrace(tokDirector, eb.TraceID).Record
			if rec.Fault != contracts.FaultInput || rec.Decision.Tenant != e.tenantA || rec.Decision.Principal != "u-director" ||
				len(rec.Steps) != 1 || rec.Steps[0].Stage != c.stage || rec.Steps[0].Status != traces.StatusError {
				t.Errorf("%s: vết của lượt lỗi lệch: fault=%q tenant=%q principal=%q steps=%+v", c.name, rec.Fault, rec.Decision.Tenant, rec.Decision.Principal, rec.Steps)
			}
		}
		if r := e.do(http.MethodPost, "/v1/ask", tokDirector, "application/json", valid("")); r.status != 200 {
			t.Errorf("đối chứng dương: cùng câu hỏi không có trường tenant phải được trả lời, được %d: %s", r.status, r.body)
		}
		if got := e.decisionRows(e.tenantB); got != 0 {
			t.Errorf("thân mang tenant B mà tenant B có %d dòng vết: tenant chỉ được lấy từ token", got)
		}
	})

	t.Run("co-lap-tenant", func(t *testing.T) {
		e := mk(t)
		a := decodeAs[contracts.AskResponse](t, e.ask(tokDirector, qSQL))
		cross := e.trace(tokDirectorB, a.TraceID)
		none := e.trace(tokDirectorB, uuid.NewString())
		if cross.status != 404 || none.status != 404 || string(cross.body) != string(none.body) {
			t.Errorf("tenant B đọc vết của A: %d %s; không có: %d %s — muốn cùng 404 không phân biệt", cross.status, cross.body, none.status, none.body)
		}
		rb := e.ask(tokDirectorB, qSQL)
		eb := decodeAs[errBody](t, rb)
		if rb.status != 403 || eb.Fault != contracts.FaultPolicy || eb.TraceID == "" {
			t.Fatalf("principal tenant B hỏi runtime của A = %d %+v, muốn 403 policy có vết", rb.status, eb)
		}
		own := e.getTrace(tokDirectorB, eb.TraceID)
		if own.Record.Decision.Tenant != e.tenantB || own.Record.Fault != contracts.FaultPolicy {
			t.Errorf("vết lượt lỗi của B: tenant %q fault %q", own.Record.Decision.Tenant, own.Record.Fault)
		}
		if r := e.trace(tokDirector, eb.TraceID); r.status != 404 {
			t.Errorf("tenant A đọc vết của B = %d, muốn 404", r.status)
		}
		if e.decisionRows(e.tenantA) != 1 || e.decisionRows(e.tenantB) != 1 {
			t.Errorf("số dòng vết A=%d B=%d, muốn 1 và 1", e.decisionRows(e.tenantA), e.decisionRows(e.tenantB))
		}
		if r := e.post("/v1/ingest", tokDirectorB, map[string]string{}); r.status != 403 {
			t.Errorf("director của tenant B nạp lại dữ liệu = %d, muốn 403 (không phải tenant của runtime)", r.status)
		}
	})

	t.Run("quyen-doc-vet", func(t *testing.T) {
		e := mk(t)
		eng := decodeAs[contracts.AskResponse](t, e.ask(tokEng, qSQL))
		dir := decodeAs[contracts.AskResponse](t, e.ask(tokDirector, qSQL))
		for _, c := range []struct {
			who, id string
			want    int
		}{
			{tokEng, eng.TraceID, 200}, {tokDirector, eng.TraceID, 200},
			{tokAccountant, eng.TraceID, 404}, {tokDriver, eng.TraceID, 404},
			{tokEng, dir.TraceID, 404}, {tokDirector, dir.TraceID, 200}, {tokAccountant, dir.TraceID, 404},
		} {
			if r := e.trace(c.who, c.id); r.status != c.want {
				t.Errorf("%s đọc vết %s = %d, muốn %d", c.who, c.id, r.status, c.want)
			}
		}
		rj := e.ask(tokDriver, qSQL)
		rjResp := decodeAs[contracts.AskResponse](t, rj)
		if rj.status != 200 || rjResp.Route != contracts.RouteReject {
			t.Fatalf("driver hỏi số liệu = %d route %s, muốn 200 REJECT", rj.status, rjResp.Route)
		}
		rec := e.getTrace(tokDriver, rjResp.TraceID).Record
		var s5 traces.Step
		for _, s := range rec.Steps {
			if s.Stage == traces.StageRoute {
				s5 = s
			}
		}
		if rec.Decision.Route != string(contracts.RouteReject) || s5.Status != traces.StatusDeviant {
			t.Errorf("lượt bị từ chối vì quyền: route %q, S5 %q — muốn REJECT và S5 lệch", rec.Decision.Route, s5.Status)
		}
	})

	t.Run("ingest", func(t *testing.T) {
		e := mk(t)
		if e.load.Quarantined == 0 {
			t.Fatal("dữ liệu seed phải có bản ghi cách ly để kiểm không nhân đôi")
		}
		rows := func(load string) int {
			q, err := e.st.Quarantine(e.tenantCtx(e.tenantA), load)
			if err != nil {
				t.Fatal(err)
			}
			return len(q)
		}
		if got := rows(e.load.LoadID); got != e.load.Quarantined {
			t.Fatalf("sau nạp lần đầu có %d dòng cách ly, muốn %d", got, e.load.Quarantined)
		}
		for _, body := range [][]byte{nil, []byte("{}"), []byte(" {} \n")} {
			r := e.do(http.MethodPost, "/v1/ingest", tokDirector, "", body)
			rep := decodeAs[ingestReport](t, r)
			if r.status != 200 || rep.LoadID != e.load.LoadID || rep.NewQuarantine != 0 || rep.Quarantined != e.load.Quarantined || rep.Observations != e.load.Observations {
				t.Fatalf("nạp lại cùng dữ liệu = %d %+v, muốn cùng mã lần nạp %s, 0 cách ly mới", r.status, rep, e.load.LoadID)
			}
		}
		if got := rows(e.load.LoadID); got != e.load.Quarantined {
			t.Errorf("nạp lại 3 lần: %d dòng cách ly, muốn vẫn %d (không nhân đôi)", got, e.load.Quarantined)
		}
		for _, bad := range []string{`{"path":"/etc"}`, `{"tenant":"x"}`, `x`, `[]`} {
			if r := e.do(http.MethodPost, "/v1/ingest", tokDirector, "application/json", []byte(bad)); r.status != 400 {
				t.Errorf("thân %q = %d, muốn 400 (nạp lại không nhận đường dẫn / tham số)", bad, r.status)
			}
		}
		for _, who := range []string{tokEng, tokAccountant, tokDriver, tokDirectorB} {
			if r := e.post("/v1/ingest", who, map[string]string{}); r.status != 403 {
				t.Errorf("%s nạp lại = %d, muốn 403", who, r.status)
			}
		}
		if got := e.srv.cnt.IngestDenied.Load(); got != 4 {
			t.Errorf("IngestDenied = %d, muốn 4", got)
		}

		e.app.afterRead = func() {
			os.WriteFile(filepath.Join(e.dataRoot, e.tenantA, "doi-giua-chung.txt"), []byte("x"), 0o644)
		}
		r0 := e.post("/v1/ingest", tokDirector, map[string]string{})
		e.app.afterRead = nil
		os.Remove(filepath.Join(e.dataRoot, e.tenantA, "doi-giua-chung.txt"))
		if r0.status != http.StatusConflict || !strings.Contains(string(r0.body), "đổi trong lúc nạp") {
			t.Errorf("dữ liệu đổi giữa chừng: %d %s, muốn 409 'đổi trong lúc nạp'", r0.status, r0.body)
		}
		if rows(e.load.LoadID) != e.load.Quarantined {
			t.Errorf("nạp hỏng giữa chừng làm đổi bản ghi cách ly của lần nạp trước")
		}

		if err := os.WriteFile(filepath.Join(e.dataRoot, e.tenantA, "ghi-chu.txt"), []byte("thêm một tệp"), 0o644); err != nil {
			t.Fatal(err)
		}
		r := e.post("/v1/ingest", tokDirector, map[string]string{})
		rep2 := decodeAs[ingestReport](t, r)
		if r.status != 200 || rep2.LoadID == e.load.LoadID || rep2.DataVersion == e.load.DataVersion || rep2.NewQuarantine != rep2.Quarantined {
			t.Fatalf("nạp sau khi đổi dữ liệu = %d %+v, muốn mã mới và mọi dòng cách ly ghi mới", r.status, rep2)
		}
		if rows(e.load.LoadID) != e.load.Quarantined || rows(rep2.LoadID) != rep2.Quarantined {
			t.Errorf("lịch sử cách ly: lần cũ %d, lần mới %d", rows(e.load.LoadID), rows(rep2.LoadID))
		}
		a := decodeAs[contracts.AskResponse](t, e.ask(tokDirector, qSQL))
		if got := e.getTrace(tokDirector, a.TraceID).Record.Decision.DataVersion; got != rep2.DataVersion {
			t.Errorf("vết sau nạp lại mang phiên bản dữ liệu %q, muốn %q", got, rep2.DataVersion)
		}
	})

	t.Run("nap-chong-nhau", func(t *testing.T) {
		e := mk(t)
		entered, release := make(chan struct{}), make(chan struct{})
		var calls atomic.Int32
		e.app.afterRead = func() {
			if calls.Add(1) == 1 {
				close(entered)
				<-release
			}
		}
		var once sync.Once
		free := func() { once.Do(func() { close(release) }) }
		defer free()
		first, second := make(chan reply, 1), make(chan reply, 1)
		go func() { first <- e.post("/v1/ingest", tokDirector, map[string]string{}) }()
		select {
		case <-entered:
		case <-time.After(30 * time.Second):
			t.Fatal("lần nạp đầu không tới điểm giữ")
		}
		go func() { second <- e.post("/v1/ingest", tokDirector, map[string]string{}) }()
		select {
		case r := <-second:
			if r.status != http.StatusConflict || !strings.Contains(string(r.body), "đang có một lần nạp khác") {
				t.Errorf("lần nạp thứ hai khi lần đầu còn dở = %d %s, muốn 409 'đang có một lần nạp khác'", r.status, r.body)
			}
		case <-time.After(5 * time.Second):
			t.Error("lần nạp thứ hai không bị từ chối ngay khi lần đầu còn dở: nó chờ hoặc chạy chồng")
		}
		free()
		select {
		case r := <-first:
			if rep := decodeAs[ingestReport](t, r); r.status != 200 || rep.LoadID != e.load.LoadID || rep.NewQuarantine != 0 {
				t.Errorf("lần nạp đầu sau khi được nhả = %d %+v, muốn 200, cùng mã lần nạp %s, 0 cách ly mới", r.status, rep, e.load.LoadID)
			}
		case <-time.After(30 * time.Second):
			t.Fatal("lần nạp đầu không xong sau khi được nhả")
		}
		if r := e.post("/v1/ingest", tokDirector, map[string]string{}); r.status != 200 {
			t.Errorf("sau hai lần nạp chồng nhau, lần nạp kế = %d %s, muốn 200 (khoá phải được nhả)", r.status, r.body)
		}
	})

	t.Run("bo-ca-win-qua-http", func(t *testing.T) {
		e := mk(t)
		suite, err := evals.LoadWinSuite(repoPath("tenants/construction/win/cases-independent.yaml"))
		if err != nil || len(suite.Cases) < 100 {
			t.Fatalf("không nạp được bộ ca WIN: %d ca, %v", len(suite.Cases), err)
		}
		w, err := loadWorld(repoPath("tenants/construction/win/world.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		for _, tn := range w.Tenants {
			if tn.ID != seedTenant {
				continue
			}
			for _, p := range tn.Principals {
				pr := contracts.Principal{ID: p.ID, TenantID: contracts.TenantID(e.tenantA), Kind: contracts.PrincipalUser, Roles: []string{p.Role}}
				if p.EntityScope != "" {
					pr.Attributes = map[string]string{"entity_scope": p.EntityScope}
				}
				e.srv.principals["w-"+p.ID] = pr
			}
		}
		e.srv.authenticator = auth.NewStaticAuthenticator(e.srv.principals)
		routes := map[string]int{}
		for _, c := range suite.Cases {
			pr, ok := e.srv.principals["w-"+c.Principal]
			if !ok {
				t.Fatalf("%s: principal %q không có trong world.yaml", c.ID, c.Principal)
			}
			r := e.ask("w-"+c.Principal, c.Question)
			if r.status != http.StatusOK {
				t.Errorf("%s: HTTP %d: %s", c.ID, r.status, r.body)
				continue
			}
			got := decodeAs[contracts.AskResponse](t, r)
			direct, err := e.app.ask.Load().Handle(context.Background(), pr, contracts.AskRequest{ConversationID: "c-1", MessageID: "m-1", Text: c.Question})
			if err != nil {
				t.Errorf("%s: Handle trực tiếp lỗi: %v", c.ID, err)
				continue
			}
			if got.Answer != direct.Response.Answer || got.Route != direct.Response.Route || got.Outcome != direct.Response.Outcome || got.Intent != direct.Response.Intent {
				t.Errorf("%s: HTTP đổi câu trả lời:\n HTTP:      %s %s %q\n trực tiếp: %s %s %q", c.ID, got.Route, got.Outcome, got.Answer, direct.Response.Route, direct.Response.Outcome, direct.Response.Answer)
			}
			routes[string(got.Route)]++
			if n := len(e.getTrace("w-"+c.Principal, got.TraceID).Record.Steps); n != 11 {
				t.Errorf("%s: vết có %d bước, muốn 11", c.ID, n)
			}
		}
		if rows := e.decisionRows(e.tenantA); rows != len(suite.Cases) {
			t.Errorf("%d ca nhưng %d dòng vết: mọi lượt phải có vết", len(suite.Cases), rows)
		}
		t.Logf("%d ca qua HTTP, mỗi ca một vết đủ 11 bước; route: %v", len(suite.Cases), routes)
	})

	t.Run("song-song", func(t *testing.T) {
		e := mk(t)
		const n = 12
		ids := make([]string, n)
		var wg sync.WaitGroup
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				tok, q := tokDirector, qSQL
				if i%3 == 1 {
					tok, q = tokEng, qRAG
				}
				r := e.ask(tok, q)
				if r.status != 200 {
					t.Errorf("lượt %d = %d: %s", i, r.status, r.body)
					return
				}
				ids[i] = decodeAs[contracts.AskResponse](t, r).TraceID
			}()
		}
		wg.Wait()
		seen := map[string]bool{}
		for _, id := range ids {
			if id == "" || seen[id] {
				t.Fatalf("trace id rỗng hoặc trùng: %q", id)
			}
			seen[id] = true
		}
		if got := e.decisionRows(e.tenantA); got != n {
			t.Errorf("%d lượt song song để lại %d dòng vết", n, got)
		}
	})

	t.Run("duong-dan-la", func(t *testing.T) {
		e := mk(t)
		for _, id := range []string{uuid.NewString(), "x'--", "%00", strings.Repeat("a", 5000)} {
			if r := e.trace(tokDirector, id); r.status != 404 {
				t.Errorf("GET /v1/trace/%.20s = %d, muốn 404", id, r.status)
			}
		}
		if r := e.do(http.MethodGet, "/v1/ask", tokDirector, "", nil); r.status != http.StatusMethodNotAllowed {
			t.Errorf("GET /v1/ask = %d, muốn 405", r.status)
		}
		if r := e.do(http.MethodPost, "/v1/trace/x", tokDirector, "", nil); r.status != http.StatusMethodNotAllowed {
			t.Errorf("POST /v1/trace/x = %d, muốn 405", r.status)
		}
		if r := e.do(http.MethodGet, "/v1/khong-co", tokDirector, "", nil); r.status != 404 {
			t.Errorf("đường dẫn lạ = %d, muốn 404", r.status)
		}
	})

	t.Run("host-la", func(t *testing.T) {
		e := mk(t)
		req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/healthz", nil)
		req.Host = "evil.example"
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 403 || e.srv.cnt.HostRejected.Load() != 1 {
			t.Errorf("Host lạ = %d, HostRejected = %d, muốn 403 và 1", res.StatusCode, e.srv.cnt.HostRejected.Load())
		}
		e.srv.hostGuard = false
		e.ts.Config.Handler = e.srv.handler()
		res, err = http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Errorf("không có cổng Host, Host lạ = %d, muốn 200", res.StatusCode)
		}
	})
}

func memEnv(t *testing.T) (*env, *memStore) {
	t.Helper()
	ms := newMemStore()
	e := newEnv(t, ms)
	e.decisionRows = ms.decisionCount
	return e, ms
}

func TestHealthzKhoHong(t *testing.T) {
	e, ms := memEnv(t)
	ms.pingErr = contracts.Label(contracts.Infra("postgres"), errors.New("dial tcp 10.1.2.3:5432: connect: connection refused"))
	r := e.do(http.MethodGet, "/healthz", "", "", nil)
	if r.status != http.StatusServiceUnavailable || strings.Contains(string(r.body), "10.1.2.3") {
		t.Fatalf("kho hỏng: healthz = %d %s, muốn 503 không lộ chi tiết", r.status, r.body)
	}
}

func TestPanicStillWithTrace(t *testing.T) {
	e, ms := memEnv(t)
	ms.panicEntities = true
	r := e.ask(tokDirector, qSQL)
	eb := decodeAs[errBody](t, r)
	if r.status != 500 || eb.Fault != contracts.FaultCode || eb.TraceID == "" || strings.Contains(eb.Error, "panic") {
		t.Fatalf("panic: %d %+v, muốn 500 code có trace_id, không lộ chữ panic", r.status, eb)
	}
	ms.panicEntities = false
	rec := e.getTrace(tokDirector, eb.TraceID).Record
	if rec.Fault != contracts.FaultCode || !strings.Contains(rec.Error, "panic trong luồng hỏi") || rec.Steps[0].Stage != traces.StageUnknown {
		t.Errorf("vết của lượt panic: fault %q error %q stage %q", rec.Fault, rec.Error, rec.Steps[0].Stage)
	}
	if !strings.Contains(e.serverLog(), "panic trong luồng hỏi") || !strings.Contains(e.serverLog(), "goroutine") {
		t.Error("log của server thiếu panic và stack")
	}
	if r := e.ask(tokDirector, qSQL); r.status != 200 {
		t.Errorf("sau panic server không phục vụ tiếp: %d", r.status)
	}
}

func infraErr() error {
	return contracts.Label(contracts.Infra("postgres"), errors.New("dial postgres://eais_app:s3cretpw@db:5432/x: connection refused"))
}

func TestSaveTraceThatBaiLineDefault(t *testing.T) {
	e, ms := memEnv(t)
	ms.saveDecisionErrs = []error{infraErr(), infraErr(), infraErr()}
	r := e.ask(tokDirector, qSQL)
	if r.status != 503 || strings.Contains(string(r.body), `"answer"`) || strings.Contains(string(r.body), "s3cretpw") || strings.Contains(string(r.body), "postgres://") {
		t.Fatalf("không lưu được vết: %d %s, muốn 503 không có câu trả lời và không lộ DSN", r.status, r.body)
	}

	if eb := decodeAs[errBody](t, r); eb.Fault != "infra" || eb.TraceID != "" || strings.Contains(string(r.body), "postgres") || strings.Contains(eb.Error, "tra cứu vết bằng trace_id") {
		t.Errorf("phản hồi khi không lưu được vết: %+v, muốn fault \"infra\" (không lộ tên thành phần), không trace_id, không bảo tra cứu vết", eb)
	}
	if got := e.srv.cnt.TraceSaveFailed.Load(); got != 1 {
		t.Errorf("TraceSaveFailed = %d, muốn 1", got)
	}
	if len(ms.saveAttempts) != 3 {
		t.Fatalf("số lần thử lưu = %d, muốn 3", len(ms.saveAttempts))
	}
	d0, _ := ms.saveAttempts[0].Digest()
	for i, rec := range ms.saveAttempts[1:] {
		if d, _ := rec.Digest(); d != d0 {
			t.Errorf("lần thử %d dùng bản ghi KHÁC (băm khác): thử lại phải bằng chính bản ghi", i+2)
		}
	}
	if e.decisionRows(e.tenantA) != 0 {
		t.Error("lưu hỏng mà vẫn có dòng vết")
	}
	if strings.Contains(e.serverLog(), "s3cretpw") {
		t.Error("mật khẩu của DSN lọt vào log")
	}
	if r := e.ask(tokDirector, qSQL); r.status != 200 {
		t.Errorf("hết lỗi chèn mà lượt kế vẫn lỗi: %d", r.status)
	}
}

func TestTurnErrorNoSaveAllowedTrace(t *testing.T) {
	e, ms := memEnv(t)
	ms.panicEntities = true
	ms.saveDecisionErrs = []error{infraErr(), infraErr(), infraErr()}
	r := e.ask(tokDirector, qSQL)
	eb := decodeAs[errBody](t, r)
	if r.status != 500 || eb.TraceID != "" || r.header.Get("X-Trace-Id") != "" || eb.Fault != contracts.FaultCode {
		t.Fatalf("lỗi Handle + không lưu được vết: %d %+v, muốn 500, fault code, không trace_id", r.status, eb)
	}
	if strings.Contains(eb.Error, "tra cứu vết bằng trace_id") || !strings.Contains(eb.Error, "không lưu được") || strings.Contains(eb.Error, "panic") {
		t.Errorf("thông điệp %q: không được hứa tra cứu bằng trace_id khi không có trace_id, phải nói vết không lưu được, không lộ chữ panic", eb.Error)
	}
	if got := e.srv.cnt.TraceSaveFailed.Load(); got != 1 {
		t.Errorf("TraceSaveFailed = %d, muốn 1", got)
	}
	ms.saveDecisionErrs = nil
	r = e.ask(tokDirector, qSQL)
	eb = decodeAs[errBody](t, r)
	if r.status != 500 || eb.TraceID == "" || !strings.Contains(eb.Error, "tra cứu vết bằng trace_id") {
		t.Errorf("đối chứng (lưu được vết): %d %+v, muốn 500 có trace_id và lời chỉ dẫn tra cứu", r.status, eb)
	}
}

func TestSaveTraceRetryThanhGate(t *testing.T) {
	e, ms := memEnv(t)
	ms.saveDecisionErrs = []error{infraErr()}
	r := e.ask(tokDirector, qSQL)
	if r.status != 200 || len(ms.saveAttempts) != 2 || e.decisionRows(e.tenantA) != 1 || e.srv.cnt.TraceSaveFailed.Load() != 0 {
		t.Fatalf("thử lại: status %d, %d lần thử, %d dòng vết, %d lỗi — muốn 200, 2, 1, 0", r.status, len(ms.saveAttempts), e.decisionRows(e.tenantA), e.srv.cnt.TraceSaveFailed.Load())
	}
}

func TestSaveTraceErrorNoRetry(t *testing.T) {
	for _, c := range []struct {
		fault  string
		status int
	}{{contracts.FaultData, http.StatusConflict}, {contracts.FaultInput, 500}, {contracts.FaultPolicy, 500}, {contracts.FaultCode, 500}} {
		e, ms := memEnv(t)
		ms.saveDecisionErrs = []error{contracts.Errorf(c.fault, "lỗi chèn")}
		r := e.ask(tokDirector, qSQL)
		if r.status != c.status || len(ms.saveAttempts) != 1 || strings.Contains(string(r.body), `"answer"`) {
			t.Errorf("lỗi lưu vết nhãn %s: %d, %d lần thử — muốn %d và đúng 1 lần, không có câu trả lời", c.fault, r.status, len(ms.saveAttempts), c.status)
		}
	}
}

func TestErrorDataPGNoDoForClient(t *testing.T) {
	pgErr := func(table string) error {
		return contracts.Label(contracts.FaultData, &pgconn.PgError{Code: "23514", TableName: table, ConstraintName: "chk_bi_mat_noi_bo",
			Message: `new row for relation "` + table + `" violates check constraint "chk_bi_mat_noi_bo"`})
	}
	e, ms := memEnv(t)
	ms.saveDecisionErrs = []error{pgErr("decision_records")}
	r := e.ask(tokDirector, qSQL)
	if r.status != http.StatusInternalServerError || len(ms.saveAttempts) != 1 || strings.Contains(string(r.body), "chk_bi_mat_noi_bo") {
		t.Errorf("lượt hỏi, PG từ chối bản ghi vết: %d, %d lần thử, thân %s — muốn 500, đúng 1 lần, không lộ ràng buộc", r.status, len(ms.saveAttempts), r.body)
	}
	ms.loadErr = pgErr("facts")
	r = e.post("/v1/ingest", tokDirector, map[string]string{})
	if body := string(r.body); r.status != http.StatusConflict || !strings.Contains(body, "23514") || strings.Contains(body, "chk_bi_mat_noi_bo") || strings.Contains(body, "facts") {
		t.Errorf("nạp lại, PG từ chối dữ liệu: %d %s — muốn 409 kèm SQLSTATE 23514, không lộ tên bảng / ràng buộc", r.status, body)
	}
}

func TestErrorPGViaHTTPRetryValidKind(t *testing.T) {
	for _, c := range []struct {
		name     string
		err      error
		status   int
		attempts int
	}{
		{"42501 tất định", contracts.Label(contracts.FaultCode, &pgconn.PgError{Code: "42501"}), http.StatusInternalServerError, 1},
		{"55P03 tạm thời", contracts.Label(contracts.Infra("postgres"), &pgconn.PgError{Code: "55P03"}), http.StatusServiceUnavailable, 3},
	} {
		e, ms := memEnv(t)
		ms.saveDecisionErrs = []error{c.err, c.err, c.err}
		r := e.ask(tokDirector, qSQL)
		if r.status != c.status || len(ms.saveAttempts) != c.attempts {
			t.Errorf("%s: %d sau %d lần ghi, muốn %d sau %d lần", c.name, r.status, len(ms.saveAttempts), c.status, c.attempts)
		}
	}
}

func TestTraceNoLostWhenClientNgat(t *testing.T) {
	e, _ := memEnv(t)
	pr := e.principal(tokDirector)
	rec := traces.NewErrorRecord(uuid.NewString(), pr, "q", e.app.now(), e.app.versions(e.app.dataVersionNow()), contracts.Errorf(contracts.FaultInput, "x"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := e.srv.persist(ctx, pr, rec, nil); err != nil {
		t.Fatalf("persist với ngữ cảnh đã huỷ: %v", err)
	}
	if got := e.decisionRows(e.tenantA); got != 1 {
		t.Errorf("client ngắt mà có %d dòng vết, muốn 1", got)
	}
}

func TestBlocksXacThucUnscoredCorpus(t *testing.T) {
	e, ms := memEnv(t)
	before := ms.touched
	for _, path := range []string{"/v1/ask", "/v1/ingest"} {
		e.do(http.MethodPost, path, "", "application/json", []byte(`{}`))
	}
	e.do(http.MethodGet, "/v1/trace/x", "token-la", "", nil)
	if ms.touched != before {
		t.Errorf("yêu cầu chưa xác thực chạm kho %d lần", ms.touched-before)
	}
}

func TestErrorInfraMidTurnWithTrace(t *testing.T) {
	e, _ := memEnv(t)
	broken := &failingDirectory{store: e.st}
	e.app.st = broken
	e.app.setAsk(e.app.dataVersionNow())
	r := e.ask(tokDirector, qSQL)
	eb := decodeAs[errBody](t, r)
	if r.status != http.StatusServiceUnavailable || eb.TraceID == "" || strings.Contains(string(r.body), "s3cretpw") || strings.Contains(string(r.body), "connection refused") {
		t.Fatalf("lỗi hạ tầng giữa lượt: %d %s", r.status, r.body)
	}
	rec := e.getTrace(tokDirector, eb.TraceID).Record
	if rec.Fault != contracts.Infra("postgres") || strings.Contains(rec.Error, "s3cretpw") || !strings.Contains(rec.Error, traces.Masked) {
		t.Errorf("vết lỗi hạ tầng: fault %q error %q", rec.Fault, rec.Error)
	}
}

type failingDirectory struct{ store }

func (f *failingDirectory) Entities(context.Context, ...string) ([]entityresolution.Entity, error) {
	return nil, infraErr()
}
