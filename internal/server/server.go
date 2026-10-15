package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v3"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/denysdovzhenko/task-api/docs"
	"github.com/denysdovzhenko/task-api/internal/handler"
)

// New builds the router. schema must be the same *httplog.Schema the logger's
// ReplaceAttr was built from, otherwise the request attributes are renamed by
// one schema and filtered by another.
func New(h *handler.Handler, logger *slog.Logger, schema *httplog.Schema) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(httplog.RequestLogger(logger, &httplog.Options{
		Level:         slog.LevelInfo,
		Schema:        schema,
		RecoverPanics: true,
		// Health probes are polled constantly and say nothing when they pass.
		Skip: func(req *http.Request, _ int) bool {
			return req.URL.Path == "/healthz"
		},
		LogExtraAttrs: func(req *http.Request, _ string, _ int) []slog.Attr {
			if id := middleware.GetReqID(req.Context()); id != "" {
				return []slog.Attr{slog.String("request_id", id)}
			}
			return nil
		},
	}))
	r.Use(middleware.Timeout(15 * time.Second))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/v1", func(r chi.Router) {
		r.Route("/tasks", func(r chi.Router) {
			r.Post("/", h.CreateTask)
			r.Get("/", h.ListTasks)
			r.Get("/{id}", h.GetTask)
			r.Put("/{id}", h.UpdateTask)
			r.Delete("/{id}", h.DeleteTask)
		})
	})

	return r
}
