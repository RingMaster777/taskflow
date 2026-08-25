// Package db owns database connectivity: the application connection pool,
// the migration runner, and the transaction helpers every store shares.
package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"taskflow/migrations"
)

// DBTX is the subset of pgx used by stores. Both *pgxpool.Pool and pgx.Tx
// satisfy it, so every store method can run standalone or inside a
// transaction (see Store.WithTx in each domain package).
type DBTX interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// Beginner is implemented by *pgxpool.Pool (and by pgx.Tx, which begins
// savepoints), which is what the WithTx helpers need.
type Beginner interface {
	Begin(context.Context) (pgx.Tx, error)
}

// NewPool opens the application pool. It must connect as the restricted
// taskflow_app role: that role owns no tables and cannot bypass row-level
// security, so tenant isolation at the database layer actually applies to
// application queries. Schema changes go through Migrate instead.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("db: create pool: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: ping database: %w", err)
	}
	return pool, nil
}

// Migrate applies all pending migrations using the owner connection string
// (MIGRATE_DATABASE_URL), embedded in the binary so `go run ./cmd/api
// -migrate` works without the golang-migrate CLI.
func Migrate(migrateDatabaseURL string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("db: load migrations: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, pgxURL(migrateDatabaseURL))
	if err != nil {
		return fmt.Errorf("db: init migrate: %w", err)
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("db: apply migrations: %w", err)
	}
	return nil
}

// pgxURL rewrites a postgres:// URL to the pgx5:// scheme that
// golang-migrate's database/pgx/v5 driver registers under. The driver parses
// the URL, swaps the scheme back to postgres, and hands it to database/sql —
// so only the leading scheme changes.
func pgxURL(u string) string {
	return strings.Replace(u, "postgres://", "pgx5://", 1)
}
