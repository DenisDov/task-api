include .env
export

DB_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:5432/$(POSTGRES_DB)?sslmode=disable
MIGRATIONS_DIR := internal/db/migrations

.PHONY: up down migrate-up migrate-down new-migration sqlc run tidy

up:            ; docker compose up -d --build
down:          ; docker compose down
migrate-up:    ; goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" up
migrate-down:  ; goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" down
new-migration:
	@test -n "$(name)" || { echo "usage: make new-migration name=add_foo"; exit 1; }
	goose -dir $(MIGRATIONS_DIR) create $(name) sql
sqlc:          ; sqlc generate
run:           ; DATABASE_URL="$(DB_URL)" go run ./cmd/api
tidy:          ; go mod tidy