package shared

import "time"

// ClockPort abstrai o relógio para testes e regras temporais.
type ClockPort interface {
	Now() time.Time
}
