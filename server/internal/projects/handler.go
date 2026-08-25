package projects

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"taskflow/internal/activity"
	"taskflow/internal/ctxinfo"
	"taskflow/internal/db"
	"taskflow/internal/httpx"
)

// Handler serves the project endpoints. Project management (create, edit,
// archive, delete) is gated to admin+ in the router; every member can read.
type Handler struct {
	store    *Store
	activity *activity.Store
	pool     db.Beginner
}

// NewHandler wires the project handlers.
func NewHandler(store *Store, activity *activity.Store, pool db.Beginner) *Handler {
	return &Handler{store: store, pool: pool, activity: activity}
}

// Create makes a new project in the resolved org.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if req.Name == "" {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "project name is required"))
		return
	}

	orgID, _ := ctxinfo.OrgID(r.Context())
	userID, _ := ctxinfo.UserID(r.Context())

	var project *Project
	err := db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		var err error
		project, err = h.store.WithTx(tx).Create(r.Context(), orgID, req.Name, req.Description, userID)
		if err != nil {
			return err
		}
		return h.activity.WithTx(tx).Record(r.Context(), orgID, userID,
			activity.EntityProject, activity.ActionCreated, project.ID,
			map[string]any{"name": project.Name})
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]*Project{"project": project})
}

// List returns the org's projects; ?archived=true includes archived ones.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID, _ := ctxinfo.OrgID(r.Context())
	includeArchived := r.URL.Query().Get("archived") == "true"

	var list []Project
	err := db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		var err error
		list, err = h.store.WithTx(tx).List(r.Context(), orgID, includeArchived)
		return err
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"projects": list})
}

// Update patches a project (name, description, archived) and records the
// activity entry for archive/unarchive transitions.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusBadRequest, "invalid_project_id", "project ID must be a UUID"))
		return
	}
	var req struct {
		Name        string                 `json:"name"`
		Description httpx.Optional[string] `json:"description"`
		Archived    httpx.Optional[bool]   `json:"archived"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	patch := Patch{Description: req.Description.Value}
	if req.Name != "" {
		patch.SetName, patch.Name = true, req.Name
	}
	patch.SetDescription = req.Description.Set
	patch.SetArchived, patch.Archived = req.Archived.Set, req.Archived.ValueOr(false)
	if !patch.SetName && !patch.SetDescription && !patch.SetArchived {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "nothing to update: provide name, description, or archived"))
		return
	}

	orgID, _ := ctxinfo.OrgID(r.Context())
	userID, _ := ctxinfo.UserID(r.Context())

	var before, after *Project
	err = db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		txs := h.store.WithTx(tx)
		var err error
		if before, err = txs.Get(r.Context(), orgID, projectID); err != nil {
			return err
		}
		if after, err = txs.Update(r.Context(), orgID, projectID, patch); err != nil {
			return err
		}
		// Archive flips get their own action; other changes are "updated".
		switch {
		case patch.SetArchived && patch.Archived && !before.Archived:
			return h.activity.WithTx(tx).Record(r.Context(), orgID, userID,
				activity.EntityProject, activity.ActionArchived, after.ID, map[string]any{"name": after.Name})
		case patch.SetArchived && !patch.Archived && before.Archived:
			return h.activity.WithTx(tx).Record(r.Context(), orgID, userID,
				activity.EntityProject, activity.ActionUnarchived, after.ID, map[string]any{"name": after.Name})
		default:
			return h.activity.WithTx(tx).Record(r.Context(), orgID, userID,
				activity.EntityProject, activity.ActionUpdated, after.ID, map[string]any{"name": after.Name})
		}
	})
	if errors.Is(err, ErrProjectNotFound) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusNotFound, "project_not_found", "project not found"))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]*Project{"project": after})
}

// Delete removes a project and, by cascade, its tasks and comments.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusBadRequest, "invalid_project_id", "project ID must be a UUID"))
		return
	}

	orgID, _ := ctxinfo.OrgID(r.Context())
	userID, _ := ctxinfo.UserID(r.Context())

	var project *Project
	err = db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		txs := h.store.WithTx(tx)
		var err error
		if project, err = txs.Get(r.Context(), orgID, projectID); err != nil {
			return err
		}
		if err := txs.Delete(r.Context(), orgID, projectID); err != nil {
			return err
		}
		return h.activity.WithTx(tx).Record(r.Context(), orgID, userID,
			activity.EntityProject, activity.ActionDeleted, project.ID, map[string]any{"name": project.Name})
	})
	if errors.Is(err, ErrProjectNotFound) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusNotFound, "project_not_found", "project not found"))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
