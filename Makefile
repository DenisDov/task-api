include .env
export

DB_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:5432/$(POSTGRES_DB)?sslmode=disable
MIGRATIONS_DIR := internal/db/migrations

.PHONY: up down migrate-up migrate-down new-migration sqlc swagger run dev tidy test

up:            ; docker compose up -d --build
down:          ; docker compose down
migrate-up:    ; go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" up
migrate-down:  ; go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" down
new-migration:
	@test -n "$(name)" || { echo "usage: make new-migration name=add_foo"; exit 1; }
	go tool goose -dir $(MIGRATIONS_DIR) create $(name) sql
sqlc:          ; go tool sqlc generate
swagger:       ; go tool swag init -g main.go -d ./cmd/api,./internal/handler -o docs
run:           ; DATABASE_URL="$(DB_URL)" go run ./cmd/api
dev:           ; DATABASE_URL="$(DB_URL)" go tool air
tidy:          ; go mod tidy
test:          ; go test ./...