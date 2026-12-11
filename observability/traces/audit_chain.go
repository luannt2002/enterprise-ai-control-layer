package traces

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
)

const auditUnitSep = "\x1f"

type AuditChainRow struct {
	ID        string         `json:"id"`
	TenantID  string         `json:"tenant_id"`
	Action    string         `json:"action"`
	Payload   map[string]any `json:"payload"`
	CreatedAt time.Time      `json:"created_at"`
	PrevHash  string         `json:"prev_hash"`
	RowHash   string         `json:"row_hash"`
}

func ComputeAuditRowHash(row AuditChainRow) string {
	canonicalPayload, _ := json.Marshal(row.Payload)
	ts := row.CreatedAt.UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano)
	parts := []string{
		strings.TrimSpace(row.PrevHash),
		strings.TrimSpace(row.TenantID),
		strings.TrimSpace(row.ID),
		strings.TrimSpace(row.Action),
		ts,
		string(canonicalPayload),
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, auditUnitSep)))
	return hex.EncodeToString(sum[:])
}

type AuditChainMismatch struct {
	Index    int
	RowID    string
	Reason   string
	Expected string
	Actual   string
}

func VerifyAuditChain(rows []AuditChainRow) []AuditChainMismatch {
	var mismatches []AuditChainMismatch
	expectedPrev := ""
	for i, r := range rows {
		if r.PrevHash != expectedPrev {
			mismatches = append(mismatches, AuditChainMismatch{
				Index:    i,
				RowID:    r.ID,
				Reason:   "prev_hash_mismatch",
				Expected: expectedPrev,
				Actual:   r.PrevHash,
			})
		}
		computed := ComputeAuditRowHash(r)
		if r.RowHash != computed {
			mismatches = append(mismatches, AuditChainMismatch{
				Index:    i,
				RowID:    r.ID,
				Reason:   "row_hash_mismatch",
				Expected: computed,
				Actual:   r.RowHash,
			})
		}
		expectedPrev = r.RowHash
	}
	return mismatches
}
