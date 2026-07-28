package handler

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/httplog/v3"
)

type errorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

// serverError attaches the real error to the request log line that httplog
// writes when the response is finished, then returns a generic message to the
// client — internals are never leaked. op names the failing operation, because
// the request log has no message of its own to carry that (two calls can fail
// behind one route, e.g. list and count in ListTasks).
//
// httplog.SetAttrs is a no-op if the request did not pass through
// httplog.RequestLogger, so a handler mounted without that middleware records
// nothing. internal/server is the only wiring and it always installs it.
func serverError(w http.ResponseWriter, r *http.Request, op string, err error, msg string) {
	ctx := r.Context()
	httplog.SetAttrs(ctx, slog.String("op", op))
	httplog.SetError(ctx, err)
	writeError(w, http.StatusInternalServerError, msg)
}

func writeValidationError(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, errorResponse{
		Error: "validation failed", Fields: fields,
	})
}
