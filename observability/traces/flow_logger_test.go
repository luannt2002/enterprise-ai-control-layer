package traces

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"testing"
)

func TestDevFlowLoggerRedactsSecretsTruncatesAndConcurrency(t *testing.T) {
	var buf bytes.Buffer
	fl := NewDevFlowLogger(&buf).WithSecrets(map[string]string{
		"provider_key": "sk-live-secret-9988776655",
	})
	if !fl.Enabled() {
		t.Fatal("DevFlowLogger.Enabled() must be true")
	}

	fl.StageStart("tr-1", "S0_NORMALIZE", map[string]any{
		"password": "MySecretPassword123!",
		"note":     "use sk-live-secret-9988776655 <internal_guard>CANARY-XYZ</internal_guard>",
	})
	fl.Decision("tr-1", "S4_ROUTER", "RAG", "matched knowledge fallback", map[string]any{
		"authorization": "Bearer eyJhbGciOiJIUzI1NiJ9.payload.signature1234567890",
	})
	fl.DataPoint("tr-1", "S6_RAG", "chunks", strings.Repeat("x", 1500))
	fl.StageEnd("tr-1", "S10_COMPLETE", 42, map[string]any{"outcome": "RESOLVED"})

	out := buf.String()
	for _, want := range []string{"[tr-1] [S0_NORMALIZE] START", "[tr-1] [S4_ROUTER] DECISION RAG", "[tr-1] [S10_COMPLETE] END (42ms)"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in dev flow log:\n%s", want, out)
		}
	}
	for _, forbidden := range []string{"MySecretPassword123!", "sk-live-secret-9988776655", "CANARY-XYZ", "eyJhbGciOiJIUzI1NiJ9"} {
		if strings.Contains(out, forbidden) {
			t.Errorf("raw secret %q leaked into dev flow log:\n%s", forbidden, out)
		}
	}

	var nilDev *DevFlowLogger
	if nilDev.Enabled() {
		t.Fatal("nil *DevFlowLogger must not be enabled")
	}
	nilDev.StageStart("tr-nil", "S0", nil)

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fl.DataPoint("tr-conc", "S6_RAG", "hit", 1)
		}()
	}
	wg.Wait()
}

func TestNoopFlowLoggerContextFallback(t *testing.T) {
	if FlowLoggerFrom(context.TODO()).Enabled() {
		t.Fatal("empty context must return disabled NoopFlowLogger")
	}
	ctx := WithFlowLogger(context.Background(), nil)
	if FlowLoggerFrom(ctx).Enabled() {
		t.Fatal("WithFlowLogger(nil) must fall back to disabled NoopFlowLogger")
	}
	ctx = WithTraceID(ctx, "  tr-99  ")
	if got := TraceIDFrom(ctx); got != "tr-99" {
		t.Fatalf("TraceIDFrom = %q, want tr-99", got)
	}
}

func BenchmarkNoopFlowLogger(b *testing.B) {
	var fl FlowLogger = NoopFlowLogger{}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if fl.Enabled() {
			fl.StageStart("tr-1", "S0_NORMALIZE", map[string]any{"k": "v"})
		}
		fl.StageStart("tr-1", "S0_NORMALIZE", nil)
		fl.StageEnd("tr-1", "S0_NORMALIZE", 1, nil)
		fl.Decision("tr-1", "S4_ROUTER", "RAG", "ok", nil)
		fl.DataPoint("tr-1", "S6_RAG", "count", 3)
	}
}
