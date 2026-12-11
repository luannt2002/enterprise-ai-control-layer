package validation

import "testing"

func TestDecideModerationThresholdsAndCSAMOverride(t *testing.T) {
	pol := DefaultModerationPolicy()

	if r := DecideModeration(pol, true, map[string]float64{"harassment": 0.45}); r.Action != ModerationSoftFlag {
		t.Fatalf("expected soft_flag below 0.90 threshold, got %+v", r)
	}
	if r := DecideModeration(pol, true, map[string]float64{"harassment": 0.95}); r.Action != ModerationBlock {
		t.Fatalf("expected block above 0.90 threshold, got %+v", r)
	}
	if r := DecideModeration(pol, true, map[string]float64{"sexual/minors": 0.12}); r.Action != ModerationBlock {
		t.Fatalf("expected CSAM always-block regardless of score, got %+v", r)
	}
	if r := DecideModeration(pol, true, nil); r.Action != ModerationBlock {
		t.Fatalf("expected fail-closed block when flagged without scores, got %+v", r)
	}
	if r := DecideModeration(pol, false, map[string]float64{"harassment": 0.10}); r.Action != ModerationAllow {
		t.Fatalf("expected allow when unflagged, got %+v", r)
	}
}
