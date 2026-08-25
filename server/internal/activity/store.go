// Package activity records and serves the per-org audit trail ("Alice moved
// Task X to Done"). Entries are written inside the same transaction as the
// mutation they describe, so the log can never disagree with the data.
package activity

import (
	"context"
	"time"

	"github.com/google/uuid"

	"taskflow/internal/db"
)

// Entity types (activity_log.entity_type CHECK).
const (
	EntityTask    = "task"
	EntityProject = "project"
	EntityMember  = "membership"
)

// Actions (activity_log.action CHECK).
const (
	ActionCreated       = "created"
	ActionUpdated       = "updated"
	ActionStatusChanged = "status_changed"
	ActionDeleted       = "deleted"
	ActionArchived      = "archived"
	ActionUnarchived    = "unarchived"
)

// Entry is one activity record, enriched with the actor's name for display.
type Entry struct {
	ID         uuid.UUID `json:"id"`
	ActorID    uuid.UUID `json:"actor_id"`
	ActorName  string    `json:"actor_name"`
	EntityType string    `json:"entity_type"`
	EntityID   uuid.UUID `json:"entity_id"`
	Action     string    `json:"action"`
	Metadata   *string   `json:"metadata,omitempty"` // raw JSONB, rendered as-is
	CreatedAt  time.Time `json:"created_at"`
}

// Store writes and reads activity. Record is always called with a
// transaction-bound store (see WithTx); List uses the pool.
type Store struct {
	db db.DBTX
}

// NewStore builds a store over the pool.
func NewStore(pool db.DBTX) *Store { return &Store{db: pool} }

// WithTx returns a copy of the store bound to tx.
func (s *Store) WithTx(tx db.DBTX) *Store { return &Store{db: tx} }

// Record appends one activity entry. metadata may be nil; otherwise it must
// be JSON-marshalable (it is stored as JSONB verbatim).
func (s *Store) Record(ctx context.Context, orgID, actorID uuid.UUID, entityType, action string, entityID uuid.UUID, metadata map[string]any) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO activity_log (org_id, actor_id, entity_type, entity_id, action, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		orgID, actorID, entityType, entityID, action, metadata)
	return err
}

// List returns the org's activity, newest first.
func (s *Store) List(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]Entry, error) {
	rows, err := s.db.Query(ctx, `
		SELECT a.id, a.actor_id, u.name, a.entity_type, a.entity_id, a.action, a.metadata::text, a.created_at
		FROM activity_log a
		JOIN users u ON u.id = a.actor_id
		WHERE a.org_id = $1
		ORDER BY a.created_at DESC
		LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.ActorID, &e.ActorName, &e.EntityType, &e.EntityID, &e.Action, &e.Metadata, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
