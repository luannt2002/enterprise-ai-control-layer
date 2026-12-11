package traces

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTraceRedactorPrecutJSONInStringAndBudget(t *testing.T) {
	secrets := map[string]string{
		"WEBHOOK_SECRET": "super-secret-value-999",
		"SHORT":          "123",
	}
	nested := map[string]any{
		"api_key": "raw-api-key",
		"payload": `{"pin":"1234","note":"uses super-secret-value-999"}`,
		"prompt":  "<internal_guard>EAIS-CNY-1234</internal_guard> hello",
	}
	got := RedactDeep(nested, secrets).(map[string]any)
	if got["api_key"] != "[REDACTED]" {
		t.Fatalf("expected api_key redacted, got %v", got["api_key"])
	}
	payloadStr := got["payload"].(string)
	if strings.Contains(payloadStr, "1234") || strings.Contains(payloadStr, "super-secret-value-999") {
		t.Fatalf("expected JSON-in-string pin and secret redacted, got %q", payloadStr)
	}
	if !strings.Contains(payloadStr, "{{secrets.WEBHOOK_SECRET}}") {
		t.Fatalf("expected named secret placeholder, got %q", payloadStr)
	}
	if strings.Contains(got["prompt"].(string), "EAIS-CNY-1234") {
		t.Fatalf("expected prompt block stripped, got %q", got["prompt"])
	}

	pre := PrecutWhitespace("hello world secret_token_1234567890", 16)
	if pre != "hello world" {
		t.Fatalf("expected whitespace boundary cut, got %q", pre)
	}

	huge := map[string]any{
		"trace_id":       "tr-1",
		"output_preview": strings.Repeat("x", 40000),
		"excerpt":        strings.Repeat("y", 40000),
		"raw":            strings.Repeat("z", 40000),
	}
	budgeted := EnforceTraceBudget(huge, 1024)
	if len(budgeted) > 1024 {
		t.Fatalf("expected payload <= 1024 bytes, got %d", len(budgeted))
	}
	var decoded map[string]any
	if err := json.Unmarshal(budgeted, &decoded); err != nil || decoded["trace_id"] != "tr-1" {
		t.Fatalf("expected valid degraded JSON preserving trace_id, got %s (%v)", budgeted, err)
	}
}

func TestComputeHintsOrderingAndCap(t *testing.T) {
	hints := ComputeHints(TurnSummary{
		HasKBTool:         true,
		RetrievedCount:    0,
		GroundedAnswer:    true,
		ToolFailed:        true,
		ToolQuotaExceeded: true,
		ToolInvalidArgs:   true,
		IterationCapped:   true,
		ReplyLen:          3000,
		TotalMs:           25000,
	})
	if len(hints) == 0 || len(hints) > maxDiagnosticHints {
		t.Fatalf("unexpected hint count: %d", len(hints))
	}
	if hints[0].Severity != HintError {
		t.Fatalf("expected error severity first, got %+v", hints[0])
	}
	last := hints[len(hints)-1]
	if last.Severity == HintError {
		t.Fatalf("expected lower severities after errors, got %+v", hints)
	}
}
