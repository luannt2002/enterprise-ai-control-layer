package rag

import (
	"testing"
	"time"
)

func TestTemporalFactStoreSupersedeAndPointInTimeQuery(t *testing.T) {
	st := NewTemporalFactStore()
	oct := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	dec := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	st.Supersede(TemporalFact{ID: "f1", TenantID: "t1", Subject: "web_bot", Predicate: "price", Value: "5000000", ValidFrom: oct, RecordedAt: oct})
	st.Supersede(TemporalFact{ID: "f2", TenantID: "t1", Subject: "web_bot", Predicate: "price", Value: "6000000", ValidFrom: dec, RecordedAt: dec})

	gotOct := st.QueryAt("t1", "web_bot", "price", oct.AddDate(0, 0, 15))
	if len(gotOct) != 1 || gotOct[0].Value != "5000000" {
		t.Fatalf("expected October price 5000000, got %+v", gotOct)
	}
	gotDec := st.QueryAt("t1", "web_bot", "price", dec.AddDate(0, 0, 5))
	if len(gotDec) != 1 || gotDec[0].Value != "6000000" {
		t.Fatalf("expected December price 6000000, got %+v", gotDec)
	}
}
