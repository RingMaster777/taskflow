package orgs

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"taskflow/internal/ctxinfo"
	"taskflow/internal/db"
	"taskflow/internal/httpx"
	"taskflow/internal/secrets"
)

// inviteTTLDefault is how long an invitation stays acceptable.
const inviteTTLDefault = 7 * 24 * time.Hour

// Handler serves the org, member, and invite endpoints.
type Handler struct {
	store     *Store
	pool      db.Beginner
	webURL    string
	inviteTTL time.Duration
}

// NewHandler wires the org handlers. webURL is the frontend origin used to
// build invite links.
func NewHandler(store *Store, pool db.Beginner, webURL string) *Handler {
	return &Handler{store: store, pool: pool, webURL: webURL, inviteTTL: inviteTTLDefault}
}

// ListMine returns the caller's organizations with their role in each.
func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	userID, _ := ctxinfo.UserID(r.Context())
	list, err := h.store.ListForUser(r.Context(), userID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"orgs": list})
}

// Create makes a new organization with the caller as owner.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if req.Name == "" || slugify(req.Name) == "" {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation",
			"organization name must contain at least one letter or digit"))
		return
	}

	userID, _ := ctxinfo.UserID(r.Context())
	org, err := h.store.CreateWithOwner(r.Context(), req.Name, userID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"org": OrgWithRole{Org: *org, Role: ctxinfo.RoleOwner}})
}

// ListMembers returns the membership roster of the resolved org.
func (h *Handler) ListMembers(w http.ResponseWriter, r *http.Request) {
	orgID, _ := ctxinfo.OrgID(r.Context())
	members, err := h.store.ListMembers(r.Context(), orgID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"members": members})
}

type createInviteRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

type createInviteResponse struct {
	Invite
	Token     string `json:"token"`      // returned until email delivery exists (dev convenience)
	InviteURL string `json:"invite_url"` // frontend accept page
}

// CreateInvite issues a new invitation. Owner/admin only (enforced by
// middleware.RequireRole in the router).
func (h *Handler) CreateInvite(w http.ResponseWriter, r *http.Request) {
	var req createInviteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	req.Email = httpx.NormalizeEmail(req.Email)
	if !httpx.IsValidEmail(req.Email) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "a valid email is required"))
		return
	}
	if req.Role != ctxinfo.RoleAdmin && req.Role != ctxinfo.RoleMember {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation",
			"role must be 'admin' or 'member' (owners are created, not invited)"))
		return
	}

	orgID, _ := ctxinfo.OrgID(r.Context())
	token, err := secrets.Token()
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	inv, err := h.store.CreateInvite(r.Context(), orgID, req.Email, req.Role, token, time.Now().Add(h.inviteTTL))
	if errors.Is(err, ErrInvitePending) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusConflict, "invite_pending", "an invite for this email is already pending"))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, createInviteResponse{
		Invite:    *inv,
		Token:     token,
		InviteURL: h.webURL + "/invite/" + token,
	})
}

// ListInvites returns the org's pending invitations.
func (h *Handler) ListInvites(w http.ResponseWriter, r *http.Request) {
	orgID, _ := ctxinfo.OrgID(r.Context())
	invites, err := h.store.ListPendingInvites(r.Context(), orgID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"invites": invites})
}

// AcceptInvite consumes an invitation token for the authenticated user and
// creates their membership. The authenticated user's email must match the
// invited address.
func (h *Handler) AcceptInvite(w http.ResponseWriter, r *http.Request) {
	userID, _ := ctxinfo.UserID(r.Context())

	inv, err := h.store.InviteByToken(r.Context(), chi.URLParam(r, "token"))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusNotFound, "invite_not_found", "no such invitation"))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if inv.AcceptedAt != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusConflict, "invite_already_accepted", "this invitation has already been accepted"))
		return
	}
	if time.Now().After(inv.ExpiresAt) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusGone, "invite_expired", "this invitation has expired"))
		return
	}

	email, err := h.store.UserEmailByID(r.Context(), userID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if email != inv.Email {
		httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "invite_email_mismatch",
			"this invitation was issued to a different email address"))
		return
	}

	// Membership insert and invite acceptance commit atomically.
	err = db.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		txs := h.store.WithTx(tx)
		if err := txs.CreateMembership(r.Context(), inv.OrgID, userID, inv.Role); err != nil {
			return err
		}
		return txs.MarkInviteAccepted(r.Context(), inv.ID)
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	role, err := h.store.GetMembership(r.Context(), inv.OrgID, userID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	org, err := h.store.GetOrg(r.Context(), inv.OrgID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"org": org, "role": role})
}
