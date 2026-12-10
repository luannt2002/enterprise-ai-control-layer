package pgstore

import (
	"math"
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
