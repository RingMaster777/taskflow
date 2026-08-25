// Package auth implements accounts and sessions: signup, login, and the
// access/refresh token pair. Access tokens are stateless 15-minute JWTs; the
// refresh token is an opaque 256-bit value in an httpOnly cookie, rotated on
// every use with reuse detection (see tokens.go).
package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"taskflow/internal/ctxinfo"
	"taskflow/internal/db"
	"taskflow/internal/httpx"
	"taskflow/internal/orgs"
)

// Handler serves /api/auth/*.
type Handler struct {
	jwt          *JWTManager
	users        *UserStore
	orgs         *orgs.Store
	tokens       *TokenStore
	pool         db.Beginner
	refreshTTL   time.Duration
	cookieSecure bool
}

// NewHandler wires the auth handlers.
func NewHandler(jwt *JWTManager, users *UserStore, orgStore *orgs.Store, tokens *TokenStore, pool db.Beginner, refreshTTL time.Duration, cookieSecure bool) *Handler {
	return &Handler{
		jwt:          jwt,
		users:        users,
		orgs:         orgStore,
		tokens:       tokens,
		pool:         pool,
		refreshTTL:   refreshTTL,
		cookieSecure: cookieSecure,
	}
}

type credentials struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	OrgName  string `json:"org_name"`
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	User        *User  `json:"user"`
}

type signupResponse struct {
	tokenResponse
	Org *orgs.Org `json:"org"`
}

// Signup creates a user, their initial organization, and the owner
// membership in one transaction — the account is never left half-formed.
func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	req.Email = httpx.NormalizeEmail(req.Email)
	if req.Name == "" || req.OrgName == "" || !httpx.IsValidEmail(req.Email) || len(req.Password) < 8 {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation",
			"name, org_name and a valid email are required; password must be at least 8 characters"))
		return
	}

	// Pre-check gives a precise error; the UNIQUE constraint on users.email
	// remains the race-condition backstop.
	if _, err := h.users.ByEmail(r.Context(), req.Email); err == nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusConflict, "email_taken", "an account with this email already exists"))
		return
	} else if !errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(w, r, err)
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var user *User
	var org *orgs.Org
	err = db.WithTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		var err error
		if user, err = h.users.WithTx(tx).Create(r.Context(), req.Email, hash, req.Name); err != nil {
			return err
		}
		org, err = h.orgs.WithTx(tx).CreateWithOwner(r.Context(), req.OrgName, user.ID)
		return err
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	resp, err := h.issueSession(w, r, user)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, signupResponse{tokenResponse: resp, Org: org})
}

// Login exchanges email + password for a token pair. Errors are
// deliberately indistinguishable between unknown email and wrong password.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	user, err := h.users.ByEmail(r.Context(), httpx.NormalizeEmail(req.Email))
	if errors.Is(err, pgx.ErrNoRows) {
		// Burn comparable time so timing doesn't reveal account existence.
		CheckPassword(dummyBcryptHash, req.Password)
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect"))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if !CheckPassword(user.PasswordHash, req.Password) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect"))
		return
	}

	h.tokens.PurgeExpired(r.Context())
	resp, err := h.issueSession(w, r, user)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

// Refresh rotates the refresh cookie and returns a new access token.
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(RefreshCookieName)
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "missing_refresh_token", "no refresh token cookie present"))
		return
	}

	userID, newRefresh, err := h.tokens.Rotate(r.Context(), cookie.Value)
	switch {
	case errors.Is(err, ErrTokenReuse):
		// Stolen-cookie response: every session for this user is now dead.
		h.clearRefreshCookie(w)
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "token_reuse",
			"refresh token reuse detected; all sessions have been revoked — log in again"))
		return
	case errors.Is(err, ErrInvalidRefreshToken):
		h.clearRefreshCookie(w)
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "invalid_refresh_token", "refresh token is unknown, expired, or already used"))
		return
	case err != nil:
		httpx.WriteError(w, r, err)
		return
	}

	user, err := h.users.ByID(r.Context(), userID)
	if err != nil {
		h.clearRefreshCookie(w)
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "invalid_refresh_token", "account no longer exists"))
		return
	}

	access, err := h.jwt.NewAccessToken(user.ID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.setRefreshCookie(w, newRefresh)
	httpx.WriteJSON(w, http.StatusOK, tokenResponse{
		AccessToken: access,
		TokenType:   "Bearer",
		ExpiresIn:   int(h.jwt.AccessTTL().Seconds()),
		User:        user,
	})
}

// Logout revokes the presented refresh token and clears the cookie. Access
// tokens expire on their own within minutes.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(RefreshCookieName); err == nil {
		h.tokens.Revoke(r.Context(), cookie.Value)
	}
	h.clearRefreshCookie(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// Me returns the authenticated user; mounted behind the authn middleware.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := ctxinfo.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "unauthenticated", "authentication required"))
		return
	}
	user, err := h.users.ByID(r.Context(), userID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]*User{"user": user})
}

// issueSession mints the access + refresh pair, sets the cookie, and returns
// the body shared by signup and login.
func (h *Handler) issueSession(w http.ResponseWriter, r *http.Request, user *User) (tokenResponse, error) {
	access, err := h.jwt.NewAccessToken(user.ID)
	if err != nil {
		return tokenResponse{}, err
	}
	refresh, err := h.tokens.Issue(r.Context(), user.ID)
	if err != nil {
		return tokenResponse{}, err
	}
	h.setRefreshCookie(w, refresh)
	return tokenResponse{
		AccessToken: access,
		TokenType:   "Bearer",
		ExpiresIn:   int(h.jwt.AccessTTL().Seconds()),
		User:        user,
	}, nil
}

// setRefreshCookie writes the httpOnly refresh cookie. Path is pinned to
// /api/auth so the cookie never travels with any other request, and
// SameSite=Lax blocks cross-site form/iframe submissions while keeping
// top-level navigation (invite links) working.
func (h *Handler) setRefreshCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookieName,
		Value:    token,
		Path:     "/api/auth",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(h.refreshTTL.Seconds()),
	})
}

func (h *Handler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookieName,
		Value:    "",
		Path:     "/api/auth",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// dummyBcryptHash is a precomputed bcrypt hash of an unguessable string,
// used to equalize login timing for unknown accounts.
var dummyBcryptHash = func() string {
	h, _ := HashPassword("timing-equalization-dummy-9f3a")
	return h
}()
