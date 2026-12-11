package pgstore

import (
	"math"
	"strings"
	"testing"
)

func TestPgVectorLiteralRoundTripAndValidation(t *testing.T) {
	in := []float32{0.5, -1.25, 0, 3.75}
	lit := FormatVectorLiteral(in)
	if lit != "[0.5,-1.25,0,3.75]" {
		t.Fatalf("unexpected literal: %q", lit)
	}
	got, err := ParseVectorLiteral(lit)
	if err != nil || len(got) != len(in) {
		t.Fatalf("ParseVectorLiteral failed: got=%v err=%v", got, err)
	}
	for i := range in {
		if math.Abs(float64(got[i]-in[i])) > 1e-6 {
			t.Fatalf("mismatch at %d: got=%v want=%v", i, got[i], in[i])
		}
	}
	if _, err := ParseVectorLiteral("invalid"); err == nil {
		t.Fatal("expected error for invalid vector literal")
	}
	if _, err := ParseVectorLiteral("[0.1,abc]"); err == nil {
		t.Fatal("expected error for non-numeric element")
	}
	var _ VectorBackend = PgVectorBackend{}
}

func TestPgVectorBackendValidatesTableAndNonFiniteVectors(t *testing.T) {
	sql, err := (PgVectorBackend{}).SchemaSQL()
	if err != nil || !strings.Contains(sql, "document_vectors_pgv") || !strings.Contains(sql, "FORCE ROW LEVEL SECURITY") {
		t.Fatalf("unexpected default schema SQL: err=%v sql=%q", err, sql)
	}
	if _, err := (PgVectorBackend{Table: "bad; DROP TABLE users"}).SchemaSQL(); err == nil {
		t.Fatal("expected error for SQL injection table name")
	}
	if _, err := FormatVectorLiteralChecked(nil); err == nil {
		t.Fatal("expected error for empty vector")
	}
	if _, err := FormatVectorLiteralChecked([]float32{0.1, float32(math.NaN())}); err == nil {
		t.Fatal("expected error for NaN vector element")
	}
	if _, err := FormatVectorLiteralChecked([]float32{0.1, float32(math.Inf(1))}); err == nil {
		t.Fatal("expected error for Inf vector element")
	}
	lit, err := FormatVectorLiteralChecked([]float32{0.25, -0.5})
	if err != nil || lit != "[0.25,-0.5]" {
		t.Fatalf("unexpected checked literal: lit=%q err=%v", lit, err)
	}
}
