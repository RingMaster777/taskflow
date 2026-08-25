package tasks

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"taskflow/internal/activity"
	"taskflow/internal/ctxinfo"
	"taskflow/internal/db"
	"taskflow/internal/httpx"
)

// dateLayout is the wire format for due_date (a SQL DATE).
const dateLayout = "2006-01-02"

// Handler serves the task endpoints. Any member can work tasks; the org
// resolver has already verified membership by the time these run.
type Handler struct {
	store    *Store
	activity *activity.Store
	pool     db.Beginner
}

// NewHandler wires the task handlers.
func NewHandler(store *Store, activity *activity.Store, pool db.Beginner) *Handler {
	return &Handler{store: store, pool: pool, activity: activity}
}

// Create adds a task to a project. Status defaults to todo.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusBadRequest, "invalid_project_id", "project ID must be a UUID"))
		return
	}
	var req struct {
		Title       string  `json:"title"`
		Description *string `json:"description"`
		Status      string  `json:"status"`
		AssigneeID  *string `json:"assignee_id"`
		DueDate     *string `json:"due_date"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if req.Title == "" {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "task title is required"))
		return
	}
	if req.Status == "" {
		req.Status = StatusTodo
	}
	if !isValidStatus(req.Status) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "status must be todo, in_progress, or done"))
		return
	}
	assignee, err := parseOptionalUUID(req.AssigneeID)
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "assignee_id must be a UUID or null"))
		return
	}
	due, err := parseOptionalDate(req.DueDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "due_date must be formatted YYYY-MM-DD"))
		return
	}

	orgID, _ := ctxinfo.OrgID(r.Context())
	userID, _ := ctxinfo.UserID(r.Context())

	var task *Task
	err = db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		var err error
		task, err = h.store.WithTx(tx).Create(r.Context(), orgID, projectID, req.Title, req.Description, req.Status, assignee, due, userID)
		if err != nil {
			return err
		}
		return h.activity.WithTx(tx).Record(r.Context(), orgID, userID,
			activity.EntityTask, activity.ActionCreated, task.ID,
			map[string]any{"title": task.Title, "status": task.Status})
	})
	switch {
	case errors.Is(err, ErrProjectNotFound):
		httpx.WriteError(w, r, httpx.NewError(http.StatusNotFound, "project_not_found", "project not found"))
		return
	case errors.Is(err, ErrAssigneeNotMember):
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "assignee_not_member", "assignee is not a member of this organization"))
		return
	case err != nil:
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]*Task{"task": task})
}

// List returns the project's tasks with optional ?status=, ?assignee=,
// ?limit=, ?offset= filters.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusBadRequest, "invalid_project_id", "project ID must be a UUID"))
		return
	}

	filter := Filter{}
	if s := r.URL.Query().Get("status"); s != "" {
		if !isValidStatus(s) {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "status must be todo, in_progress, or done"))
			return
		}
		filter.Status = s
	}
	if a := r.URL.Query().Get("assignee"); a != "" {
		id, err := uuid.Parse(a)
		if err != nil {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "assignee must be a UUID"))
			return
		}
		filter.AssigneeID = &id
	}
	limit, offset := httpx.Pagination(r)

	orgID, _ := ctxinfo.OrgID(r.Context())

	var list []Task
	err = db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		var err error
		list, err = h.store.WithTx(tx).List(r.Context(), orgID, projectID, filter, limit, offset)
		return err
	})
	if errors.Is(err, ErrProjectNotFound) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusNotFound, "project_not_found", "project not found"))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"tasks": list, "limit": limit, "offset": offset})
}

// Get returns one task (the detail panel's data source).
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	taskID, err := uuid.Parse(chi.URLParam(r, "taskId"))
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusBadRequest, "invalid_task_id", "task ID must be a UUID"))
		return
	}
	orgID, _ := ctxinfo.OrgID(r.Context())

	var task *Task
	err = db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		var err error
		task, err = h.store.WithTx(tx).Get(r.Context(), orgID, taskID)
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
	httpx.WriteJSON(w, http.StatusOK, map[string]*Task{"task": task})
}

// Update patches a task. Status transitions get a dedicated activity action
// carrying the old and new column so the feed reads "moved to done".
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	taskID, err := uuid.Parse(chi.URLParam(r, "taskId"))
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusBadRequest, "invalid_task_id", "task ID must be a UUID"))
		return
	}
	var req struct {
		Title       string                 `json:"title"`
		Description httpx.Optional[string] `json:"description"`
		Status      httpx.Optional[string] `json:"status"`
		AssigneeID  httpx.Optional[string] `json:"assignee_id"`
		DueDate     httpx.Optional[string] `json:"due_date"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	patch := Patch{Description: req.Description.Value}
	if req.Title != "" {
		patch.SetTitle, patch.Title = true, req.Title
	}
	patch.SetDescription = req.Description.Set
	if req.Status.Set {
		s := req.Status.ValueOr("")
		if !isValidStatus(s) {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "status must be todo, in_progress, or done"))
			return
		}
		patch.SetStatus, patch.Status = true, s
	}
	if req.AssigneeID.Set {
		raw := req.AssigneeID.Value
		if raw != nil && *raw != "" {
			id, err := uuid.Parse(*raw)
			if err != nil {
				httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "assignee_id must be a UUID or null"))
				return
			}
			patch.AssigneeID = &id
		}
		patch.SetAssignee = true
	}
	if req.DueDate.Set {
		raw := req.DueDate.Value
		if raw != nil && *raw != "" {
			d, err := time.Parse(dateLayout, *raw)
			if err != nil {
				httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation", "due_date must be formatted YYYY-MM-DD"))
				return
			}
			patch.DueDate = &d
		}
		patch.SetDueDate = true
	}
	if !patch.SetTitle && !patch.SetDescription && !patch.SetStatus && !patch.SetAssignee && !patch.SetDueDate {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "validation",
			"nothing to update: provide title, description, status, assignee_id, or due_date"))
		return
	}

	orgID, _ := ctxinfo.OrgID(r.Context())
	userID, _ := ctxinfo.UserID(r.Context())

	var before, after *Task
	err = db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		txs := h.store.WithTx(tx)
		var err error
		if before, err = txs.Get(r.Context(), orgID, taskID); err != nil {
			return err
		}
		if after, err = txs.Update(r.Context(), orgID, taskID, patch); err != nil {
			return err
		}
		if patch.SetStatus && before.Status != after.Status {
			return h.activity.WithTx(tx).Record(r.Context(), orgID, userID,
				activity.EntityTask, activity.ActionStatusChanged, after.ID,
				map[string]any{"title": after.Title, "from": before.Status, "to": after.Status})
		}
		fields := []string{}
		if patch.SetTitle {
			fields = append(fields, "title")
		}
		if patch.SetDescription {
			fields = append(fields, "description")
		}
		if patch.SetAssignee {
			fields = append(fields, "assignee_id")
		}
		if patch.SetDueDate {
			fields = append(fields, "due_date")
		}
		return h.activity.WithTx(tx).Record(r.Context(), orgID, userID,
			activity.EntityTask, activity.ActionUpdated, after.ID,
			map[string]any{"title": after.Title, "fields": fields})
	})
	switch {
	case errors.Is(err, ErrTaskNotFound):
		httpx.WriteError(w, r, httpx.NewError(http.StatusNotFound, "task_not_found", "task not found"))
		return
	case errors.Is(err, ErrAssigneeNotMember):
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnprocessableEntity, "assignee_not_member", "assignee is not a member of this organization"))
		return
	case err != nil:
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]*Task{"task": after})
}

// Delete removes a task.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	taskID, err := uuid.Parse(chi.URLParam(r, "taskId"))
	if err != nil {
		httpx.WriteError(w, r, httpx.NewError(http.StatusBadRequest, "invalid_task_id", "task ID must be a UUID"))
		return
	}

	orgID, _ := ctxinfo.OrgID(r.Context())
	userID, _ := ctxinfo.UserID(r.Context())

	var task *Task
	err = db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		txs := h.store.WithTx(tx)
		var err error
		if task, err = txs.Get(r.Context(), orgID, taskID); err != nil {
			return err
		}
		if err := txs.Delete(r.Context(), orgID, taskID); err != nil {
			return err
		}
		return h.activity.WithTx(tx).Record(r.Context(), orgID, userID,
			activity.EntityTask, activity.ActionDeleted, task.ID,
			map[string]any{"title": task.Title})
	})
	if errors.Is(err, ErrTaskNotFound) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusNotFound, "task_not_found", "task not found"))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func isValidStatus(s string) bool {
	return s == StatusTodo || s == StatusInProgress || s == StatusDone
}

func parseOptionalUUID(s *string) (*uuid.UUID, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	id, err := uuid.Parse(*s)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func parseOptionalDate(s *string) (*time.Time, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	t, err := time.Parse(dateLayout, *s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
