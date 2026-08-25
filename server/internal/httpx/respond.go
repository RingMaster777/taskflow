// Package httpx holds HTTP plumbing shared by every handler: the JSON
// response helpers and the canonical error envelope.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgconn"
)

// APIError is an error that knows its HTTP mapping. Handlers return these;
// WriteError renders the canonical envelope:
//
//	{"error": {"code": "not_found", "message": "..."}}
type APIError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string { return e.Code + ": " + e.Message }

// NewError builds an APIError.
func NewError(status int, code, message string) *APIError {
	return &APIError{Status: status, Code: code, Message: message}
}

// WriteJSON sets the content type and writes v as JSON.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError maps err to an HTTP response. Known APIErrors render as-is;
// Postgres unique violations become 409; anything else is logged with the
// request ID and rendered as an opaque 500.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		if apiErr.Status >= 500 {
			slog.Error("request failed", "err", err, "request_id", chimw.GetReqID(r.Context()))
		}
		WriteJSON(w, apiErr.Status, map[string]*APIError{"error": apiErr})
		return
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		slog.Warn("unique constraint violation", "constraint", pgErr.ConstraintName, "request_id", chimw.GetReqID(r.Context()))
		WriteJSON(w, http.StatusConflict, map[string]*APIError{
			"error": NewError(http.StatusConflict, "conflict", "a record with the same unique value already exists"),
		})
		return
	}

	slog.Error("unhandled error", "err", err, "request_id", chimw.GetReqID(r.Context()))
	WriteJSON(w, http.StatusInternalServerError, map[string]*APIError{
		"error": NewError(http.StatusInternalServerError, "internal", "internal server error"),
	})
}

// Decode parses the request body into dst, rejecting invalid JSON and
// unknown fields so misspelled client payloads fail loudly.
func Decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return NewError(http.StatusBadRequest, "invalid_json", "request body must be valid JSON with no unknown fields")
	}
	return nil
}
