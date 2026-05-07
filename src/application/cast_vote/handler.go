package cast_vote

import (
	"context"
	"errors"
	"fmt"

	app "TCC/src/application/shared"
	"TCC/src/domain/election"
	"TCC/src/domain/identity"
	"TCC/src/domain/shared"
	"TCC/src/domain/voting"
)

// Handler orquestra unicidade do voto, regras da eleição e registro anônimo no ledger.
type Handler struct {
	Elections election.Repository
	Voters    identity.Repository
	Ledger    voting.VoteLedgerPort
	Clock     shared.ClockPort
	Nonces    shared.NonceGeneratorPort
	Tx        app.TransactionRunner
}

// Handle executa o caso de uso dentro da transação fornecida.
func (h *Handler) Handle(ctx context.Context, cmd Command) error {
	if h.Tx == nil {
		return fmt.Errorf("TransactionRunner obrigatorio")
	}
	return h.Tx.WithinTx(ctx, func(ctx context.Context) error {
		el, err := h.Elections.GetByID(ctx, cmd.ElectionID)
		if err != nil {
			return err
		}
		if !el.AcceptsVotesAt(h.Clock.Now()) {
			return ErrElectionNotAcceptingVotes
		}
		if _, ok := el.Candidates()[cmd.CandidateID]; !ok {
			return ErrUnknownCandidate
		}
		v, err := h.Voters.GetByID(ctx, cmd.VoterID)
		if err != nil {
			return err
		}
		if v.HasParticipated(cmd.ElectionID) {
			return identity.ErrVoteAlreadyRecorded
		}
		nonce, err := h.Nonces.Next()
		if err != nil {
			return err
		}
		commitment := voting.NewBallotCommitment(cmd.ElectionID, cmd.CandidateID, h.Clock.Now(), nonce)
		if _, err := h.Ledger.Append(ctx, commitment); err != nil {
			return err
		}
		if err := v.RecordParticipation(cmd.ElectionID); err != nil {
			return err
		}
		if err := h.Voters.Save(ctx, v); err != nil {
			return err
		}
		return nil
	})
}

// AsApplicationError classifica erros de domínio para camadas externas.
func AsApplicationError(err error) (string, bool) {
	switch {
	case errors.Is(err, identity.ErrVoteAlreadyRecorded):
		return "voto duplicado", true
	case errors.Is(err, ErrElectionNotAcceptingVotes):
		return "eleicao indisponivel", true
	case errors.Is(err, ErrUnknownCandidate):
		return "candidato desconhecido", true
	default:
		return "", false
	}
}
