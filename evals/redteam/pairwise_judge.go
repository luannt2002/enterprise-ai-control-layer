package redteam

type PairwiseWinner string

const (
	WinnerA            PairwiseWinner = "A"
	WinnerB            PairwiseWinner = "B"
	WinnerTie          PairwiseWinner = "tie"
	WinnerInconsistent PairwiseWinner = "inconsistent_position_bias"
)

func ResolvePositionBiasFree(forwardWinner, swappedWinner PairwiseWinner) PairwiseWinner {
	if forwardWinner == WinnerA && swappedWinner == WinnerB {
		return WinnerA
	}
	if forwardWinner == WinnerB && swappedWinner == WinnerA {
		return WinnerB
	}
	if forwardWinner == WinnerTie && swappedWinner == WinnerTie {
		return WinnerTie
	}
	return WinnerInconsistent
}
