# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

Go REST API for tasks. `net/http` + chi for routing, pgx for Postgres, sqlc for type-safe
queries generated from plain SQL, goose for migrations, httplog v3 for request logging. No
ORM, no framework. See
[README.md](README.md) for the full API reference, data model, and configuration table.

## Commands

Everything routine lives in the [Makefile](Makefile), which does `include .env` at the top —
**every `make` target fails without a `.env` file**. Copy `.env.example` first.

| Command                           | What it does                                                 |
| --------------------------------- | ------------------------------------------------------------ |
| `make up` / `make down`           | Start / stop `db` + `api` via Compose                        |
| `make run`                        | Run the API on the host against `localhost:5432`             |
| `make dev`                        | Same as `make run` with live reload (air, see `.air.toml`)   |
| `make migrate-up` / `migrate-down`| Apply / roll back one migration                              |
| `make new-migration name=add_foo` | Scaffold a timestamped goose migration                       |
| `make sqlc`                       | Regenerate `internal/db/sqlc` from migrations + queries       |
| `make tidy`                       | `go mod tidy`                                                |
| `make test`                       | `go test ./...`                                              |
| `make docs-dev` / `docs-build`    | Run / build the `docs-site/` documentation site               |

Verification: `go build ./...`, `go vet ./...`, `make test`. There is **no linter config** —
don't reference `make lint`, it doesn't exist. Tests are unit-only (`internal/handler`,
against a fake `sqlc.Querier`) and need no database or `.env`; everything else in this table
does.

Running only the DB on the host is the fastest dev loop:

```bash
docker compose up -d db && make migrate-up && make run
```

`goose`, `sqlc` and `air` are Go tool dependencies (`tool` block in [go.mod](go.mod)), invoked
as `go tool goose` / `go tool sqlc` / `go tool air` — see
[README.md](README.md#requirements) for pinned versions. No `go install` or `PATH` setup needed; the pinned binaries build from the module
cache on first use.

## Architecture

Request flow: `cmd/api/main.go` (config → pgxpool → server → graceful shutdown) →
`internal/server` (chi router + middleware) → `internal/handler` (DTOs, validation, error
writers) → `internal/db/sqlc` (generated) → Postgres.

Boundaries that matter:

- **`internal/db/sqlc/` is generated — never hand-edit it.** Change
  [internal/db/query/tasks.sql](internal/db/query/tasks.sql), then run `make sqlc`.
- **sqlc's schema source is the migrations directory**, not a separate schema file. A new
  column must exist in an applied migration *before* `make sqlc`, or codegen won't see it.
- **DTOs in `internal/handler` are separate from `sqlc` models** (`taskInput`,
  `taskResponse`). Adding a DB column does not expose it on the wire until the DTO and
  `toTaskResponse` are updated — that's intentional.
- **`Handler` depends on the `sqlc.Querier` interface**, not the concrete pool. That's the
  seam for testing the HTTP layer with a fake instead of a live database — see
  `fakeQuerier` in [fake_querier_test.go](internal/handler/fake_querier_test.go) and the
  handler tests in [task_test.go](internal/handler/task_test.go). Those tests live in
  `package handler` (not `handler_test`) so they can build a `Handler{q: fake}` literal
  directly — `q` is unexported and there's no constructor that takes a `Querier`.

## Conventions and gotchas

- **The status enum lives in three places** that must stay in sync: `validStatus` in
  [internal/handler/task.go](internal/handler/task.go), the `CHECK` constraint in
  [00001_create_tasks.sql](internal/db/migrations/00001_create_tasks.sql), and the README.
- **`PUT /v1/tasks/{id}` is a full replacement, not a patch.** Omitted fields reset to their
  defaults — the handler substitutes `"todo"` for an empty `status` in both `CreateTask` and
  `UpdateTask`. Any new field with a default needs the same treatment in both places.
- **The httplog schema is shared state between `main.go` and `server.New`.** `main.go` builds
  one `*httplog.Schema` (`httplog.SchemaECS.Concise(cfg.LogConcise)`) and passes it both to the
  `slog` handler's `ReplaceAttr` and to `server.New`. Passing a different schema to either side
  renames attributes under one mapping and filters them under another. `httplog.RequestLogger`
  replaces chi's `middleware.Logger` *and* `middleware.Recoverer` — its `RecoverPanics: true`
  does the recovery, so don't re-add `Recoverer`. `middleware.RequestID` still runs first and
  the ID is attached to the request log via `LogExtraAttrs`.
- **Error responses never leak internals.** 500s go through `serverError`
  ([errors.go](internal/handler/errors.go)), which attaches the real error and an `op` name to
  the request log via `httplog.SetError` / `SetAttrs` and returns a generic message.
  `Handler` has no logger of its own — the error rides the single request log line, correlated
  with method, path, status and `request_id`. The catch: `httplog.SetAttrs` is a silent no-op
  outside `httplog.RequestLogger`, so a handler mounted without that middleware logs nothing.
  Everything else uses `writeError` / `writeValidationError` directly: validation failures are
  422 with a `fields` map; a bad `{id}` or malformed JSON is 400; `pgx.ErrNoRows` maps to 404.
- **Query params degrade rather than error.** Unparseable `page` / `page_size` fall back to
  defaults, and `page_size` is clamped to 100 so a client can never request unbounded rows.
- **Nullable SQL params use `sqlc.narg`**, which surfaces as `pgtype.Text` in Go (see the
  `status` filter in `ListTasks`). Timestamps are overridden in [sqlc.yaml](sqlc.yaml) to
  `time.Time` / `*time.Time`; that file needs two `timestamptz` entries because a `db_type`
  override applies to nullable *or* non-nullable, not both.
- **Nothing applies migrations automatically** — not the container entrypoint, not `make up`.
  `relation "tasks" does not exist` always means `make migrate-up` was skipped.
- **The container always listens on `8080`.** `API_PORT` only changes the host-side port
  mapping in Compose.
- **`docs-site/` is the only part of the repo that needs Node** (22.12+). It's a
  [Blume](https://useblume.dev) site, fully separate from the Go build. Its API reference is
  generated from `docs/swagger.json` — swaggo emits Swagger 2.0, so
  [docs-site/scripts/build-spec.mjs](docs-site/scripts/build-spec.mjs) converts it to OpenAPI 3
  as `docs-site/openapi.json` (git-ignored, rebuilt by `npm run spec`, which `predev`/`prebuild`
  run automatically). **Changing handler annotations needs `make swagger` first** — the
  converter reads the committed spec, not the Go source. Sidebar order and group titles come
  from the `meta.ts` files under `docs-site/docs/`, not from `blume.config.ts`; the config's
  `navigation.tabs` entry pointing at `/api` is what surfaces the generated reference pages at
  all.
