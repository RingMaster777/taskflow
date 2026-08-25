package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"taskflow/internal/db"
	"taskflow/internal/secrets"
)

// Errors surfaced to handlers; each maps to a distinct 401 body so clients
// can tell "log in again" apart from "your session was revoked".
var (
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrTokenReuse          = errors.New("refresh token reuse detected")
)

// RefreshCookieName is the httpOnly cookie carrying the refresh token. Its
// path is limited to /api/auth so it is never sent to any other route.
const RefreshCookieName = "taskflow_refresh"

// TokenStore is the server-side half of refresh tokens. Only SHA-256 hashes
// are persisted; the plaintext exists solely in the user's cookie. Tokens
// rotate on every use, and reuse of a rotated (revoked) token is treated as
// a theft signal that revokes all of the user's sessions.
type TokenStore struct {
	db  db.DBTX
	beg db.Beginner
	ttl time.Duration
}

// NewTokenStore builds a store over the application pool.
func NewTokenStore(pool dbBeginnerDBTX, ttl time.Duration) *TokenStore {
	return &TokenStore{db: pool, beg: pool, ttl: ttl}
}

// dbBeginnerDBTX is satisfied by *pgxpool.Pool: both direct queries and
// transaction begin are needed here.
type dbBeginnerDBTX interface {
	db.DBTX
	db.Beginner
}

// Issue creates and persists a new refresh token for userID, returning the
// plaintext to be set as a cookie.
func (s *TokenStore) Issue(ctx context.Context, userID uuid.UUID) (string, error) {
	plaintext, err := secrets.Token()
	if err != nil {
		return "", err
	}
	_, err = s.db.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, hashToken(plaintext), time.Now().Add(s.ttl),
	)
	if err != nil {
		return "", err
	}
	return plaintext, nil
}

// Rotate consumes a presented refresh token and issues a replacement,
// returning the user ID and the new plaintext token. Consume and issue run
// in one transaction so a crash can't leave the old token alive alongside
// the new one.
func (s *TokenStore) Rotate(ctx context.Context, presented string) (uuid.UUID, string, error) {
	var userID uuid.UUID
	var newToken string
	err := db.WithTx(ctx, s.beg, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE refresh_tokens
			SET revoked_at = now()
			WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()
			RETURNING user_id`, hashToken(presented)).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return s.classifyAndRevoke(ctx, tx, presented)
		}
		if err != nil {
			return err
		}
		if newToken, err = issueInTx(ctx, tx, userID, s.ttl); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return uuid.Nil, "", err
	}
	return userID, newToken, nil
}

// classifyAndRevoke runs when the consuming UPDATE matched nothing: the
// token is unknown (plain invalid) or known-but-consumed/expired. A known
// token being replayed means the cookie was copied — revoke every live
// session for that user as a compromise response.
func (s *TokenStore) classifyAndRevoke(ctx context.Context, tx pgx.Tx, presented string) error {
	var owner uuid.UUID
	err := tx.QueryRow(ctx,
		`SELECT user_id FROM refresh_tokens WHERE token_hash = $1`, hashToken(presented)).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidRefreshToken
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, owner); err != nil {
		return err
	}
	return ErrTokenReuse
}

// Revoke invalidates a single presented token (logout).
func (s *TokenStore) Revoke(ctx context.Context, presented string) {
	_, _ = s.db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`,
		hashToken(presented))
}

// PurgeExpired removes expired rows; called opportunistically on login.
func (s *TokenStore) PurgeExpired(ctx context.Context) {
	_, _ = s.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE expires_at < now()`)
}

func issueInTx(ctx context.Context, tx pgx.Tx, userID uuid.UUID, ttl time.Duration) (string, error) {
	plaintext, err := secrets.Token()
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, hashToken(plaintext), time.Now().Add(ttl)); err != nil {
		return "", err
	}
	return plaintext, nil
}

// hashToken maps a plaintext token to its stored form. SHA-256 (not bcrypt)
// is deliberate: the token is 256 bits of uniformly random data, so
// brute-force is infeasible and the cheap hash keeps rotation fast.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
