package election

// ElectionState representa o ciclo de vida da eleição.
type ElectionState int

const (
	StateDraft ElectionState = iota
	StateOpen
	StateClosed
)
