package traces

import (
	"testing"
	"time"
)

func TestAuditHashChainAndNonCascadingVerifier(t *testing.T) {
	t0 := time.Date(2026, 12, 11, 13, 0, 0, 0, time.UTC)
	r1 := AuditChainRow{ID: "1", TenantID: "t1", Action: "ask", Payload: map[string]any{"q": "a"}, CreatedAt: t0}
	r1.RowHash = ComputeAuditRowHash(r1)
	r2 := AuditChainRow{ID: "2", TenantID: "t1", Action: "ask", Payload: map[string]any{"q": "b"}, CreatedAt: t0.Add(time.Second), PrevHash: r1.RowHash}
	r2.RowHash = ComputeAuditRowHash(r2)
	r3 := AuditChainRow{ID: "3", TenantID: "t1", Action: "ask", Payload: map[string]any{"q": "c"}, CreatedAt: t0.Add(2 * time.Second), PrevHash: r2.RowHash}
	r3.RowHash = ComputeAuditRowHash(r3)

	if mm := VerifyAuditChain([]AuditChainRow{r1, r2, r3}); len(mm) != 0 {
		t.Fatalf("expected intact chain, got %+v", mm)
	}

	tampered := r2
	tampered.Payload = map[string]any{"q": "TAMPERED"}
	mm := VerifyAuditChain([]AuditChainRow{r1, tampered, r3})
	if len(mm) != 1 || mm[0].RowID != "2" || mm[0].Reason != "row_hash_mismatch" {
		t.Fatalf("expected single non-cascading mismatch on row 2, got %+v", mm)
	}
}
