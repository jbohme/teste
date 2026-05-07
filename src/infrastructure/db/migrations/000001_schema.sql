CREATE TABLE voters (
    id TEXT PRIMARY KEY,
    institutional_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('voter', 'admin'))
);

CREATE TABLE elections (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    state INT NOT NULL,
    next_cand_seq INT NOT NULL DEFAULT 0
);

CREATE TABLE candidates (
    election_id TEXT NOT NULL REFERENCES elections (id) ON DELETE CASCADE,
    candidate_id TEXT NOT NULL,
    name TEXT NOT NULL,
    seq INT NOT NULL,
    PRIMARY KEY (election_id, candidate_id)
);

CREATE TABLE voter_participation (
    voter_id TEXT NOT NULL REFERENCES voters (id) ON DELETE CASCADE,
    election_id TEXT NOT NULL REFERENCES elections (id) ON DELETE CASCADE,
    PRIMARY KEY (voter_id, election_id)
);

CREATE TABLE ledger_entries (
    id BIGSERIAL PRIMARY KEY,
    prev_hash TEXT NOT NULL,
    record_hash TEXT NOT NULL,
    election_id TEXT NOT NULL,
    candidate_id TEXT NOT NULL,
    commitment_hash TEXT NOT NULL,
    committed_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_ledger_election ON ledger_entries (election_id);
