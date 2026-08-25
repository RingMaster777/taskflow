// Package orgs implements the tenant domain: organizations, memberships,
// members, and token-based invitations.
package orgs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"taskflow/internal/db"
)

var (
	// ErrNotMember means no membership row exists for the (org, user) pair;
	// middleware maps it to 404 to avoid leaking org existence.
	ErrNotMember = errors.New("user is not a member of this organization")
	// ErrInvitePending means an unaccepted invite for the same email already
	// exists; handlers map it to 409.
	ErrInvitePending = errors.New("an invite for this email is already pending")
)

// Org is a tenant record.
type Org struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	PlanTier  string    `json:"plan_tier"`
	CreatedAt time.Time `json:"created_at"`
}

// OrgWithRole is an org as seen by one member.
type OrgWithRole struct {
	Org
	Role string `json:"role"`
}

// Member is a membership row joined with user details.
type Member struct {
	UserID   uuid.UUID `json:"user_id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

// Invite is an invitation as rendered in API responses. The raw token is
// intentionally excluded everywhere except the create-invite response.
type Invite struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// inviteRecord is the full database row, used internally by the accept flow.
type inviteRecord struct {
	Invite
	OrgID      uuid.UUID
	Token      string
	AcceptedAt *time.Time
}

// Store persists org-domain data. Methods run standalone or inside a
// caller's transaction via WithTx.
type Store struct {
	db db.DBTX
}

// NewStore builds a store over the pool.
func NewStore(pool db.DBTX) *Store { return &Store{db: pool} }

// WithTx returns a copy of the store bound to tx.
func (s *Store) WithTx(tx db.DBTX) *Store { return &Store{db: tx} }

// CreateWithOwner inserts an organization plus the creator's owner
// membership. Must run inside the same transaction as user creation during
// signup so an account is never left without its org.
func (s *Store) CreateWithOwner(ctx context.Context, name string, ownerID uuid.UUID) (*Org, error) {
	slug, err := s.nextSlug(ctx, slugify(name))
	if err != nil {
		return nil, err
	}
	org := &Org{}
	err = s.db.QueryRow(ctx, `
		INSERT INTO organizations (name, slug) VALUES ($1, $2)
		RETURNING id, name, slug, plan_tier, created_at`,
		name, slug).Scan(&org.ID, &org.Name, &org.Slug, &org.PlanTier, &org.CreatedAt)
	if err != nil {
		return nil, err
	}
	if _, err := s.db.Exec(ctx, `
		INSERT INTO memberships (org_id, user_id, role) VALUES ($1, $2, 'owner')`,
		org.ID, ownerID); err != nil {
		return nil, err
	}
	return org, nil
}

// nextSlug finds an unused slug derived from base, appending -2, -3, ...
// The UNIQUE constraint on slug remains the backstop if two signups race.
func (s *Store) nextSlug(ctx context.Context, base string) (string, error) {
	if base == "" {
		return "", errors.New("orgs: slug derived from name is empty")
	}
	slug := base
	for i := 2; i < 100; i++ {
		var exists bool
		if err := s.db.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM organizations WHERE slug = $1)`, slug).Scan(&exists); err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
	return "", errors.New("orgs: could not derive a unique slug")
}

// GetMembership returns the user's role in the org, or ErrNotMember.
func (s *Store) GetMembership(ctx context.Context, orgID, userID uuid.UUID) (string, error) {
	var role string
	err := s.db.QueryRow(ctx, `
		SELECT role FROM memberships WHERE org_id = $1 AND user_id = $2`,
		orgID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotMember
	}
	return role, err
}

// GetOrg fetches one organization by ID; pgx.ErrNoRows if unknown.
func (s *Store) GetOrg(ctx context.Context, id uuid.UUID) (*Org, error) {
	org := &Org{}
	err := s.db.QueryRow(ctx, `
		SELECT id, name, slug, plan_tier, created_at FROM organizations WHERE id = $1`,
		id).Scan(&org.ID, &org.Name, &org.Slug, &org.PlanTier, &org.CreatedAt)
	if err != nil {
		return nil, err
	}
	return org, nil
}

// ListForUser returns every org the user belongs to, with their role.
func (s *Store) ListForUser(ctx context.Context, userID uuid.UUID) ([]OrgWithRole, error) {
	rows, err := s.db.Query(ctx, `
		SELECT o.id, o.name, o.slug, o.plan_tier, o.created_at, m.role
		FROM organizations o
		JOIN memberships m ON m.org_id = o.id
		WHERE m.user_id = $1
		ORDER BY o.created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orgs := []OrgWithRole{}
	for rows.Next() {
		var o OrgWithRole
		if err := rows.Scan(&o.ID, &o.Name, &o.Slug, &o.PlanTier, &o.CreatedAt, &o.Role); err != nil {
			return nil, err
		}
		orgs = append(orgs, o)
	}
	return orgs, rows.Err()
}

// ListMembers returns all members of an org with user details.
func (s *Store) ListMembers(ctx context.Context, orgID uuid.UUID) ([]Member, error) {
	rows, err := s.db.Query(ctx, `
		SELECT m.user_id, u.name, u.email, m.role, m.created_at
		FROM memberships m
		JOIN users u ON u.id = m.user_id
		WHERE m.org_id = $1
		ORDER BY m.created_at`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []Member{}
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.UserID, &m.Name, &m.Email, &m.Role, &m.JoinedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

// CreateInvite inserts a pending invite; ErrInvitePending if one already
// waits for the same email.
func (s *Store) CreateInvite(ctx context.Context, orgID uuid.UUID, email, role, token string, expiresAt time.Time) (*Invite, error) {
	var pending bool
	if err := s.db.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM invites
		              WHERE org_id = $1 AND email = $2 AND accepted_at IS NULL)`,
		orgID, email).Scan(&pending); err != nil {
		return nil, err
	}
	if pending {
		return nil, ErrInvitePending
	}

	inv := &Invite{}
	err := s.db.QueryRow(ctx, `
		INSERT INTO invites (org_id, email, role, token, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, email, role, expires_at, created_at`,
		orgID, email, role, token, expiresAt).
		Scan(&inv.ID, &inv.Email, &inv.Role, &inv.ExpiresAt, &inv.CreatedAt)
	if err != nil {
		return nil, err
	}
	return inv, nil
}

// ListPendingInvites returns unaccepted invites for an org, oldest first.
func (s *Store) ListPendingInvites(ctx context.Context, orgID uuid.UUID) ([]Invite, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, email, role, expires_at, created_at
		FROM invites
		WHERE org_id = $1 AND accepted_at IS NULL AND expires_at > now()
		ORDER BY created_at`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	invites := []Invite{}
	for rows.Next() {
		var inv Invite
		if err := rows.Scan(&inv.ID, &inv.Email, &inv.Role, &inv.ExpiresAt, &inv.CreatedAt); err != nil {
			return nil, err
		}
		invites = append(invites, inv)
	}
	return invites, rows.Err()
}

// InviteByToken loads the full invite row for an accept attempt;
// pgx.ErrNoRows if the token is unknown.
func (s *Store) InviteByToken(ctx context.Context, token string) (*inviteRecord, error) {
	inv := &inviteRecord{}
	err := s.db.QueryRow(ctx, `
		SELECT id, org_id, email, role, token, expires_at, accepted_at, created_at
		FROM invites WHERE token = $1`, token).
		Scan(&inv.ID, &inv.OrgID, &inv.Email, &inv.Role, &inv.Token, &inv.ExpiresAt, &inv.AcceptedAt, &inv.CreatedAt)
	if err != nil {
		return nil, err
	}
	return inv, nil
}

// CreateMembership adds a user to an org; re-accepting an invite is a no-op.
func (s *Store) CreateMembership(ctx context.Context, orgID, userID uuid.UUID, role string) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO memberships (org_id, user_id, role) VALUES ($1, $2, $3)
		ON CONFLICT (org_id, user_id) DO NOTHING`,
		orgID, userID, role)
	return err
}

// MarkInviteAccepted stamps accepted_at; the WHERE clause makes a raced
// double-accept a no-op instead of an error.
func (s *Store) MarkInviteAccepted(ctx context.Context, inviteID uuid.UUID) error {
	_, err := s.db.Exec(ctx,
		`UPDATE invites SET accepted_at = now() WHERE id = $1 AND accepted_at IS NULL`, inviteID)
	return err
}

// UserEmailByID fetches a user's email (invite email-match check).
func (s *Store) UserEmailByID(ctx context.Context, userID uuid.UUID) (string, error) {
	var email string
	err := s.db.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, userID).Scan(&email)
	return email, err
}
