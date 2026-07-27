include .env
export

DB_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:5432/$(POSTGRES_DB)?sslmode=disable
MIGRATIONS_DIR := internal/db/migrations

# Versions are pinned by the tool directives in go.mod.
GOOSE := go tool goose
SQLC  := go tool sqlc

.PHONY: up down migrate-up migrate-down new-migration sqlc run tidy

up:            ; docker compose up -d --build
down:          ; docker compose down
migrate-up:    ; $(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" up
migrate-down:  ; $(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" down
new-migration:
	@test -n "$(name)" || { echo "usage: make new-migration name=add_foo"; exit 1; }
	$(GOOSE) -dir $(MIGRATIONS_DIR) create $(name) sql
sqlc:          ; $(SQLC) generate
run:           ; DATABASE_URL="$(DB_URL)" go run ./cmd/api
tidy:          ; go mod tidy