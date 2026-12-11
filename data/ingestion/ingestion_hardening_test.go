package ingestion

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestPathTraversalPDFNilExtractorDedupAndJobsHardening(t *testing.T) {
	dir := t.TempDir()
	if _, err := safeUnderDir(dir, "../secret.yaml"); err == nil {
		t.Fatal("safeUnderDir must block ../ path traversal")
	}
	if _, err := safeUnderDir(dir, "/etc/passwd"); err == nil {
		t.Fatal("safeUnderDir must block absolute path")
	}
	if _, err := readPDFLines(context.Background(), "dummy.pdf", FileSpec{Format: "pdf_lines"}, nil); err == nil {
		t.Fatal("readPDFLines must fail safely when TextExtractor is nil")
	}

	d := NewDeduplicator(60 * time.Minute)
	base := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	res := Result{
		Observations: []Observation{
			{Key: "k1", Tenant: "t1", Source: "src_a", Metric: "m1", Entity: "e1", On: base, SentAt: base, Value: contracts.Value{Kind: contracts.ValueNumber, Number: "10", Unit: "L"}},
			{Key: "k2", Tenant: "t1", Source: "src_b", Metric: "m1", Entity: "e1", On: base, SentAt: base.Add(10 * time.Minute), Value: contracts.Value{Kind: contracts.ValueNumber, Number: "10", Unit: "L"}},
			{Key: "k3", Tenant: "t1", Source: "src_a", Metric: "m1", Entity: "e1", On: base, SentAt: base.Add(40 * time.Minute), Value: contracts.Value{Kind: contracts.ValueNumber, Number: "10", Unit: "L"}},
			{Key: "k4", Tenant: "t1", Source: "src_a", Metric: "m1", Entity: "e1", On: base, SentAt: base.Add(120 * time.Minute), Value: contracts.Value{Kind: contracts.ValueNumber, Number: "10", Unit: "L"}},
		},
	}
	d.ApplyTR3(&res)
	if len(res.Quarantined) != 1 || res.Quarantined[0].Key != "k3" {
		t.Fatalf("expected only k3 quarantined (cross-source k2 and non-cascading k4 kept), got %+v", res.Quarantined)
	}
	if len(res.Observations) != 3 {
		t.Fatalf("expected 3 kept observations, got %d", len(res.Observations))
	}

	var nilReg *JobRegistry
	if _, err := nilReg.Create("t1", "src"); err == nil {
		t.Fatal("nil JobRegistry.Create must return error")
	}
	reg := NewJobRegistry(0)
	job, err := reg.Create("t1", "doc.pdf")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	reg.MarkRunning("t1", job.ID)
	reg.MarkCompleted("t1", job.ID, "doc-1", 5)
	after, ok := reg.MarkRunning("t1", job.ID)
	if !ok || after.Status != JobCompleted {
		t.Fatalf("completed job must not regress to running, got %+v", after)
	}

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			j, _ := reg.Create("t1", fmt.Sprintf("f-%d.md", idx))
			reg.MarkRunning("t1", j.ID)
			_, _ = reg.Get("t1", j.ID)
			_ = reg.List("t1")
		}(i)
	}
	wg.Wait()
}
