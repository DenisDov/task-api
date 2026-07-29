include .env
export

DB_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:5432/$(POSTGRES_DB)?sslmode=disable
MIGRATIONS_DIR := internal/db/migrations
BACKUP_DIR := backups

.PHONY: up down migrate-up migrate-down new-migration sqlc swagger run dev tidy test db-backup db-restore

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

db-backup:
	@mkdir -p $(BACKUP_DIR)
	@echo "Backing up database..."
	docker compose exec -T db pg_dump -U $(POSTGRES_USER) -d $(POSTGRES_DB) -F c > $(BACKUP_DIR)/db_backup_$$(date +%Y%m%d_%H%M%S).dump
	@echo "Backup complete!"

db-restore:
	@test -n "$(file)" || { echo "usage: make db-restore file=backups/db_backup_XXX.dump"; exit 1; }
	@echo "Restoring database from $(file)..."
	docker compose exec -T db pg_restore -U $(POSTGRES_USER) -d $(POSTGRES_DB) -1 --clean --if-exists < $(file)
	@echo "Restore complete!"