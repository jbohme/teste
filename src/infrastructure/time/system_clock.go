package timeinfra

import (
	"time"

	"TCC/src/domain/shared"
)

// SystemClock implementa shared.ClockPort com relógio real.
type SystemClock struct{}

// Now retorna o instante atual do sistema.
func (SystemClock) Now() time.Time {
	return time.Now()
}

var _ shared.ClockPort = SystemClock{}
