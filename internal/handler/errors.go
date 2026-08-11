package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type errorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func writeValidationError(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, errorResponse{
		Error: "validation failed", Fields: fields,
	})
}

// writeQueryError maps a sqlc.Querier result to an HTTP response: pgx.ErrNoRows
// becomes 404, any other error is logged and becomes a generic 500. Returns
// true if it wrote a response, so callers can early-return on it; a nil err
// is a no-op that returns false.
func writeQueryError(w http.ResponseWriter, logger *slog.Logger, err error, action string) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "task not found")
		return true
	}
	logger.Error(action, "err", err)
	writeError(w, http.StatusInternalServerError, "could not "+action)
	return true
}
