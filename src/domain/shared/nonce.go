package shared

// NonceGeneratorPort fornece entropia para hashes de compromisso de voto.
type NonceGeneratorPort interface {
	Next() (string, error)
}
