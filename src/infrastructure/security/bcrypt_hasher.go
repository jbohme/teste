package security

import (
	"golang.org/x/crypto/bcrypt"

	"TCC/src/domain/identity"
)

// BcryptHasher implementa identity.PasswordHasherPort.
type BcryptHasher struct{}

var _ identity.PasswordHasherPort = (*BcryptHasher)(nil)

// Hash gera hash bcrypt do texto plano.
func (BcryptHasher) Hash(plainPassword string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Compare verifica senha contra o hash armazenado.
func (BcryptHasher) Compare(hashedPassword, plainPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword)) == nil
}
