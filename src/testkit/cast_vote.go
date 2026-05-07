package testkit

import (
	castvote "TCC/src/application/cast_vote"
	"TCC/src/domain/shared"
	"TCC/src/infrastructure/persistence/memory"
)

// MemoryCastVoteStores expõe adaptadores compartilhados com o handler de teste.
type MemoryCastVoteStores struct {
	Voters    *memory.VoterRepository
	Elections *memory.ElectionRepository
	Ledger    *memory.VoteLedger
	Runner    *memory.TransactionRunner
}

// NewMemoryCastVote monta handler CastVote com relógio e nonce injetáveis (evita ciclo com infrastructure/config).
func NewMemoryCastVote(clock shared.ClockPort, nonces shared.NonceGeneratorPort) (*castvote.Handler, *MemoryCastVoteStores) {
	voters := memory.NewVoterRepository()
	elections := memory.NewElectionRepository()
	ledger := memory.NewVoteLedger()
	runner := &memory.TransactionRunner{Voters: voters, Ledger: ledger}
	h := &castvote.Handler{
		Elections: elections,
		Voters:    voters,
		Ledger:    ledger,
		Clock:     clock,
		Nonces:    nonces,
		Tx:        runner,
	}
	return h, &MemoryCastVoteStores{Voters: voters, Elections: elections, Ledger: ledger, Runner: runner}
}
