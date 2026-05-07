package config

import (
	"database/sql"
	"time"

	auditintegrity "TCC/src/application/audit_integrity"
	authenticatevoter "TCC/src/application/authenticate_voter"
	castvote "TCC/src/application/cast_vote"
	closeelection "TCC/src/application/close_election_and_tally"
	createelection "TCC/src/application/create_election"
	openelection "TCC/src/application/open_election"
	registervoter "TCC/src/application/register_voter"
	"TCC/src/domain/election"
	"TCC/src/domain/identity"
	"TCC/src/domain/voting"
	cryptoinfra "TCC/src/infrastructure/crypto"
	"TCC/src/infrastructure/persistence/postgres"
	"TCC/src/infrastructure/security"
	timeinfra "TCC/src/infrastructure/time"
)

// LoginThrottle configura bloqueio após senhas incorretas consecutivas (RF02).
type LoginThrottle struct {
	MaxAttempts int
	Lockout     time.Duration
}

// App agrupa casos de uso e dependências para a camada HTTP.
type App struct {
	DB             *sql.DB
	CastVote       *castvote.Handler
	Register       *registervoter.Handler
	Login          *authenticatevoter.Handler
	CreateElection *createelection.Handler
	OpenElection   *openelection.Handler
	CloseElection  *closeelection.Handler
	Audit          *auditintegrity.Handler
	JWTSecret      []byte
	HTTPSecurity   HTTPSecurity
	RefreshTokens  RefreshTokenPort
	RevokedJTI     JTIRevocationPort
	Voters         identity.Repository
	Elections      election.Repository
	Ledger         voting.VoteLedgerPort
}

// NewPostgresApp monta aplicação com persistência PostgreSQL e ledger no mesmo banco.
func NewPostgresApp(db *sql.DB, jwtSecret string) *App {
	sec := LoadHTTPSecurityFromEnv()
	return NewPostgresAppWithLoginThrottle(db, jwtSecret, LoginThrottle{
		MaxAttempts: sec.LoginMaxAttempts,
		Lockout:     sec.LoginLockout,
	})
}

// NewPostgresAppWithLoginThrottle permite ajustar o limitador de login (testes e ambientes específicos).
func NewPostgresAppWithLoginThrottle(db *sql.DB, jwtSecret string, throttle LoginThrottle) *App {
	vr := &postgres.VoterRepository{DB: db}
	er := &postgres.ElectionRepository{DB: db}
	ld := &postgres.VoteLedger{DB: db}
	tr := &postgres.TransactionRunner{DB: db}
	hasher := security.BcryptHasher{}
	sec := LoadHTTPSecurityFromEnv()
	bf := &postgres.LoginBruteforce{DB: db, MaxAttempts: throttle.MaxAttempts, LockDuration: throttle.Lockout}
	limiter := &postgres.LoginBruteforceLimiter{BF: bf}
	rt := &postgres.RefreshTokenStore{DB: db}
	rj := &postgres.RevokedJTIStore{DB: db}
	return &App{
		DB:             db,
		CastVote:       &castvote.Handler{Elections: er, Voters: vr, Ledger: ld, Clock: timeinfra.SystemClock{}, Nonces: cryptoinfra.RandomNonce{}, Tx: tr},
		Register:       &registervoter.Handler{Repo: vr, Hasher: hasher},
		Login:          &authenticatevoter.Handler{Repo: vr, Hasher: hasher, Limiter: limiter},
		CreateElection: &createelection.Handler{Repo: er},
		OpenElection:   &openelection.Handler{Repo: er},
		CloseElection:  &closeelection.Handler{Repo: er},
		Audit:          &auditintegrity.Handler{Ledger: ld},
		JWTSecret:      []byte(jwtSecret),
		HTTPSecurity:   sec,
		RefreshTokens:  rt,
		RevokedJTI:     rj,
		Voters:         vr,
		Elections:      er,
		Ledger:         ld,
	}
}
