package security

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrAccountLocked indica bloqueio temporário após falhas consecutivas de login.
var ErrAccountLocked = errors.New("conta temporariamente bloqueada")

// NowClock fornece o instante atual (injeta relógio em testes).
type NowClock interface {
	Now() time.Time
}

type systemNow struct{}

func (systemNow) Now() time.Time { return time.Now() }

type attemptState struct {
	failures    int
	lockedUntil time.Time
}

// MemoryLoginLimiter limita tentativas de senha errada por identificador institucional.
type MemoryLoginLimiter struct {
	maxAttempts int
	lockout     time.Duration
	clock       NowClock
	mu          sync.Mutex
	by          map[string]*attemptState
}

// NewMemoryLoginLimiter cria limitador em memória (instância única da API).
// maxAttempts é o número de senhas incorretas antes do bloqueio; lockout é a duração do bloqueio.
func NewMemoryLoginLimiter(maxAttempts int, lockout time.Duration, clock NowClock) *MemoryLoginLimiter {
	if maxAttempts < 1 {
		maxAttempts = 5
	}
	if clock == nil {
		clock = systemNow{}
	}
	return &MemoryLoginLimiter{
		maxAttempts: maxAttempts,
		lockout:     lockout,
		clock:       clock,
		by:          make(map[string]*attemptState),
	}
}

// CheckAllowed falha com ErrAccountLocked se ainda houver bloqueio ativo.
func (m *MemoryLoginLimiter) CheckAllowed(_ context.Context, institutionalID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.by[institutionalID]
	if st == nil {
		return nil
	}
	now := m.clock.Now()
	if st.lockedUntil.After(now) {
		return ErrAccountLocked
	}
	if !st.lockedUntil.IsZero() {
		delete(m.by, institutionalID)
	}
	return nil
}

// RegisterFailure incrementa falhas para a conta existente com senha incorreta.
func (m *MemoryLoginLimiter) RegisterFailure(_ context.Context, institutionalID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.by[institutionalID]
	if st == nil {
		st = &attemptState{}
		m.by[institutionalID] = st
	}
	st.failures++
	if st.failures >= m.maxAttempts {
		st.lockedUntil = m.clock.Now().Add(m.lockout)
	}
}

// RegisterSuccess zera o estado após autenticação bem-sucedida.
func (m *MemoryLoginLimiter) RegisterSuccess(_ context.Context, institutionalID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.by, institutionalID)
}
