package handler

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/denysdovzhenko/task-api/internal/db/sqlc"
)

type Handler struct {
	q sqlc.Querier
}

// New builds the handler. There is no logger argument: server-side failures are
// recorded on the request log line written by httplog.RequestLogger, so the
// handler must be mounted behind that middleware — see serverError.
func New(pool *pgxpool.Pool) *Handler {
	return &Handler{q: sqlc.New(pool)}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}
