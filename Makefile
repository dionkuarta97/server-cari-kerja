# Butuh CLI: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
.PHONY: migrate-up migrate-down migrate-create seed

migrate-up:
	@chmod +x scripts/migrate.sh 2>/dev/null || true
	@./scripts/migrate.sh up

migrate-down:
	@./scripts/migrate.sh down 1

# Contoh: make migrate-create NAME=add_jobs_table
migrate-create:
	@test -n "$(NAME)" || (echo 'Set NAME=... (contoh: make migrate-create NAME=add_jobs_table)' >&2; exit 1)
	@./scripts/migrate.sh create "$(NAME)"

seed:
	go run ./cmd/seed
