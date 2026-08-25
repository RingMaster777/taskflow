// Package comments implements task comments.
package comments

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"taskflow/internal/db"
)

// ErrTaskNotFound maps to 404 when commenting on a task outside the org.
var ErrTaskNotFound = errors.New("task not found")

// Comment is a task comment, enriched with author details for display.
type Comment struct {
	ID        uuid.UUID `json:"id"`
	TaskID    uuid.UUID `json:"task_id"`
	UserID    uuid.UUID `json:"user_id"`
	UserName  string    `json:"user_name"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// Store persists comments; methods must run inside db.WithOrgTx (RLS).
type Store struct {
	db db.DBTX
}

// NewStore builds a store over the pool.
func NewStore(pool db.DBTX) *Store { return &Store{db: pool} }

// WithTx returns a copy of the store bound to tx.
func (s *Store) WithTx(tx db.DBTX) *Store { return &Store{db: tx} }

// Create verifies the task exists in the org (RLS makes cross-org tasks
// invisible, so the check fails closed) and inserts the comment.
func (s *Store) Create(ctx context.Context, orgID, taskID, userID uuid.UUID, body string) (*Comment, error) {
	var exists bool
	if err := s.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM tasks WHERE org_id = $1 AND id = $2)`, orgID, taskID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrTaskNotFound
	}

	c := &Comment{}
	err := s.db.QueryRow(ctx, `
		INSERT INTO comments (org_id, task_id, user_id, body)
		VALUES ($1, $2, $3, $4)
		RETURNING id, task_id, user_id, body, created_at`,
		orgID, taskID, userID, body).
		Scan(&c.ID, &c.TaskID, &c.UserID, &c.Body, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// List returns a task's comments oldest-first, with author names.
func (s *Store) List(ctx context.Context, orgID, taskID uuid.UUID, limit, offset int) ([]Comment, error) {
	rows, err := s.db.Query(ctx, `
		SELECT c.id, c.task_id, c.user_id, u.name, c.body, c.created_at
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.org_id = $1 AND c.task_id = $2
		ORDER BY c.created_at
		LIMIT $3 OFFSET $4`, orgID, taskID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Comment{}
	for rows.Next() {
		var c Comment
		if err := rows.Scan(&c.ID, &c.TaskID, &c.UserID, &c.UserName, &c.Body, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}
