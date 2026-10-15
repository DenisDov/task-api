package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/httplog/v3"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/denysdovzhenko/task-api/internal/config"
	"github.com/denysdovzhenko/task-api/internal/handler"
	"github.com/denysdovzhenko/task-api/internal/server"
)

// @title           Task API
// @version         1.0
// @description     A small REST API for managing tasks, backed by Postgres.
// @BasePath        /v1
func main() {
	// Config is loaded before the logger because LOG_CONCISE picks the format;
	// a load failure is reported through the logger built from the zero Config.
	cfg, cfgErr := config.Load()
	schema, logger := newLogger(cfg.LogConcise)

	if cfgErr != nil {
		logger.Error("startup failed", "err", cfgErr)
		os.Exit(1)
	}
	if err := run(cfg, logger, schema); err != nil {
		logger.Error("startup failed", "err", err)
		os.Exit(1)
	}
}

// newLogger returns the httplog schema and a logger whose attributes are
// renamed to match it. The schema has to be handed to the request-logger
// middleware as well — see server.New.
func newLogger(concise bool) (*httplog.Schema, *slog.Logger) {
	schema := httplog.SchemaECS.Concise(concise)
	opts := &slog.HandlerOptions{ReplaceAttr: schema.ReplaceAttr}

	if concise {
		return schema, slog.New(slog.NewTextHandler(os.Stdout, opts))
	}
	return schema, slog.New(slog.NewJSONHandler(os.Stdout, opts))
}

func run(cfg config.Config, logger *slog.Logger, schema *httplog.Schema) error {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return err
	}
	logger.Info("connected to postgres")

	h := handler.New(pool)
	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      server.New(h, logger, schema),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	shutdownErr := make(chan error, 1)
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		logger.Info("shutting down")
		shutdownErr <- srv.Shutdown(ctx)
	}()

	logger.Info("http server listening", "addr", cfg.HTTPAddr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-shutdownErr
}
