DATABASE_URL ?= postgres://financas:financas@localhost:55432/financas?sslmode=disable
TEST_DATABASE_URL ?= $(DATABASE_URL)

.PHONY: db-up db-down migrate-up run-api test-api

db-up:
	docker compose up -d --wait db

db-down:
	docker compose down

migrate-up:
	cd apps/api && DATABASE_URL=$(DATABASE_URL) go run ./cmd/migrate up

run-api:
	cd apps/api && DATABASE_URL=$(DATABASE_URL) go run ./cmd/api

test-api:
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

ci: db-up
	cd apps/api && go vet ./... && TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test -race ./...
	cd apps/web && pnpm install --frozen-lockfile && pnpm gen:api && pnpm test && pnpm lint && pnpm typecheck && pnpm build
