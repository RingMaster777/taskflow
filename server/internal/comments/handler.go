package comments

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"taskflow/internal/ctxinfo"
	"taskflow/internal/db"
	"taskflow/internal/httpx"
)

// Handler serves the comment endpoints. Any member can read and comment.
type Handler struct {
	store *Store
	pool  db.Beginner
}

// NewHandler wires the comment handlers.
func NewHandler(store *Store, pool db.Beginner) *Handler {
	return &Handler{store: store, pool: pool}
}

// Create adds a comment to a task.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	taskID, err := uuid.Parse(chi.URLParam(r, "taskId"))
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusBadRequest, "invalid_task_id", "task ID must be a UUID"))
		return
	}
	var req struct {
		Body string `json:"body"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if req.Body == "" {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "comment body is required"))
		return
	}

	orgID, _ := ctxinfo.OrgID(r.Context())
	userID, _ := ctxinfo.UserID(r.Context())

	var comment *Comment
	err = db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		var err error
		comment, err = h.store.WithTx(tx).Create(r.Context(), orgID, taskID, userID, req.Body)
		return err
	})
	if errors.Is(err, ErrTaskNotFound) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusNotFound, "task_not_found", "task not found"))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]*Comment{"comment": comment})
}

// List returns a task's comment thread, oldest first.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	taskID, err := uuid.Parse(chi.URLParam(r, "taskId"))
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusBadRequest, "invalid_task_id", "task ID must be a UUID"))
		return
	}

	orgID, _ := ctxinfo.OrgID(r.Context())
	limit, offset := httpx.Pagination(r)

	var list []Comment
	err = db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		var err error
		list, err = h.store.WithTx(tx).List(r.Context(), orgID, taskID, limit, offset)
		return err
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"comments": list, "limit": limit, "offset": offset})
}
