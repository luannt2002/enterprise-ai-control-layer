package contracts

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestFaultClassificationRetryAndHTTPStatus(t *testing.T) {
	if HTTPStatus(nil) != http.StatusOK {
		t.Fatal("HTTPStatus(nil) phải trả 200")
	}
	if got := FaultOf(Label("", errors.New("boom"))); got != FaultCode {
		t.Fatalf("nhãn rỗng phải fallback sang FaultCode, nhận: %q", got)
	}

	inner := Errorf(FaultInput, "bad")
	wrapped := Label(FaultCode, inner)
	if FaultOf(wrapped) != FaultInput {
		t.Fatalf("Label phải giữ nhãn tầng trong (%q), nhận %q", FaultInput, FaultOf(wrapped))
	}

	cases := []struct {
		err       error
		wantCode  int
		wantRetry bool
	}{
		{Errorf(FaultInput, "x"), http.StatusBadRequest, false},
		{Errorf(FaultPolicy, "x"), http.StatusForbidden, false},
		{Errorf(FaultData, "x"), http.StatusConflict, false},
		{Errorf(FaultCode, "x"), http.StatusInternalServerError, false},
		{Errorf(Infra("postgres"), "x"), http.StatusServiceUnavailable, true},
		{Errorf(ThirdParty("llm", KindRateLimit), "x"), http.StatusServiceUnavailable, true},
		{Errorf(ThirdParty("llm", "http_401"), "x"), http.StatusBadGateway, false},
	}
	for _, tc := range cases {
		if got := HTTPStatus(tc.err); got != tc.wantCode {
			t.Errorf("HTTPStatus(%v) = %d; muốn %d", tc.err, got, tc.wantCode)
		}
		if got := Retryable(tc.err); got != tc.wantRetry {
			t.Errorf("Retryable(%v) = %v; muốn %v", tc.err, got, tc.wantRetry)
		}
	}
}

func TestTenantAndKnowledgeContext(t *testing.T) {
	ctx := context.Background()
	if _, ok := TenantFrom(ctx); ok {
		t.Fatal("context trống không được trả tenant")
	}
	if _, ok := TenantFrom(WithTenant(ctx, "")); ok {
		t.Fatal("tenant rỗng không được trả ok=true")
	}
	tctx := WithTenant(ctx, "tenant-a")
	if id, ok := TenantFrom(tctx); !ok || id != "tenant-a" {
		t.Fatalf("TenantFrom = %q, %v", id, ok)
	}

	now := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	kctx := WithKnowledgeQuery(tctx, KnowledgeQuery{AsOf: now, Topic: "sop", WholeTables: true})
	q, ok := KnowledgeQueryFrom(kctx)
	if !ok || !q.AsOf.Equal(now) || q.Topic != "sop" || !q.WholeTables {
		t.Fatalf("KnowledgeQueryFrom sai: %+v, ok=%v", q, ok)
	}
}
