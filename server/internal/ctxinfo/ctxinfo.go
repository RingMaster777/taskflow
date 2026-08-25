// Package ctxinfo carries request-scoped identity (authenticated user,
// resolved organization, role) between middleware and handlers. It lives in
// its own package so middleware, auth, and domain handlers can share it
// without import cycles.
package ctxinfo

import (
	"context"

	"github.com/google/uuid"
)

type ctxKey int

const (
	keyUserID ctxKey = iota
	keyOrgID
	keyRole
)

// Role names, mirroring the memberships.role CHECK constraint.
const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

// roleRank orders roles for minimum-role checks: owner satisfies admin
// requirements, admin satisfies member requirements.
var roleRank = map[string]int{
	RoleMember: 0,
	RoleAdmin:  1,
	RoleOwner:  2,
}

// RoleIsAtLeast reports whether role meets the min requirement. Unknown
// roles satisfy nothing.
func RoleIsAtLeast(role, min string) bool {
	r, ok := roleRank[role]
	if !ok {
		return false
	}
	return r >= roleRank[min]
}

// WithUserID attaches an authenticated user to the context.
func WithUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, keyUserID, id)
}

// UserID returns the authenticated user, if middleware ran.
func UserID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(keyUserID).(uuid.UUID)
	return id, ok
}

// WithOrg attaches the resolved organization and the caller's role in it.
func WithOrg(ctx context.Context, orgID uuid.UUID, role string) context.Context {
	ctx = context.WithValue(ctx, keyOrgID, orgID)
	return context.WithValue(ctx, keyRole, role)
}

// OrgID returns the organization resolved from the route, if any.
func OrgID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(keyOrgID).(uuid.UUID)
	return id, ok
}

// Role returns the caller's role in the resolved organization, if any.
func Role(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(keyRole).(string)
	return role, ok
}
