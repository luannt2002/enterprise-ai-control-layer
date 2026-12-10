package decimal

import "testing"

func TestDecimalEdgeCases(t *testing.T) {
	if _, ok := Parse(""); ok {
		t.Error("Parse empty should return false")
	}
	if Format(nil) != "" {
		t.Error("Format(nil) should return empty string")
	}
	if c, ok := Canonical("0012.3400"); !ok || c != "12.34" {
		t.Errorf("Canonical = %q %v, want 12.34 true", c, ok)
	}
	if _, ok := Canonical("not-a-number"); ok {
		t.Error("Canonical invalid should return false")
	}
	if cmp, err := Cmp("10.5", "10.50"); err != nil || cmp != 0 {
		t.Errorf("Cmp equal = %d %v", cmp, err)
	}
	if cmp, err := Cmp("-5", "2"); err != nil || cmp >= 0 {
		t.Errorf("Cmp less = %d %v", cmp, err)
	}
	if _, err := Cmp("bad", "1"); err == nil {
		t.Error("Cmp invalid should error")
	}
	if _, err := Within("1", "2", "-0.5"); err == nil {
		t.Error("Within negative tol should error")
	}
	if _, err := Within("bad", "2", "1"); err == nil {
		t.Error("Within invalid input should error")
	}
	if _, err := Quo("bad", "2"); err == nil {
		t.Error("Quo invalid numerator should error")
	}
}
