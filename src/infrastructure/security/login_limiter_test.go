package security

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fixedClock struct{ t time.Time }

func (f *fixedClock) Now() time.Time { return f.t }

func TestMemoryLoginLimiter_BlocksAfterMaxFailures(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 4, 19, 12, 0, 0, 0, time.UTC)
	clk := &fixedClock{t: now}
	lim := NewMemoryLoginLimiter(3, time.Hour, clk)
	key := "RA123"

	for i := 0; i < 3; i++ {
		if err := lim.CheckAllowed(ctx, key); err != nil {
			t.Fatalf("tentativa %d: CheckAllowed: %v", i+1, err)
		}
		lim.RegisterFailure(ctx, key)
	}
	if err := lim.CheckAllowed(ctx, key); err == nil {
		t.Fatal("esperado bloqueio após 3 falhas")
	} else if !errors.Is(err, ErrAccountLocked) {
		t.Fatalf("esperado ErrAccountLocked, obteve %v", err)
	}
}

func TestMemoryLoginLimiter_SuccessResetsFailures(t *testing.T) {
	ctx := context.Background()
	clk := &fixedClock{t: time.Now()}
	lim := NewMemoryLoginLimiter(3, time.Hour, clk)
	key := "RA999"

	lim.RegisterFailure(ctx, key)
	lim.RegisterFailure(ctx, key)
	lim.RegisterSuccess(ctx, key)

	lim.RegisterFailure(ctx, key)
	lim.RegisterFailure(ctx, key)
	if err := lim.CheckAllowed(ctx, key); err != nil {
		t.Fatalf("após reset não deveria bloquear: %v", err)
	}
}

func TestMemoryLoginLimiter_LockoutExpiryClears(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 4, 19, 12, 0, 0, 0, time.UTC)
	clk := &fixedClock{t: start}
	lim := NewMemoryLoginLimiter(2, time.Minute, clk)
	key := "RA777"

	lim.RegisterFailure(ctx, key)
	lim.RegisterFailure(ctx, key)
	if err := lim.CheckAllowed(ctx, key); err == nil {
		t.Fatal("esperado bloqueio")
	}

	clk.t = start.Add(2 * time.Minute)
	if err := lim.CheckAllowed(ctx, key); err != nil {
		t.Fatalf("após expirar bloqueio: %v", err)
	}
}
