package cryptoinfra

import (
	"crypto/rand"
	"encoding/hex"

	"TCC/src/domain/shared"
)

// RandomNonce implementa shared.NonceGeneratorPort com bytes criptograficamente seguros.
type RandomNonce struct{}

// Next gera um nonce hexadecimal.
func (RandomNonce) Next() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

var _ shared.NonceGeneratorPort = RandomNonce{}
