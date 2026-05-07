package httpapi

import (
	"net"
	"net/http"
	"strings"

	"TCC/src/infrastructure/config"
)

// ClientIP retorna o IP do cliente; opcionalmente usa X-Forwarded-For (primeiro hop).
func ClientIP(r *http.Request, cfg config.HTTPSecurity) string {
	if cfg.TrustXForwardedFor {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			ip := strings.TrimSpace(parts[0])
			if net.ParseIP(ip) != nil {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
