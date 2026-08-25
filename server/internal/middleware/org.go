package middleware

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"taskflow/internal/ctxinfo"
	"taskflow/internal/httpx"
	"taskflow/internal/orgs"
)

// OrgResolver resolves the {orgId} route parameter into a verified tenant
// context: it confirms the authenticated user is a member and records their
// role. This is the first half of request-scoped tenant isolation — every
// handler below it can trust ctxinfo.OrgID and every store query still
// filters by org_id.
type OrgResolver struct {
	store *orgs.Store
}

// NewOrgResolver builds the resolver over the orgs store.
func NewOrgResolver(store *orgs.Store) *OrgResolver {
	return &OrgResolver{store: store}
}

// RequireMembership rejects requests where the user has no membership in the
// routed organization. Missing orgs and non-members both return 404 so the
// response does not leak which organizations exist.
func (o *OrgResolver) RequireMembership(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := ctxinfo.UserID(r.Context())
		if !ok {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "unauthenticated", "authentication required"))
			return
		}

		orgID, err := uuid.Parse(chi.URLParam(r, "orgId"))
		if err != nil {
			httpx.WriteError(w, r, httpx.NewError(http.StatusBadRequest, "invalid_org_id", "organization ID must be a UUID"))
			return
		}

		role, err := o.store.GetMembership(r.Context(), orgID, userID)
		if errors.Is(err, orgs.ErrNotMember) {
			httpx.WriteError(w, r, httpx.NewError(http.StatusNotFound, "org_not_found", "organization not found"))
			return
		}
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}

		next.ServeHTTP(w, r.WithContext(ctxinfo.WithOrg(r.Context(), orgID, role)))
	})
}

// RequireRole is a chi-style middleware enforcing a minimum role for the
// resolved organization (owner passes admin gates, admin passes member
// gates). Enforced server-side regardless of what the UI hides.
func RequireRole(min string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := ctxinfo.Role(r.Context())
			if !ok || !ctxinfo.RoleIsAtLeast(role, min) {
				httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "forbidden",
					"this action requires the "+min+" role or higher"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
