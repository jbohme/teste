package authenticate_voter

// Command credenciais de login.
type Command struct {
	InstitutionalID   string
	PasswordPlaintext string
}
