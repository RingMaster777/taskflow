// Package middleware holds the request pipeline between routing and
// handlers: authentication, tenant resolution, and role checks.
package middleware

import (
	"net/http"
	"strings"

	"taskflow/internal/auth"
	"taskflow/internal/ctxinfo"
	"taskflow/internal/httpx"
)

// Authenticator validates Bearer access tokens.
type Authenticator struct {
	jwt *auth.JWTManager
}

// NewAuthenticator builds the authn middleware around a JWTManager.
func NewAuthenticator(jwt *auth.JWTManager) *Authenticator {
	return &Authenticator{jwt: jwt}
}

// RequireUser parses the Authorization header and attaches the user ID to
// the request context, or rejects with 401.
func (a *Authenticator) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "missing_token",
				"Authorization: Bearer <access_token> header is required"))
			return
		}
		userID, err := a.jwt.ParseAccessToken(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "invalid_token",
				"access token is invalid or expired"))
			return
		}
		next.ServeHTTP(w, r.WithContext(ctxinfo.WithUserID(r.Context(), userID)))
	})
}
