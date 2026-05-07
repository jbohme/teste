-- RF02: brute-force por (institutional_id, IP), refresh tokens e revogação de JTI (logout).

CREATE TABLE login_bruteforce (
    institutional_id TEXT NOT NULL,
    client_ip TEXT NOT NULL,
    failed_count INT NOT NULL DEFAULT 0,
    locked_until TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (institutional_id, client_ip)
);

CREATE INDEX idx_login_bruteforce_locked ON login_bruteforce (locked_until)
WHERE
    locked_until IS NOT NULL;

CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    voter_id TEXT NOT NULL REFERENCES voters (id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_refresh_tokens_voter ON refresh_tokens (voter_id);

CREATE TABLE revoked_jti (
    jti TEXT PRIMARY KEY,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_revoked_jti_expires ON revoked_jti (expires_at);
