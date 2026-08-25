-- Server-side state for refresh tokens. Only SHA-256 hashes are stored;
-- the plaintext token exists solely in the user's httpOnly cookie. Each
-- refresh rotates the token (old row revoked, new row issued). Presenting an
-- already-revoked token is treated as theft and revokes every session for
-- that user (see internal/auth/tokens.go).

CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT UNIQUE NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);
