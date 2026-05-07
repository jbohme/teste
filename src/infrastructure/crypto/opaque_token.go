package crypto

import (
	"crypto/rand"
	"encoding/base64"
)

// RandomOpaqueToken gera um segredo opaco URL-safe (refresh tokens, etc.).
func RandomOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
