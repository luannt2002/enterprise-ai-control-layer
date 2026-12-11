package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func TestFlowLogConfigFailClosedInProd(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}

	prodBad := LoadFlowLogConfig(ModeProd, env(map[string]string{
		"EAIS_ENV":          "prod",
		"EAIS_DEV_FLOW_LOG": "true",
	}))
	if err := prodBad.Validate(); err == nil {
		t.Fatal("prod mode with EAIS_DEV_FLOW_LOG=true must fail Validate()")
	}

	badMode := LoadFlowLogConfig(ModeDev, env(map[string]string{"EAIS_ENV": "staging"}))
	if err := badMode.Validate(); err == nil {
		t.Fatal("invalid EAIS_ENV mode must fail Validate()")
	}

	prodOK := LoadFlowLogConfig(ModeProd, env(nil))
	if err := prodOK.Validate(); err != nil || prodOK.DevFlowLog {
		t.Fatalf("default prod config invalid: %+v err=%v", prodOK, err)
	}
	if prodOK.NewLogger(&bytes.Buffer{}).Enabled() {
		t.Fatal("prod config must produce disabled NoopFlowLogger")
	}

	devOK := LoadFlowLogConfig(ModeDev, env(nil))
	if err := devOK.Validate(); err != nil || !devOK.DevFlowLog {
		t.Fatalf("default dev config invalid: %+v err=%v", devOK, err)
	}
	if !devOK.NewLogger(&bytes.Buffer{}).Enabled() {
		t.Fatal("dev config must produce enabled DevFlowLogger")
	}
}

func TestFlowLogProdSilenceParityAndDevFullTrace(t *testing.T) {
	rt, err := tenant.Load("../../examples/01-knowledge-base/pack")
	if err != nil {
		t.Fatalf("tenant.Load: %v", err)
	}
	pr := contracts.Principal{
		ID:       "u-staff",
		Kind:     contracts.PrincipalUser,
		TenantID: contracts.TenantID(rt.Meta.Tenant),
		Roles:    []string{"staff"},
	}
	ask := &pipeline.Ask{RT: rt}
	req := contracts.AskRequest{Text: "chính sách nghỉ phép", ConversationID: "conv-dev-1", MessageID: "TRACE-DEV-1"}

	var prodBuf bytes.Buffer
	prodLog := (FlowLogConfig{Mode: ModeProd, DevFlowLog: false}).NewLogger(&prodBuf)
	prodCtx := traces.WithTraceID(traces.WithFlowLogger(context.Background(), prodLog), "TRACE-PROD-1")
	prodOut, err := ask.Handle(prodCtx, pr, req)
	if err != nil {
		t.Fatalf("prod ask.Handle: %v", err)
	}
	if prodBuf.Len() != 0 {
		t.Fatalf("prod mode must emit 0 flow log bytes, got:\n%s", prodBuf.String())
	}

	var devBuf bytes.Buffer
	devLog := (FlowLogConfig{Mode: ModeDev, DevFlowLog: true}).NewLogger(&devBuf)
	devCtx := traces.WithTraceID(traces.WithFlowLogger(context.Background(), devLog), "TRACE-DEV-1")
	devOut, err := ask.Handle(devCtx, pr, req)
	if err != nil {
		t.Fatalf("dev ask.Handle: %v", err)
	}

	if prodOut.Response.Outcome != devOut.Response.Outcome || prodOut.Response.Answer != devOut.Response.Answer {
		t.Fatalf("dev/prod parity broken: prod=(%s,%q) dev=(%s,%q)",
			prodOut.Response.Outcome, prodOut.Response.Answer, devOut.Response.Outcome, devOut.Response.Answer)
	}

	srv := &server{
		log:           slog.New(slog.NewTextHandler(io.Discard, nil)),
		authenticator: auth.NewStaticAuthenticator(map[string]contracts.Principal{"secret-bearer-token-999999": pr}),
		flowLog:       devLog,
	}
	h := srv.logged(srv.authed(func(w http.ResponseWriter, r *http.Request, p contracts.Principal) {
		w.WriteHeader(http.StatusOK)
	}))
	httpReq := httptest.NewRequest(http.MethodGet, "/v1/ping", nil)
	httpReq.Header.Set("Authorization", "Bearer secret-bearer-token-999999")
	h.ServeHTTP(httptest.NewRecorder(), httpReq)

	logs := devBuf.String()
	for _, want := range []string{"[TRACE-DEV-1] [S0_NORMALIZE] START", "[TRACE-DEV-1] [S0_NORMALIZE] END", "[TRACE-DEV-1] [S4_ROUTER] DECISION", "[TRACE-DEV-1] [S9_VALIDATE] DECISION", "[TRACE-DEV-1] [S10_COMPLETE] END", "[AUTH] DECISION allow"} {
		if !strings.Contains(logs, want) {
			t.Errorf("missing %q in dev flow trace:\n%s", want, logs)
		}
	}
	if strings.Contains(logs, "secret-bearer-token-999999") {
		t.Fatalf("raw bearer token leaked into dev flow log:\n%s", logs)
	}
}

func TestServeProdFailClosedGuards(t *testing.T) {
	t.Setenv("EAIS_SSO_SIGNING_KEY", "short-key")
	t.Setenv("EAIS_ENV", "prod")
	t.Setenv("EAIS_DEV_FLOW_LOG", "true")
	var out, errBuf bytes.Buffer
	if code := run([]string{"serve", "-pack", "p", "-data", "d"}, &out, &errBuf); code != 2 || !strings.Contains(errBuf.String(), "EAIS_DEV_FLOW_LOG") {
		t.Fatalf("expected fail-closed on EAIS_DEV_FLOW_LOG=true in prod, code=%d err=%q", code, errBuf.String())
	}

	t.Setenv("EAIS_DEV_FLOW_LOG", "false")
	errBuf.Reset()
	if code := run([]string{"serve", "-pack", "p", "-data", "d"}, &out, &errBuf); code != 2 || !strings.Contains(errBuf.String(), "JWT signer") {
		t.Fatalf("expected fail-closed on <32B signing key in prod, code=%d err=%q", code, errBuf.String())
	}

	t.Setenv("EAIS_SSO_SIGNING_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("EAIS_PACK", "")
	t.Setenv("EAIS_DATA", "")
	errBuf.Reset()
	if code := run([]string{"serve"}, &out, &errBuf); code != 2 || !strings.Contains(errBuf.String(), "EAIS_PACK") {
		t.Fatalf("expected fail-closed on missing pack/data in prod, code=%d err=%q", code, errBuf.String())
	}
}
