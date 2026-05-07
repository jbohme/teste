# Agregados, invariantes e fluxo CastVote

## `Election` (raiz — pacote `election`)

**Invariantes**

- Só existe votação quando o estado é **Aberta** (`Open`) **e** o instante atual está dentro de `ElectionPeriod` (início ≤ agora ≤ fim). `ClockPort` fornece o “agora” testável.
- Candidatos pertencem à eleição; `CandidateID` é estável após criação.
- Transições de estado: `Draft` → `Open` → `Closed` (sem reabrir, salvo evolução futura explícita).

**Comportamento resumido**

- `Open(now)` / `Close()` alteram estado respeitando pré-condições.
- Métodos de consulta (`AcceptsVotesAt`) centralizam a regra “pode receber voto agora?”.

## `VoterAccount` (raiz — pacote `identity`)

**Invariantes**

- Um eleitor só pode registrar **uma participação por `ElectionID`** (voto único por eleição).
- O agregado **não** armazena a escolha de candidato (apoio ao RNF04 no modelo de dados do eleitor).
- Credencial: o domínio trata o segredo como opaco; hashing/algoritmo ficam atrás de `PasswordHasherPort` na aplicação/infra.

**Comportamento resumido**

- `RecordParticipation(electionID)` falha se já houver participação na mesma eleição.

## `BallotCommitment` (objeto de valor / entidade sem ciclo de vida próprio — pacote `voting`)

**Invariantes**

- Campos mínimos para o ledger: `ElectionID`, `CandidateID`, `CommitmentHash`, `CommittedAt`.
- **Proibição explícita** de `VoterID` no tipo (não existe campo).

## Fluxo `CastVote` (camada `application`)

Orquestração recomendada:

1. Carregar `Election` e validar `AcceptsVotesAt(now)`.
2. Carregar `VoterAccount` e validar que ainda **não** há participação na eleição.
3. Construir `BallotCommitment` (hash inclui dados públicos do voto + entropia via `NonceGeneratorPort` / relógio conforme implementação).
4. Persistir `VoteLedgerPort.Append(commitment)`.
5. Persistir `VoterAccount.RecordParticipation(electionID)` + `Save`.

### Falha entre passos 4 e 5

- **Risco**: voto no ledger sem marcação no eleitor → possibilidade de segundo voto do mesmo eleitor se o fluxo for repetido.
- **Mitigações possíveis** (escolher e documentar no TCC): transação única com UoW; **outbox**; ordem invertida só se o ledger suportar idempotência por token — não assumido aqui.
- Para os **fakes em memória** deste repositório, o handler usa `UnitOfWork` em memória que faz commit atômico dos dois repositórios quando ambos estão sob o mesmo trabalho.

## `Tally` / apuração (pacote `tally`)

- Contagem derivada do ledger + lista de candidatos da eleição (somente votos cuja `ElectionID` coincide).
- Pré-condição típica: eleição `Closed` antes de publicar resultado (regra de aplicação configurável).
