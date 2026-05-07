package httpapi

import (
	"net/http/httptest"
	"testing"

	"TCC/src/infrastructure/config"
)

func TestClientIP_RemoteAddr(t *testing.T) {
	cfg := config.HTTPSecurity{}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "192.0.2.1:54321"
	if got := ClientIP(r, cfg); got != "192.0.2.1" {
		t.Fatalf("esperado 192.0.2.1, %q", got)
	}
}

func TestClientIP_XForwardedForTrusted(t *testing.T) {
	cfg := config.HTTPSecurity{TrustXForwardedFor: true}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:1234"
	r.Header.Set("X-Forwarded-For", "203.0.113.5, 10.0.0.2")
	if got := ClientIP(r, cfg); got != "203.0.113.5" {
		t.Fatalf("esperado primeiro hop, %q", got)
	}
}
