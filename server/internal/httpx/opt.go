package httpx

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// Optional distinguishes "field absent" from "field null" in PATCH requests.
// A plain *T cannot: absent and null both unmarshal to nil, making it
// impossible to clear a value (unassign a task, remove a due date). Optional
// records presence so handlers can apply null as a clear and absent as a
// no-op.
type Optional[T any] struct {
	Set   bool
	Value *T
}

// UnmarshalJSON implements json.Unmarshaler, flagging presence.
func (o *Optional[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	return json.Unmarshal(b, &o.Value)
}

// ValueOr returns the pointed-to value, or fallback when nil/cleared.
func (o *Optional[T]) ValueOr(fallback T) T {
	if o.Value == nil {
		return fallback
	}
	return *o.Value
}

// Pagination parses ?limit and ?offset, clamped to sane bounds.
func Pagination(r *http.Request) (limit, offset int) {
	limit = clampInt(r.URL.Query().Get("limit"), 50, 1, 200)
	offset = clampInt(r.URL.Query().Get("offset"), 0, 0, 1_000_000)
	return limit, offset
}

func clampInt(s string, def, min, max int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}
