package ingestion

import (
	"testing"
	"time"
)

func TestJobRegistryLifecycleAndTenantIsolation(t *testing.T) {
	reg := NewJobRegistry(2)
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	reg.now = func() time.Time { return now }

	if _, err := reg.Create("", "doc.pdf"); err == nil {
		t.Fatal("expected error for empty tenant_id")
	}

	j1, err := reg.Create("t1", "policy.docx")
	if err != nil || j1.Status != JobQueued {
		t.Fatalf("unexpected Create: %+v err=%v", j1, err)
	}
	if _, ok := reg.Get("t2", j1.ID); ok {
		t.Fatal("tenant isolation breach: t2 read t1 job")
	}
	if _, ok := reg.MarkRunning("t2", j1.ID); ok {
		t.Fatal("tenant isolation breach: t2 updated t1 job")
	}

	j1Run, ok := reg.MarkRunning("t1", j1.ID)
	if !ok || j1Run.Status != JobRunning {
		t.Fatalf("expected running, got %+v ok=%v", j1Run, ok)
	}
	now = now.Add(5 * time.Second)
	j1Done, ok := reg.MarkCompleted("t1", j1.ID, "DOC-1", 42)
	if !ok || j1Done.Status != JobCompleted || j1Done.DocumentID != "DOC-1" || j1Done.TotalChunks != 42 || j1Done.CompletedAt == nil {
		t.Fatalf("expected completed job, got %+v ok=%v", j1Done, ok)
	}

	j2, _ := reg.Create("t1", "bad.xlsx")
	j2Fail, ok := reg.MarkFailed("t1", j2.ID, "corrupt zip")
	if !ok || j2Fail.Status != JobFailed || j2Fail.Error != "corrupt zip" {
		t.Fatalf("expected failed job, got %+v ok=%v", j2Fail, ok)
	}

	if _, err := reg.Create("t1", "third.pdf"); err != nil {
		t.Fatal(err)
	}
	if _, ok := reg.Get("t1", j1.ID); ok {
		t.Fatal("expected oldest job j1 evicted when maxJobs=2")
	}
	if got := reg.List("t1"); len(got) != 2 {
		t.Fatalf("expected 2 jobs in list, got %d", len(got))
	}
}
