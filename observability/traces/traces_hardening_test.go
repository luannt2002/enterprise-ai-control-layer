package traces

import (
	"strings"
	"testing"
	"time"
)

func TestTracesHardeningRedactLongPromptBlockAndAuditChain(t *testing.T) {
	longText := strings.Repeat("x", 3990) + "<internal_guard>CANARY-SECRET-XYZ</internal_guard> tail"
	redacted := RedactTraceText(longText, nil)
	if strings.Contains(redacted, "CANARY-SECRET-XYZ") || strings.Contains(redacted, "<internal_guard>") {
		t.Fatalf("RedactTraceText must strip <internal_guard> before truncation, got %q", redacted)
	}

	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	r1 := AuditChainRow{ID: "1", TenantID: "t1", Action: "ask", Payload: map[string]any{"ok": true}, CreatedAt: now, PrevHash: ""}
	r1.RowHash = ComputeAuditRowHash(r1)
	r2 := AuditChainRow{ID: "2", TenantID: "t1", Action: "ask", Payload: map[string]any{"ok": true}, CreatedAt: now.Add(time.Second), PrevHash: r1.RowHash}
	r2.RowHash = ComputeAuditRowHash(r2)

	if mismatches := VerifyAuditChain([]AuditChainRow{r1, r2}); len(mismatches) != 0 {
		t.Fatalf("valid audit chain reported mismatches: %+v", mismatches)
	}
	r2Tampered := r2
	r2Tampered.Action = "tampered"
	if mismatches := VerifyAuditChain([]AuditChainRow{r1, r2Tampered}); len(mismatches) == 0 {
		t.Fatal("tampered audit chain must be detected")
	}
}
