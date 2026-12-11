package traces

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestFailureRecorderDLPScrubbingFilteringAndConcurrency(t *testing.T) {
	var buf bytes.Buffer
	scrubber := func(s string) (string, bool) {
		if strings.Contains(s, "0901234567") {
			return strings.ReplaceAll(s, "0901234567", "[PHONE_REDACTED]"), true
		}
		return s, false
	}
	rec := NewFailureRecorder(&buf, scrubber)
	rec.Now = func() time.Time { return time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC) }

	pr := contracts.Principal{ID: "u1", TenantID: "t1", WorkspaceID: "ws1", Kind: contracts.PrincipalUser}

	okResp := contracts.AskResponse{
		Route:   contracts.RouteRAG,
		Outcome: contracts.OutcomeResolved,
		Verdict: contracts.Verdict{Pass: true},
	}
	if rec.RecordFromResponse("tr-ok", pr, "v1", "normal question", okResp) {
		t.Fatalf("clean RESOLVED response must not be recorded in failure queue")
	}

	failResp := contracts.AskResponse{
		Route:   contracts.RouteRAG,
		Outcome: contracts.OutcomeInsufficientEvidence,
		Verdict: contracts.Verdict{Pass: false, Violations: []contracts.Violation{{Code: "NUM_MISMATCH"}}},
	}
	if !rec.RecordFromResponse("tr-fail", pr, "v1", "Gọi tôi số 0901234567 hỏi giá gói VIP", failResp) {
		t.Fatalf("expected failure record written")
	}
	rawLine := strings.TrimSpace(buf.String())
	if strings.Contains(rawLine, "0901234567") || !strings.Contains(rawLine, "[PHONE_REDACTED]") {
		t.Fatalf("PII must be scrubbed before recording failure JSONL: %s", rawLine)
	}
	var parsed FailureRecord
	if err := json.Unmarshal([]byte(rawLine), &parsed); err != nil {
		t.Fatalf("invalid failure JSONL: %v", err)
	}
	if parsed.TraceID != "tr-fail" || len(parsed.Violations) != 1 || parsed.Violations[0] != "NUM_MISMATCH" {
		t.Fatalf("unexpected parsed FailureRecord: %+v", parsed)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec.RecordFromResponse("tr-conc", pr, "v1", "0901234567 test", failResp)
		}()
	}
	wg.Wait()
	if got := len(strings.Split(strings.TrimSpace(buf.String()), "\n")); got != 17 {
		t.Fatalf("expected 17 JSONL lines after concurrent writes, got %d", got)
	}
}
