package activity

import (
	"net/http"

	"github.com/jackc/pgx/v5"

	"taskflow/internal/ctxinfo"
	"taskflow/internal/db"
	"taskflow/internal/httpx"
)

// Handler serves the activity endpoint.
type Handler struct {
	store *Store
	pool  db.Beginner
}

// NewHandler wires the activity handlers.
func NewHandler(store *Store, pool db.Beginner) *Handler {
	return &Handler{store: store, pool: pool}
}

// List returns the org's activity feed. Reads run inside WithOrgTx: with
// row-level security enabled, activity_log rows are invisible unless the
// transaction carries the org GUC — including for plain SELECTs.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID, _ := ctxinfo.OrgID(r.Context())
	limit, offset := httpx.Pagination(r)

	var entries []Entry
	err := db.WithOrgTx(r.Context(), h.pool, orgID, func(tx pgx.Tx) error {
		var err error
		entries, err = h.store.WithTx(tx).List(r.Context(), orgID, limit, offset)
		return err
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"activity": entries, "limit": limit, "offset": offset})
}
