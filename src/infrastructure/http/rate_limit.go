package httpapi

import (
	"net/http"
	"sync"
	"time"

	"TCC/src/infrastructure/config"
)

type slidingRPM struct {
	mu     sync.Mutex
	rpm    int
	window time.Duration
	byKey  map[string][]time.Time
}

func newSlidingRPM(rpm int, window time.Duration) *slidingRPM {
	if rpm < 1 {
		rpm = 1
	}
	return &slidingRPM{
		rpm:    rpm,
		window: window,
		byKey:  make(map[string][]time.Time),
	}
}

func (s *slidingRPM) Allow(key string) bool {
	now := time.Now()
	cutoff := now.Add(-s.window)
	s.mu.Lock()
	defer s.mu.Unlock()
	ts := s.byKey[key]
	i := 0
	for i < len(ts) && ts[i].Before(cutoff) {
		i++
	}
	ts = ts[i:]
	if len(ts) >= s.rpm {
		s.byKey[key] = ts
		return false
	}
	ts = append(ts, now)
	s.byKey[key] = ts
	return true
}

// IPRateLimit aplica janela deslizante por IP (ou outra chave).
func IPRateLimit(lim *slidingRPM, cfg config.HTTPSecurity) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if lim == nil {
				next.ServeHTTP(w, r)
				return
			}
			ip := ClientIP(r, cfg)
			if !lim.Allow(ip) {
				writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "limite de requisicoes"})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
