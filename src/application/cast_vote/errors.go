package cast_vote

import "errors"

var (
	ErrElectionNotAcceptingVotes = errors.New("eleicao nao esta aceitando votos")
	ErrUnknownCandidate          = errors.New("candidato invalido para esta eleicao")
)
