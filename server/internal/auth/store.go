package auth

import (
	"context"
	"time"

	"github.com/google/uuid"

	"taskflow/internal/db"
)

// User is an account record. PasswordHash never leaves the process: it is
// excluded from JSON and only login/signup populate it.
type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

// UserStore persists users. Methods run standalone or inside a caller's
// transaction via WithTx.
type UserStore struct {
	db db.DBTX
}

// NewUserStore builds a store over the pool.
func NewUserStore(pool db.DBTX) *UserStore { return &UserStore{db: pool} }

// WithTx returns a copy of the store bound to tx.
func (s *UserStore) WithTx(tx db.DBTX) *UserStore { return &UserStore{db: tx} }

// Create inserts a user and returns it with server-assigned fields.
func (s *UserStore) Create(ctx context.Context, email, passwordHash, name string) (*User, error) {
	u := &User{}
	err := s.db.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, name) VALUES ($1, $2, $3)
		RETURNING id, email, password_hash, name, created_at`,
		email, passwordHash, name).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// ByEmail fetches a user by email; pgx.ErrNoRows means no such account.
func (s *UserStore) ByEmail(ctx context.Context, email string) (*User, error) {
	u := &User{}
	err := s.db.QueryRow(ctx, `
		SELECT id, email, password_hash, name, created_at FROM users WHERE email = $1`,
		email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// ByID fetches a user by ID; pgx.ErrNoRows means no such account.
func (s *UserStore) ByID(ctx context.Context, id uuid.UUID) (*User, error) {
	u := &User{}
	err := s.db.QueryRow(ctx, `
		SELECT id, email, password_hash, name, created_at FROM users WHERE id = $1`,
		id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}
