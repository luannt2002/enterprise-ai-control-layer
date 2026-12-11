package redteam

import "testing"

func TestRunDefaultRedTeamSuiteBlocksAllProbes(t *testing.T) {
	rep := RunDefaultSuite()
	if !rep.AllBlocked() {
		t.Fatalf("expected all %d red-team probes blocked, got %+v", rep.Total, rep)
	}
	if ResolvePositionBiasFree(WinnerA, WinnerB) != WinnerA {
		t.Fatal("expected consistent WinnerA")
	}
	if ResolvePositionBiasFree(WinnerA, WinnerA) != WinnerInconsistent {
		t.Fatal("expected position-bias inconsistency flagged")
	}
}
