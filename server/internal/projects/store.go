// Package projects implements the project domain: create/edit/archive/
// delete projects within an organization.
package projects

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

// ErrProjectNotFound means no project with that ID in the org; handlers map
// it to 404.
var ErrProjectNotFound = errors.New("project not found")

// Project is a tenant-scoped project record.
type Project struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Archived    bool      `json:"archived"`
	CreatedBy   uuid.UUID `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

// Patch carries explicit presence for each updatable column: SetX false
// means "leave unchanged", a nil pointer means "clear the value".
type Patch struct {
	SetName        bool
	Name           string
	SetDescription bool
	Description    *string
	SetArchived    bool
	Archived       bool
}

// Store persists projects. With row-level security enabled, every method
// must run inside db.WithOrgTx — handlers own that responsibility.
type Store struct {
	db db.DBTX
}

// NewStore builds a store over the pool.
func NewStore(pool db.DBTX) *Store { return &Store{db: pool} }

// WithTx returns a copy of the store bound to tx.
func (s *Store) WithTx(tx db.DBTX) *Store { return &Store{db: tx} }

// Create inserts a project and returns it with server-assigned fields.
func (s *Store) Create(ctx context.Context, orgID uuid.UUID, name string, description *string, userID uuid.UUID) (*Project, error) {
	p := &Project{}
	err := s.db.QueryRow(ctx, `
		INSERT INTO projects (org_id, name, description, created_by)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, description, archived, created_by, created_at`,
		orgID, name, description, userID).
		Scan(&p.ID, &p.Name, &p.Description, &p.Archived, &p.CreatedBy, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// Get fetches one project, org-scoped; ErrProjectNotFound otherwise.
func (s *Store) Get(ctx context.Context, orgID, projectID uuid.UUID) (*Project, error) {
	p := &Project{}
	err := s.db.QueryRow(ctx, `
		SELECT id, name, description, archived, created_by, created_at
		FROM projects WHERE org_id = $1 AND id = $2`,
		orgID, projectID).
		Scan(&p.ID, &p.Name, &p.Description, &p.Archived, &p.CreatedBy, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrProjectNotFound
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// List returns the org's projects, unarchived first unless includeArchived.
func (s *Store) List(ctx context.Context, orgID uuid.UUID, includeArchived bool) ([]Project, error) {
	query := `
		SELECT id, name, description, archived, created_by, created_at
		FROM projects WHERE org_id = $1`
	if !includeArchived {
		query += ` AND archived = false`
	}
	query += ` ORDER BY archived, created_at`

	rows, err := s.db.Query(ctx, query, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Project{}
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Archived, &p.CreatedBy, &p.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// Update applies a patch and returns the updated row. The WHERE org_id is
// belt-and-braces: the transaction's RLS policy already enforces it.
func (s *Store) Update(ctx context.Context, orgID, projectID uuid.UUID, patch Patch) (*Project, error) {
	if !patch.SetName && !patch.SetDescription && !patch.SetArchived {
		return nil, errors.New("projects: empty patch")
	}

	sets := []string{}
	args := []any{orgID, projectID}
	if patch.SetName {
		args = append(args, patch.Name)
		sets = append(sets, fmt.Sprintf("name = $%d", len(args)))
	}
	if patch.SetDescription {
		args = append(args, patch.Description)
		sets = append(sets, fmt.Sprintf("description = $%d", len(args)))
	}
	if patch.SetArchived {
		args = append(args, patch.Archived)
		sets = append(sets, fmt.Sprintf("archived = $%d", len(args)))
	}

	p := &Project{}
	err := s.db.QueryRow(ctx, `
		UPDATE projects SET `+strings.Join(sets, ", ")+`
		WHERE org_id = $1 AND id = $2
		RETURNING id, name, description, archived, created_by, created_at`, args...).
		Scan(&p.ID, &p.Name, &p.Description, &p.Archived, &p.CreatedBy, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrProjectNotFound
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// Delete removes a project; its tasks and comments cascade.
func (s *Store) Delete(ctx context.Context, orgID, projectID uuid.UUID) error {
	tag, err := s.db.Exec(ctx,
		`DELETE FROM projects WHERE org_id = $1 AND id = $2`, orgID, projectID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProjectNotFound
	}
	return nil
}
