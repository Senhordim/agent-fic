#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DB_URL="${TEST_DATABASE_URL:-postgres://financas:financas@localhost:55432/financas_test?sslmode=disable}"
DB_NAME="$(printf '%s' "$DB_URL" | sed -E 's#^[a-zA-Z+]+://[^/]+/([^?]+).*#\1#')"
if [[ ! "$DB_NAME" =~ ^[A-Za-z0-9_]+_test$ ]]; then
  echo "e2e.sh: recusando rodar em banco que não termina em _test (db=$DB_NAME). Use TEST_DATABASE_URL=.../financas_test" >&2
  exit 1
fi
TRUNC='TRUNCATE households, users, sessions, invites, household_members RESTART IDENTITY CASCADE'
if [[ "${E2E_EXTERNAL_DB:-0}" != "1" ]]; then
  docker compose -f "$ROOT/docker-compose.yml" up -d --wait db
  if ! docker compose -f "$ROOT/docker-compose.yml" exec -T db psql -U financas -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='$DB_NAME'" | grep -q 1; then
    docker compose -f "$ROOT/docker-compose.yml" exec -T db createdb -U financas "$DB_NAME"
  fi
fi
TMP="$(mktemp -d)"
trap 'kill "${API_PID:-}" "${WEB_PID:-}" "${FAKE_PID:-}" 2>/dev/null || true; rm -rf "$TMP"' EXIT

(cd "$ROOT/apps/api" && go build -o "$TMP/api" ./cmd/api && go build -o "$TMP/migrate" ./cmd/migrate)
DATABASE_URL="$DB_URL" "$TMP/migrate" up
# O truncate roda depois das migrações: em CI o Postgres começa vazio.
if [[ "${E2E_EXTERNAL_DB:-0}" != "1" ]]; then
  docker compose -f "$ROOT/docker-compose.yml" exec -T db psql -U financas -d "$DB_NAME" -c "$TRUNC" >/dev/null
else
  psql "$DB_URL" -c "$TRUNC" >/dev/null
fi
DATABASE_URL="$DB_URL" PORT=8080 "$TMP/api" &
API_PID=$!

node "$ROOT/scripts/fake-openrouter.mjs" >/dev/null 2>&1 &
FAKE_PID=$!
export OPENROUTER_API_KEY=test-key
export OPENROUTER_BASE_URL=http://127.0.0.1:4010/v1
export OPENROUTER_MODEL=fake/model
export CHAT_RATE_LIMIT_PER_HOUR=2

(cd "$ROOT/apps/web" && INTERNAL_API_URL=http://localhost:8080 pnpm build >/dev/null)
rm -rf "$ROOT/apps/web/.next/standalone/.next/static" "$ROOT/apps/web/.next/standalone/public"
cp -r "$ROOT/apps/web/.next/static" "$ROOT/apps/web/.next/standalone/.next/static"
cp -r "$ROOT/apps/web/public" "$ROOT/apps/web/.next/standalone/public"
(cd "$ROOT/apps/web" && exec env PORT=3000 HOSTNAME=127.0.0.1 node .next/standalone/server.js) &
WEB_PID=$!

ready=0
for _ in $(seq 1 60); do
  if curl -fsS http://localhost:8080/healthz >/dev/null 2>&1 && curl -fsS http://localhost:3000/healthz >/dev/null 2>&1 && curl -fsS http://127.0.0.1:4010/healthz >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 1
done
if [[ "$ready" != "1" ]]; then
  echo "e2e.sh: api/web não ficaram prontos a tempo" >&2
  exit 1
fi

cd "$ROOT/apps/web" && pnpm exec playwright test "$@"
