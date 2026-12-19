DATABASE_URL ?= postgres://financas:financas@localhost:55432/financas?sslmode=disable
TEST_DATABASE_URL ?= postgres://financas:financas@localhost:55432/financas_test?sslmode=disable

.PHONY: db-up db-down db-test-create migrate-up run-api test-api

db-up:
	docker compose up -d --wait db

db-test-create: db-up
	@docker compose exec -T db psql -U financas -d postgres -tc "SELECT 1 FROM pg_database WHERE datname='financas_test'" | grep -q 1 || docker compose exec -T db psql -U financas -d postgres -c "CREATE DATABASE financas_test"

db-down:
	docker compose down

migrate-up:
	cd apps/api && DATABASE_URL=$(DATABASE_URL) go run ./cmd/migrate up

run-api:
	cd apps/api && DATABASE_URL=$(DATABASE_URL) go run ./cmd/api

test-api: db-test-create
	cd apps/api && TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test ./...

.PHONY: web-install web-dev

web-install:
	cd apps/web && pnpm install

web-dev:
	cd apps/web && pnpm dev

.PHONY: e2e

e2e:
	./scripts/e2e.sh

.PHONY: ci

ci: db-up db-test-create
	cd apps/api && go vet ./... && TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test -race ./...
	cd apps/web && pnpm install --frozen-lockfile && pnpm gen:api && pnpm test && pnpm lint && pnpm typecheck && pnpm build
