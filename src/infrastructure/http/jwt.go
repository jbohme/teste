package httpapi

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const issuer = "tcc-voting"

// Claims JWT para autorização (RF02 / admin).
type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// SignAccessToken emite JWT HS256 com claim `jti` (RegisteredClaims.ID) para revogação em logout.
func SignAccessToken(secret []byte, subject, role string, ttl time.Duration, jti string) (string, error) {
	if len(secret) == 0 {
		return "", errors.New("jwt secret vazio")
	}
	if jti == "" {
		jti = uuid.New().String()
	}
	now := time.Now()
	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Subject:   subject,
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(secret)
}

// ParseAccessToken valida e retorna claims.
func ParseAccessToken(secret []byte, tokenString string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("algoritmo inesperado")
		}
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	c, ok := t.Claims.(*Claims)
	if !ok || !t.Valid {
		return nil, errors.New("token invalido")
	}
	return c, nil
}
