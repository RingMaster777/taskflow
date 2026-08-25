package db

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// WithTx runs fn inside a transaction against b (usually the pool),
// committing on success and rolling back on error or panic-path return.
func WithTx(ctx context.Context, b Beginner, fn func(pgx.Tx) error) error {
	tx, err := b.Begin(ctx)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

// WithOrgTx runs fn inside a transaction scoped to an organization. It sets
// the app.current_org_id GUC for the transaction's lifetime — this is the
// value the row-level-security policies on tenant-scoped tables compare
// org_id against. set_config with is_local => true is the parameterized
// equivalent of SET LOCAL: the setting disappears when the transaction ends,
// so it can never leak into the next connection that borrows this slot from
// the pool.
//
// Handlers that touch tenant-scoped tables (projects, tasks, comments,
// activity) must go through this helper even though every query also filters
// by org_id — application scoping and RLS are two independent layers.
func WithOrgTx(ctx context.Context, b Beginner, orgID uuid.UUID, fn func(pgx.Tx) error) error {
	return WithTx(ctx, b, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.current_org_id', $1, true)`, orgID.String()); err != nil {
			return err
		}
		return fn(tx)
	})
}
