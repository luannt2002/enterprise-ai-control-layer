package ingestion

import (
	"path/filepath"
	"testing"
)

func TestFileJobStorePersistenceAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "jobs.json")
	store1, err := NewFileJobStore(path)
	if err != nil {
		t.Fatalf("NewFileJobStore failed: %v", err)
	}
	reg1, err := NewPersistentJobRegistry(10, store1)
	if err != nil {
		t.Fatalf("NewPersistentJobRegistry failed: %v", err)
	}
	job, err := reg1.Create("tenant-a", "pricing.xlsx")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if _, ok := reg1.MarkRunning("tenant-a", job.ID); !ok {
		t.Fatalf("MarkRunning failed")
	}
	if _, ok := reg1.MarkCompleted("tenant-a", job.ID, "doc-1", 42); !ok {
		t.Fatalf("MarkCompleted failed")
	}

	store2, err := NewFileJobStore(path)
	if err != nil {
		t.Fatalf("reopen NewFileJobStore failed: %v", err)
	}
	reg2, err := NewPersistentJobRegistry(10, store2)
	if err != nil {
		t.Fatalf("reopen NewPersistentJobRegistry failed: %v", err)
	}
	got, ok := reg2.Get("tenant-a", job.ID)
	if !ok {
		t.Fatalf("job %s not recovered after restart", job.ID)
	}
	if got.Status != JobCompleted || got.DocumentID != "doc-1" || got.TotalChunks != 42 {
		t.Fatalf("recovered job mismatch: %+v", got)
	}
	if _, ok := reg2.Get("tenant-b", job.ID); ok {
		t.Fatalf("cross-tenant job access must be denied")
	}
}
