// Package tasks implements the task domain: Kanban-backed CRUD with status,
// assignee, and due-date handling, plus filters and pagination.
package tasks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"taskflow/internal/db"
)

// Kanban statuses (tasks.status CHECK).
const (
	StatusTodo       = "todo"
	StatusInProgress = "in_progress"
	StatusDone       = "done"
)

// ErrTaskNotFound and ErrProjectNotFound map to 404; ErrAssigneeNotMember
// means the assignee has no membership in the org (422).
var (
	ErrTaskNotFound      = errors.New("task not found")
	ErrProjectNotFound   = errors.New("project not found")
	ErrAssigneeNotMember = errors.New("assignee is not a member of this organization")
)

// Task is a tenant-scoped task record.
type Task struct {
	ID          uuid.UUID  `json:"id"`
	ProjectID   uuid.UUID  `json:"project_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Status      string     `json:"status"`
	AssigneeID  *uuid.UUID `json:"assignee_id"`
	DueDate     *time.Time `json:"due_date"`
	CreatedBy   uuid.UUID  `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Patch carries explicit presence for each updatable column.
type Patch struct {
	SetTitle       bool
	Title          string
	SetDescription bool
	Description    *string
	SetStatus      bool
	Status         string
	SetAssignee    bool
	AssigneeID     *uuid.UUID
	SetDueDate     bool
	DueDate        *time.Time
}

// Filter narrows a task listing; zero values mean "no filter".
type Filter struct {
	Status     string
	AssigneeID *uuid.UUID
}

// Store persists tasks. With row-level security enabled, every method must
// run inside db.WithOrgTx — handlers own that responsibility.
type Store struct {
	db db.DBTX
}

// NewStore builds a store over the pool.
func NewStore(pool db.DBTX) *Store { return &Store{db: pool} }

// WithTx returns a copy of the store bound to tx.
func (s *Store) WithTx(tx db.DBTX) *Store { return &Store{db: tx} }

// Create inserts a task after verifying the project belongs to the org and
// the assignee (when set) is an org member.
func (s *Store) Create(ctx context.Context, orgID, projectID uuid.UUID, title string, description *string, status string, assignee *uuid.UUID, due *time.Time, userID uuid.UUID) (*Task, error) {
	if err := s.ensureProject(ctx, orgID, projectID); err != nil {
		return nil, err
	}
	if assignee != nil {
		if err := s.ensureMember(ctx, orgID, *assignee); err != nil {
			return nil, err
		}
	}

	t := &Task{}
	err := s.db.QueryRow(ctx, `
		INSERT INTO tasks (org_id, project_id, title, description, status, assignee_id, due_date, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, project_id, title, description, status, assignee_id, due_date, created_by, created_at, updated_at`,
		orgID, projectID, title, description, status, assignee, due, userID).
		Scan(&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.AssigneeID, &t.DueDate, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// Get fetches one task, org-scoped.
func (s *Store) Get(ctx context.Context, orgID, taskID uuid.UUID) (*Task, error) {
	t := &Task{}
	err := s.db.QueryRow(ctx, taskColumns+` WHERE org_id = $1 AND id = $2`, orgID, taskID).
		Scan(&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.AssigneeID, &t.DueDate, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// List returns the project's tasks, optionally filtered and paginated.
// Unknown projects yield ErrProjectNotFound (the board 404s, not empties).
func (s *Store) List(ctx context.Context, orgID, projectID uuid.UUID, filter Filter, limit, offset int) ([]Task, error) {
	if err := s.ensureProject(ctx, orgID, projectID); err != nil {
		return nil, err
	}
	query := taskColumns + ` WHERE org_id = $1 AND project_id = $2`
	args := []any{orgID, projectID}
	if filter.Status != "" {
		args = append(args, filter.Status)
		query += fmt.Sprintf(` AND status = $%d`, len(args))
	}
	if filter.AssigneeID != nil {
		args = append(args, *filter.AssigneeID)
		query += fmt.Sprintf(` AND assignee_id = $%d`, len(args))
	}
	args = append(args, limit, offset)
	query += fmt.Sprintf(` ORDER BY created_at, id LIMIT $%d OFFSET $%d`, len(args)-1, len(args))

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Task{}
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.AssigneeID, &t.DueDate, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// Update applies a patch and returns the updated row, refreshing updated_at.
func (s *Store) Update(ctx context.Context, orgID, taskID uuid.UUID, patch Patch) (*Task, error) {
	sets := []string{`updated_at = now()`}
	args := []any{orgID, taskID}
	if patch.SetTitle {
		args = append(args, patch.Title)
		sets = append(sets, fmt.Sprintf("title = $%d", len(args)))
	}
	if patch.SetDescription {
		args = append(args, patch.Description)
		sets = append(sets, fmt.Sprintf("description = $%d", len(args)))
	}
	if patch.SetStatus {
		args = append(args, patch.Status)
		sets = append(sets, fmt.Sprintf("status = $%d", len(args)))
	}
	if patch.SetAssignee {
		if patch.AssigneeID != nil {
			if err := s.ensureMember(ctx, orgID, *patch.AssigneeID); err != nil {
				return nil, err
			}
		}
		args = append(args, patch.AssigneeID)
		sets = append(sets, fmt.Sprintf("assignee_id = $%d", len(args)))
	}
	if patch.SetDueDate {
		args = append(args, patch.DueDate)
		sets = append(sets, fmt.Sprintf("due_date = $%d", len(args)))
	}

	t := &Task{}
	err := s.db.QueryRow(ctx, `
		UPDATE tasks SET `+strings.Join(sets, ", ")+`
		WHERE org_id = $1 AND id = $2
		RETURNING id, project_id, title, description, status, assignee_id, due_date, created_by, created_at, updated_at`, args...).
		Scan(&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.AssigneeID, &t.DueDate, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// Delete removes a task.
func (s *Store) Delete(ctx context.Context, orgID, taskID uuid.UUID) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM tasks WHERE org_id = $1 AND id = $2`, orgID, taskID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrTaskNotFound
	}
	return nil
}

const taskColumns = `
	SELECT id, project_id, title, description, status, assignee_id, due_date, created_by, created_at, updated_at
	FROM tasks`

// ensureProject verifies the project exists in this org.
func (s *Store) ensureProject(ctx context.Context, orgID, projectID uuid.UUID) error {
	var exists bool
	if err := s.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM projects WHERE org_id = $1 AND id = $2)`, orgID, projectID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrProjectNotFound
	}
	return nil
}

// ensureMember verifies a user belongs to the org before being assigned.
// Memberships carry no RLS (they're user-scoped, not org-secret), so this
// reads the same inside or outside an org transaction.
func (s *Store) ensureMember(ctx context.Context, orgID, userID uuid.UUID) error {
	var exists bool
	if err := s.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM memberships WHERE org_id = $1 AND user_id = $2)`, orgID, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrAssigneeNotMember
	}
	return nil
}
