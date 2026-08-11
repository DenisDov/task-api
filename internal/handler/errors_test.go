package handler

import (
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestWriteQueryError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("nil error is a no-op", func(t *testing.T) {
		rec := httptest.NewRecorder()
		if wrote := writeQueryError(rec, logger, nil, "fetch task"); wrote {
			t.Fatalf("writeQueryError() = true, want false")
		}
		if rec.Code != 200 {
			t.Errorf("status = %d, want no write (default 200)", rec.Code)
		}
	})

	t.Run("ErrNoRows maps to 404", func(t *testing.T) {
		rec := httptest.NewRecorder()
		if wrote := writeQueryError(rec, logger, pgx.ErrNoRows, "fetch task"); !wrote {
			t.Fatalf("writeQueryError() = false, want true")
		}
		if rec.Code != 404 {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})

	t.Run("other errors map to 500", func(t *testing.T) {
		rec := httptest.NewRecorder()
		if wrote := writeQueryError(rec, logger, errors.New("boom"), "fetch task"); !wrote {
			t.Fatalf("writeQueryError() = false, want true")
		}
		if rec.Code != 500 {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})
}
