package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// HTTPSecurity agrupa limites e CORS lidos de variáveis de ambiente (RF02 / RS02).
type HTTPSecurity struct {
	CORSAllowOrigins   []string
	TrustXForwardedFor bool
	RateLimitGlobalRPM int
	RateLimitLoginRPM  int
	LoginMaxAttempts   int
	LoginLockout       time.Duration
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
}

// LoadHTTPSecurityFromEnv aplica defaults seguros quando variáveis estão ausentes.
func LoadHTTPSecurityFromEnv() HTTPSecurity {
	s := HTTPSecurity{
		CORSAllowOrigins:   splitCSV(os.Getenv("HTTP_CORS_ORIGINS")),
		TrustXForwardedFor: strings.EqualFold(os.Getenv("HTTP_TRUST_X_FORWARDED"), "true"),
		RateLimitGlobalRPM: intFromEnv("HTTP_RATE_LIMIT_GLOBAL_RPM", 180),
		RateLimitLoginRPM:  intFromEnv("HTTP_RATE_LIMIT_LOGIN_RPM", 30),
		LoginMaxAttempts:   intFromEnv("LOGIN_MAX_ATTEMPTS", 5),
		LoginLockout:       durationFromEnvMinutes("LOGIN_LOCKOUT_MINUTES", 15),
		AccessTokenTTL:     durationFromEnvMinutes("JWT_ACCESS_TTL_MINUTES", 15),
		RefreshTokenTTL:    durationFromEnvHours("JWT_REFRESH_TTL_HOURS", 168),
	}
	if s.RateLimitGlobalRPM < 1 {
		s.RateLimitGlobalRPM = 180
	}
	if s.RateLimitLoginRPM < 1 {
		s.RateLimitLoginRPM = 30
	}
	if s.LoginMaxAttempts < 1 {
		s.LoginMaxAttempts = 5
	}
	if s.LoginLockout < time.Minute {
		s.LoginLockout = 15 * time.Minute
	}
	if s.AccessTokenTTL < time.Minute {
		s.AccessTokenTTL = 15 * time.Minute
	}
	if s.RefreshTokenTTL < time.Hour {
		s.RefreshTokenTTL = 7 * 24 * time.Hour
	}
	return s
}

func splitCSV(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func intFromEnv(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return def
	}
	return n
}

func durationFromEnvMinutes(key string, defMin int) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return time.Duration(defMin) * time.Minute
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return time.Duration(defMin) * time.Minute
	}
	return time.Duration(n) * time.Minute
}

func durationFromEnvHours(key string, defH int) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return time.Duration(defH) * time.Hour
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return time.Duration(defH) * time.Hour
	}
	return time.Duration(n) * time.Hour
}
