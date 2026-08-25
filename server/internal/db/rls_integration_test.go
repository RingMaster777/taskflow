package db

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestRLSTenantIsolation proves tenant isolation holds at the database layer,
// independent of application WHERE clauses. It connects as the restricted
// taskflow_app role (same DATABASE_URL the API uses — table owners bypass
// RLS, so testing as the owner would prove nothing) and checks that:
//
//  1. an org-scoped transaction can read and write its own org's rows,
//  2. another org's transaction sees zero of those rows,
//  3. a transaction with NO org GUC set sees zero rows (unset ≠ match-all),
//  4. a cross-org INSERT is rejected by the policy, not by app code.
//
// Skipped unless TASKFLOW_TEST_DATABASE_URL is set (point it at the app-role
// DATABASE_URL after `go run ./cmd/api -migrate`).
func TestRLSTenantIsolation(t *testing.T) {
	databaseURL := os.Getenv("TASKFLOW_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TASKFLOW_TEST_DATABASE_URL not set — skipping RLS integration test")
	}
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}

	ctx := context.Background()
	pool, err := NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	// Seed two orgs and one user (none of these tables carry RLS).
	userID := uuid.New()
	orgA, orgB := uuid.New(), uuid.New()
	seed := []string{
		`INSERT INTO users (id, email, password_hash, name) VALUES ($1, $2, 'x', 'RLS Test')`,
		`INSERT INTO organizations (id, name, slug) VALUES ($1, 'RLS Org A', $2), ($3, 'RLS Org B', $4)`,
	}
	if _, err := pool.Exec(ctx, seed[0], userID, "rls-test-"+userID.String()+"@example.com"); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := pool.Exec(ctx, seed[1],
		orgA, "rls-org-"+orgA.String()[:8], orgB, "rls-org-"+orgB.String()[:8]); err != nil {
		t.Fatalf("seed orgs: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM organizations WHERE id IN ($1, $2)`, orgA, orgB)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	})

	// 1. Org A's transaction creates a project and a task.
	var projectID, taskID uuid.UUID
	err = WithOrgTx(ctx, pool, orgA, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO projects (org_id, name, created_by) VALUES ($1, 'RLS Probe', $2) RETURNING id`,
			orgA, userID).Scan(&projectID); err != nil {
			return err
		}
		return tx.QueryRow(ctx,
			`INSERT INTO tasks (org_id, project_id, title, created_by) VALUES ($1, $2, 'probe', $3) RETURNING id`,
			orgA, projectID, userID).Scan(&taskID)
	})
	if err != nil {
		t.Fatalf("org A insert: %v", err)
	}

	// 2. Org B's transaction must see nothing of org A's.
	err = WithOrgTx(ctx, pool, orgB, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM projects WHERE id = $1`, projectID).Scan(&n); err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("org B sees org A's project: %d rows", n)
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM tasks WHERE id = $1`, taskID).Scan(&n); err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("org B sees org A's task: %d rows", n)
		}

		// 4. Cross-org write: inserting a task that claims org A from org B's
		// transaction must fail with an RLS policy violation (SQLSTATE 42501).
		_, err := tx.Exec(ctx,
			`INSERT INTO tasks (org_id, project_id, title, created_by) VALUES ($1, $2, 'evil', $3)`,
			orgA, projectID, userID)
		var pgErr *pgconn.PgError
		switch {
		case err == nil:
			t.Error("cross-org INSERT accepted — RLS failed to block it")
		case !errors.As(err, &pgErr) || pgErr.Code != "42501":
			t.Errorf("cross-org INSERT failed with unexpected error: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("org B tx: %v", err)
	}

	// 3. No GUC at all (plain pooled query, no WithOrgTx): zero rows — the
	// NULLIF pattern means "unset" matches nothing instead of erroring.
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM tasks WHERE id = $1`, taskID).Scan(&n); err != nil {
		t.Fatalf("no-guc read: %v", err)
	}
	if n != 0 {
		t.Errorf("connection without org GUC sees the task: %d rows", n)
	}

	// Sanity: org A still sees exactly its own row.
	err = WithOrgTx(ctx, pool, orgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM tasks WHERE id = $1`, taskID).Scan(&n)
	})
	if err != nil {
		t.Fatalf("org A re-read: %v", err)
	}
	if n != 1 {
		t.Errorf("org A sees %d rows, want 1", n)
	}
}
