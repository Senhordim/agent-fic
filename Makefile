DATABASE_URL ?= postgres://financas:financas@localhost:5432/financas?sslmode=disable
TEST_DATABASE_URL ?= $(DATABASE_URL)

.PHONY: run-api test-api

run-api:
	cd apps/api && DATABASE_URL=$(DATABASE_URL) go run ./cmd/api

test-api:
	cd apps/api && TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test ./...
