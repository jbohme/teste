package election

import "time"

// ElectionPeriod é um objeto de valor: janela de tempo da eleição.
type ElectionPeriod struct {
	Start time.Time
	End   time.Time
}

// Contains retorna true se t estiver dentro do intervalo [Start, End].
func (p ElectionPeriod) Contains(t time.Time) bool {
	return !t.Before(p.Start) && !t.After(p.End)
}
