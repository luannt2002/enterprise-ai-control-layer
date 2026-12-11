package models

import (
	"testing"
	"time"
)

func TestTPMPacerAndComplexityCascade(t *testing.T) {
	now := time.Date(2026, 12, 11, 13, 0, 0, 0, time.UTC)
	p := NewTPMPacer(map[string]int{"fast-model": 1000})
	p.now = func() time.Time { return now }

	if ok, _ := p.TryAcquire("fast-model", 700); !ok {
		t.Fatal("expected first acquire allowed")
	}
	if ok, wait := p.TryAcquire("fast-model", 400); ok || wait <= 0 {
		t.Fatalf("expected second acquire paced, ok=%v wait=%v", ok, wait)
	}
	now = now.Add(61 * time.Second)
	if ok, _ := p.TryAcquire("fast-model", 1500); !ok {
		t.Fatal("expected single oversized request admitted on empty window without deadlock")
	}

	simple := ClassifyQueryComplexity("What is leave policy?", 0.55)
	if simple.Recommended != TierFast {
		t.Fatalf("expected TierFast for simple query, got %+v", simple)
	}
	complex := ClassifyQueryComplexity("So sánh tổng chi phí giữa gói Basic, gói Pro và gói Enterprise cho 50 nhân viên? Gói nào tiết kiệm hơn?", 0.55)
	if complex.Recommended != TierStrong || !complex.HasCompound || !complex.HasAggregate {
		t.Fatalf("expected TierStrong for compound aggregate query, got %+v", complex)
	}
}
