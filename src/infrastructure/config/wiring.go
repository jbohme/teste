package config

import (
	castvote "TCC/src/application/cast_vote"
	"TCC/src/infrastructure/crypto"
	"TCC/src/infrastructure/persistence/memory"
	timeinfra "TCC/src/infrastructure/time"
)

// MemoryWiring agrupa adaptadores em memória e o handler de voto (composition root simplificado).
type MemoryWiring struct {
	Voters    *memory.VoterRepository
	Elections *memory.ElectionRepository
	Ledger    *memory.VoteLedger
	Runner    *memory.TransactionRunner
	CastVote  *castvote.Handler
}

// NewMemoryWiring monta dependências padrão para desenvolvimento e testes de integração leves.
func NewMemoryWiring() *MemoryWiring {
	voters := memory.NewVoterRepository()
	elections := memory.NewElectionRepository()
	ledger := memory.NewVoteLedger()
	runner := &memory.TransactionRunner{Voters: voters, Ledger: ledger}
	h := &castvote.Handler{
		Elections: elections,
		Voters:    voters,
		Ledger:    ledger,
		Clock:     timeinfra.SystemClock{},
		Nonces:    cryptoinfra.RandomNonce{},
		Tx:        runner,
	}
	return &MemoryWiring{
		Voters:    voters,
		Elections: elections,
		Ledger:    ledger,
		Runner:    runner,
		CastVote:  h,
	}
}
