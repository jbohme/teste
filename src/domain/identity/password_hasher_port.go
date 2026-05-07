package identity

// PasswordHasherPort abstrai o algoritmo de hash de senha (implementação na infraestrutura).
type PasswordHasherPort interface {
	Hash(plainPassword string) (string, error)
	Compare(hashedPassword, plainPassword string) bool
}
