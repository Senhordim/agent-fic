# Fase 1 — Fundação & Deploy (Fly.io) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Monorepo com API Go (Postgres, auth, household, convites), web Next.js (login/cadastro/onboarding/casa), dois containers e deploy no Fly.io em `gru`, com CI — a base sobre a qual as fases 2–5 (núcleo financeiro, inteligência, agente, polimento) serão construídas.

**Architecture:** `apps/api` (Go, `agentfic/api`, sem porta pública, só 6PN) fala com Postgres gerenciado e expõe `/v1/*` + `/healthz` + `/readyz`; `apps/web` (Next.js App Router, standalone) serve a UI, faz rewrite de `/api/v1/*` para a API interna e tem `/healthz`. Autenticação por sessão opaca em cookie emitido pelo Go. CI no GitHub Actions; deploy de cada app via `flyctl` a partir da própria pasta.

**Tech Stack:** Go 1.25 (`net/http`, `pgx/v5`, `goose/v3` embutido, `uuid`, `x/crypto/argon2`, `slog`), Postgres 17, Next.js (App Router, TypeScript strict, Tailwind, shadcn/ui), Playwright, Docker, Fly.io, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-12-18-financas-domesticas-design.md`

> Este plano cobre **apenas a Fase 1** (§13 da spec). As fases 2–5 ganham planos próprios depois, no mesmo diretório, a partir da mesma spec.

## Global Constraints

- Textos de UI e mensagens de erro em pt-BR; moeda BRL (centavos `int64`) e fuso `America/Sao_Paulo` quando aplicável.
- Node 22+; Next.js estável atual com App Router, `output: 'standalone'`, TypeScript strict; Go 1.25+; Postgres 17.
- Região Fly `gru`; app da API **sem IP público** (somente rede privada); segredos somente em `fly secrets`; nada de segredo versionado.
- Senhas com argon2id (`m=64MiB, t=3, p=2`, salt 16 bytes, chave 32 bytes); token de sessão aleatório de 32 bytes, só SHA-256 no banco; TTL 30 dias (renovado quando faltar menos de 15 dias).
- Cookie de sessão `HttpOnly`, `SameSite=Lax`, `Path=/`; em produção `Secure` e prefixo `__Host-` (`__Host-fd_session`); em dev `fd_session` sem `Secure`.
- Erros produzidos pelos handlers da API sempre no envelope `{"error":{"code":"...","message":"..."}}`. Status: 400 validação (`validation_error`), 401 (`unauthenticated`/`invalid_credentials`), 403 (`forbidden`), 404 (`not_found`, `invite_invalid`), 409 (`conflict`, `email_taken`, `already_in_household`), 410 (`invite_expired`), 413 (`payload_too_large`), 429 (`rate_limited`), 500 (`internal`). (405 de método não suportado vem do `ServeMux` e não usa envelope.)
- Isolamento por household: toda operação é escopada ao household do usuário; acesso cruzado responde 404 ou 403. Um usuário pertence a no máximo um household (`UNIQUE (user_id)`).
- Logs sem PII nem dados financeiros: apenas ids, códigos de erro e contagens.
- Testes Go de integração usam `TEST_DATABASE_URL` (skip se vazio) via `internal/testutil.NewTestPool`; testes de unidade não tocam o banco.
- Módulo Go: `agentfic/api`. Comandos Go rodam em `apps/api`; comandos web em `apps/web`; Makefile na raiz.

## Review Focus

1. E-mail com variações de caixa/espaços (`" Ana@Example.com "`) não pode criar conta duplicada e deve logar com qualquer grafia — testes em Tasks 3–4.
2. Cookie/token de sessão adulterado, expirado ou revogado → 401 `unauthenticated`, nunca 500 — teste em Task 4.
3. Convite reutilizado, expirado ou aceito em corrida por dois usuários → no máximo um vínculo criado — teste em Task 5.
4. Membro comum, ou membro de outra casa, tentando gerar convite, remover membro ou apagar casa → 403/404 sem efeito — teste em Task 5.
5. JSON malformado, campo faltando, UUID inválido ou corpo > 1 MiB → 400/404/413 no envelope de erro, nunca 500 — testes em Tasks 4–5.

---

### Task 1: Monorepo, módulo Go, config e `/healthz`

**Files:**
- Create: `.gitignore`, `README.md`, `Makefile`, `apps/api/go.mod`, `apps/api/internal/config/config.go`, `apps/api/internal/httpapi/server.go`, `apps/api/internal/httpapi/health.go`, `apps/api/internal/httpapi/server_test.go`, `apps/api/cmd/api/main.go`

**Interfaces:**
- Produces:
  - `package config`: `type Config struct { Port, DatabaseURL, AppEnv, CookieName string; CookieSecure bool; SessionTTL time.Duration; LogLevel string }`; `func Load() (Config, error)`
  - `package httpapi`: `type Server struct { cfg config.Config; pool *pgxpool.Pool; now func() time.Time }` (campos `limiter` e middleware entram na Task 4); `func NewServer(cfg config.Config, pool *pgxpool.Pool) *Server`; `func (s *Server) Handler() http.Handler`
- `config.Load`: `PORT` (default `8080`), `DATABASE_URL` (obrigatório), `APP_ENV` (`dev` default), `COOKIE_NAME` (default `fd_session`), `COOKIE_SECURE` (`false` default), `SESSION_TTL` (default `720h`), `LOG_LEVEL` (default `info`). Erro se `APP_ENV=production` e (`COOKIE_SECURE=false` ou `COOKIE_NAME` sem prefixo `__Host-`).
- `Server.Handler()` registra rotas em `http.NewServeMux` com padrões `"GET /healthz"` etc. `NewServer` inicializa `now = time.Now`.
- `GET /healthz` → 200 `{"status":"ok"}`.

- [ ] **Step 1: Bootstrap do repositório**

```bash
cd /Users/srdim/Labs/projects/agent-fic
git init -b main
mkdir -p apps/api/cmd/api apps/api/internal/config apps/api/internal/httpapi
```

`.gitignore`: `node_modules/`, `.next/`, `.env*` (exceto `.env.example`), `*.log`, `dist/`, `coverage/`, `.DS_Store`, `playwright-report/`, `test-results/`. `Makefile` inicial com `run-api: ; cd apps/api && DATABASE_URL=$${DATABASE_URL:-postgres://financas:financas@localhost:5432/financas?sslmode=disable} go run ./cmd/api` e `test-api: ; cd apps/api && go test ./...`. `README.md` curto: o que é, links para spec e plano, comandos do Makefile.

- [ ] **Step 2: Criar o módulo Go e a dependência do pool**

```bash
cd apps/api && go mod init agentfic/api && go get github.com/jackc/pgx/v5 github.com/google/uuid github.com/pressly/goose/v3 golang.org/x/crypto
```

- [ ] **Step 3: Escrever o teste que falha**

`apps/api/internal/httpapi/server_test.go`:

```go
package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"agentfic/api/internal/config"
)

func TestHealthz(t *testing.T) {
	s := NewServer(config.Config{}, nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["status"] != "ok" {
		t.Fatalf("body = %s", rec.Body.String())
	}
}
```

`apps/api/internal/config/config_test.go` (tabela): `TestLoadDefaults` (com `DATABASE_URL` setado → defaults acima); `TestLoadRequiresDatabaseURL` (sem → erro); `TestLoadRejectsInsecureProd` (`APP_ENV=production`, `COOKIE_SECURE=false` → erro; com `__Host-fd_session` + `true` → ok).

- [ ] **Step 4: Rodar e ver falhar**

```bash
cd apps/api && go test ./internal/httpapi ./internal/config -v
```
Expected: FAIL — `undefined: NewServer` / `undefined: config.Load`.

- [ ] **Step 5: Implementar `config`, `httpapi` e `cmd/api`**

`cmd/api/main.go`: `config.Load` → `slog` JSON handler respeitando `LOG_LEVEL` → abre pool com `pgxpool.New(ctx, cfg.DatabaseURL)` (erro fatal se falhar) → `http.Server{Addr: ":"+cfg.Port, Handler: httpapi.NewServer(cfg, pool).Handler(), ReadHeaderTimeout: 5 * time.Second}` → shutdown gracioso com `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)` e `Shutdown` com timeout de 10s.

`httpapi/server.go`: struct e construtor acima; `Handler()` cria o mux e registra `GET /healthz` → `s.handleHealthz`. `httpapi/health.go`: `handleHealthz` responde `writeJSON`-like inline `{"status":"ok"}` (`Content-Type: application/json`).

- [ ] **Step 6: Rodar e ver passar**

```bash
cd apps/api && go test ./... && go vet ./...
```
Expected: PASS em `TestHealthz`, `TestLoad*`. Smoke manual: `DATABASE_URL=postgres://x go run ./cmd/api &` e `curl -s localhost:8080/healthz` → `{"status":"ok"}`.

- [ ] **Step 7: Commit**

```bash
git add .gitignore README.md Makefile apps/api && git commit -m "feat: bootstrap monorepo with Go api skeleton and /healthz"
```

---

### Task 2: Postgres, migrações embutidas, `/readyz` e ambiente local

**Files:**
- Create: `docker-compose.yml`, `apps/api/migrations/embed.go`, `apps/api/migrations/00001_init.sql`, `apps/api/internal/store/errors.go`, `apps/api/internal/store/db.go`, `apps/api/internal/store/migrate.go`, `apps/api/internal/testutil/db.go`, `apps/api/cmd/migrate/main.go`, `apps/api/internal/httpapi/health.go` (modificar), `apps/api/internal/httpapi/readyz_test.go`
- Modify: `apps/api/internal/httpapi/server.go`, `apps/api/cmd/api/main.go`, `Makefile`

**Interfaces:**
- Produces:
  - `package store`: `func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error)`; `func Migrate(ctx context.Context, databaseURL, direction string) error` (`"up"|"down"|"status"`); `var ErrNotFound, ErrEmailTaken, ErrAlreadyInHousehold, ErrInviteInvalid, ErrInviteExpired error`
  - `package testutil`: `func NewTestPool(t *testing.T) *pgxpool.Pool` — skip se `TEST_DATABASE_URL` vazio; roda `store.Migrate(ctx, url, "up")`; trunca `households, users, sessions, invites, household_members RESTART IDENTITY CASCADE`; `t.Cleanup(pool.Close)`.
- `GET /readyz` → 200 `{"status":"ok"}` se `pool.Ping` ok; 503 `{"status":"unavailable"}` se `pool == nil` ou ping falhar.

- [ ] **Step 1: Subir o Postgres local e escrever o teste que falha**

`docker-compose.yml` (raiz): serviço `db`, imagem `postgres:17-alpine`, `POSTGRES_USER=financas`, `POSTGRES_PASSWORD=financas`, `POSTGRES_DB=financas`, porta `5432:5432`, volume nomeado, healthcheck `pg_isready -U financas -d financas` (`interval: 2s`, `timeout: 3s`, `retries: 20`).

`apps/api/internal/httpapi/readyz_test.go`: `TestReadyzOK` (usa `testutil.NewTestPool`, `NewServer(config.Config{}, pool)`, GET `/readyz` → 200 `status=ok`) e `TestReadyzUnavailable` (`NewServer(config.Config{}, nil)` → 503 `status=unavailable`).

- [ ] **Step 2: Rodar e ver falhar**

```bash
docker compose up -d --wait db
cd apps/api && TEST_DATABASE_URL='postgres://financas:financas@localhost:5432/financas?sslmode=disable' go test ./internal/httpapi -run TestReadyz -v
```
Expected: FAIL (pacote `testutil`/`store` inexistente, `/readyz` 404).

- [ ] **Step 3: Implementar migração, store, testutil, `cmd/migrate` e `/readyz`**

`apps/api/migrations/00001_init.sql`:

```sql
-- +goose Up
CREATE TABLE households (
  id uuid PRIMARY KEY,
  name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE users (
  id uuid PRIMARY KEY,
  email text NOT NULL UNIQUE,
  name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
  password_hash text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE household_members (
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  user_id uuid NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
  role text NOT NULL CHECK (role IN ('owner','member')),
  joined_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (household_id, user_id)
);
CREATE TABLE sessions (
  id uuid PRIMARY KEY,
  token_hash bytea NOT NULL UNIQUE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE TABLE invites (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  code_hash bytea NOT NULL UNIQUE,
  created_by uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at timestamptz NOT NULL,
  used_at timestamptz,
  used_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX invites_household_id_idx ON invites (household_id);

-- +goose Down
DROP TABLE invites, sessions, household_members, users, households;
```

- `migrations/embed.go`: `package migrations`; `//go:embed *.sql`; `var FS embed.FS`.
- `store/migrate.go`: usa `goose.SetBaseFS(migrations.FS)` e `database/sql` com `stdlib.OpenDBFromPool`? Não — abre `sql.Open("pgx", databaseURL)` via `_ "github.com/jackc/pgx/v5/stdlib"`, `goose.SetDialect("postgres")`, `goose.UpContext/DownContext/StatusContext(ctx, db, ".")`, `defer db.Close()`.
- `store/db.go`: `Connect` = `pgxpool.New(ctx, databaseURL)` + `pool.Ping(ctx)` (erro se falhar).
- `store/errors.go`: `errors.New("not found")`, `"email taken"`, `"already in household"`, `"invite invalid"`, `"invite expired"` (mensagens em inglês, sem expor ao usuário).
- `cmd/migrate/main.go`: arg `os.Args[1]` default `"up"`; `DATABASE_URL` obrigatória; chama `store.Migrate`; sai com código 1 em erro.
- `httpapi/health.go`: `handleReadyz` com `s.pool == nil` → 503; senão `context.WithTimeout(r.Context(), 2*time.Second)` + `pool.Ping`.
- `server.go`: registra `GET /readyz`; `cmd/api/main.go` não muda (já abre pool).

`Makefile`: adicionar `db-up`, `db-down`, `migrate-up` (`cd apps/api && DATABASE_URL=$(DATABASE_URL) go run ./cmd/migrate up`) e `test-api` com `TEST_DATABASE_URL=$(TEST_DATABASE_URL)` (default `$(DATABASE_URL)`).

- [ ] **Step 4: Rodar e ver passar**

```bash
cd apps/api && TEST_DATABASE_URL='postgres://financas:financas@localhost:5432/financas?sslmode=disable' go test ./... -v
```
Expected: PASS. Rodar duas vezes seguidas (migração idempotente). `curl localhost:8080/readyz` com API rodando → 200.

- [ ] **Step 5: Commit**

```bash
git add docker-compose.yml Makefile apps/api && git commit -m "feat: postgres migrations, store wiring and /readyz"
```

---

### Task 3: Senhas (argon2id), tokens de sessão e códigos de convite

**Files:**
- Create: `apps/api/internal/auth/password.go`, `apps/api/internal/auth/token.go`, `apps/api/internal/auth/password_test.go`, `apps/api/internal/auth/token_test.go`

**Interfaces:**
- Produces (package `auth`):
  - `type PasswordParams struct { Memory uint32; Iterations uint32; Parallelism uint8; SaltLength, KeyLength uint32 }`; `var DefaultPasswordParams = PasswordParams{Memory: 64 * 1024, Iterations: 3, Parallelism: 2, SaltLength: 16, KeyLength: 32}`
  - `var ErrPasswordTooShort, ErrPasswordTooLong error`; `func ValidatePassword(password string) error` (8..128 bytes; não faz trim)
  - `func HashPassword(password string, p PasswordParams) (string, error)` — string PHC `$argon2id$v=19$m=...,t=...,p=...$<salt b64 raw>$<hash b64 raw>`
  - `func VerifyPassword(password, encoded string) (bool, error)` — erro só se `encoded` malformado/algoritmo errado; senha errada → `(false, nil)`
  - `func NewSessionToken() (raw string, hash []byte, err error)` — 32 bytes aleatórios (`crypto/rand`), `raw = base64.RawURLEncoding.EncodeToString`, `hash = sha256(raw)`
  - `func HashToken(raw string) []byte` — `sha256(raw)` (32 bytes)
  - `func NewInviteCode() (display string, hash []byte, err error)` — 10 bytes aleatórios → base32 sem padding, maiúsculo, 16 chars exibidos `XXXX-XXXX-XXXX-XXXX`; `hash = HashInviteCode(display)`
  - `func NormalizeInviteCode(input string) string` — maiúsculas, remove tudo que não é `A-Z2-7` (hífens, espaços)
  - `func HashInviteCode(input string) []byte` — `sha256(NormalizeInviteCode(input))`

- [ ] **Step 1: Escrever os testes que falham**

`password_test.go` (usar `fastParams = PasswordParams{Memory: 1024, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32}`):
- `TestHashPasswordRoundTrip`: `VerifyPassword("segredo123", enc)` → `true, nil`; `VerifyPassword("outra", enc)` → `false, nil`; `strings.HasPrefix(enc, "$argon2id$")`.
- `TestHashPasswordUniqueSalt`: dois hashes da mesma senha diferem; ambos verificam.
- `TestVerifyPasswordMalformed`: `"nada"`, `"$argon2id$v=19$m=1"` e hash truncado → `err != nil`.
- `TestValidatePassword`: `"1234567"` → `ErrPasswordTooShort`; `"12345678"` → nil; `strings.Repeat("a", 129)` → `ErrPasswordTooLong`; `" áéíóúçã"` com 8+ bytes → nil (conta bytes).

`token_test.go`:
- `TestSessionToken`: `raw` com 43 chars; `len(hash) == 32` e `bytes.Equal(hash, HashToken(raw))` (testes no mesmo pacote `auth`, sem prefixo); duas chamadas diferem.
- `TestInviteCode`: `display` casa com `^[A-Z2-7]{4}(-[A-Z2-7]{4}){3}$`; `bytes.Equal(hash, HashInviteCode(display))`; `HashInviteCode(" "+strings.ToLower(display)+" ")` é igual; `NormalizeInviteCode("abcd-efgh")` remove hífen e sobe caixa.

- [ ] **Step 2: Rodar e ver falhar**

```bash
cd apps/api && go test ./internal/auth -v
```
Expected: FAIL (pacote/arquivos inexistentes).

- [ ] **Step 3: Implementar `password.go` e `token.go`**

`password.go`: `HashPassword` gera salt de `SaltLength` bytes com `rand.Read`, deriva chave com `argon2.IDKey([]byte(password), salt, p.Iterations, p.Memory, p.Parallelism, p.KeyLength)` e formata o PHC; `VerifyPassword` faz `fmt.Sscanf`/split do PHC, valida `v=19` e `argon2id`, re-deriva com os parâmetros do encoding e compara com `subtle.ConstantTimeCompare`. `ValidatePassword` erros sentinela.

`token.go`: helpers de `crypto/rand` + `crypto/sha256`; `encoding/base32.StdEncoding.WithPadding(base32.NoPadding)` para o convite; `NormalizeInviteCode` percorre runes mantendo `A-Z2-7`.

- [ ] **Step 4: Rodar e ver passar**

```bash
cd apps/api && go test ./internal/auth -v
```
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/auth && git commit -m "feat: argon2id passwords, session tokens and invite codes"
```

---

### Task 4: Endpoints de auth (`register`, `login`, `logout`, `me`), sessão e envelope de erro

**Files:**
- Create: `apps/api/internal/auth/validate.go`, `apps/api/internal/auth/validate_test.go`, `apps/api/internal/store/users.go`, `apps/api/internal/store/sessions.go`, `apps/api/internal/httpapi/respond.go`, `apps/api/internal/httpapi/middleware.go`, `apps/api/internal/httpapi/ratelimit.go`, `apps/api/internal/httpapi/auth_handlers.go`, `apps/api/internal/httpapi/auth_handlers_test.go`
- Modify: `apps/api/internal/httpapi/server.go`

**Interfaces:**
- Produces:
  - Modifica `Server` (Task 1): ganha `limiter *loginLimiter` e `Handler()` ganha as rotas de auth; `NewServer` passa a definir `s.now = time.Now` e `s.limiter = newLoginLimiter(func() time.Time { return s.now() })`.
  - `auth.NormalizeEmail(s string) string` (trim + lower); `auth.ValidateEmail(s string) bool` (forma `x@y.z` sem espaços, após normalizar).
  - `store.User{ID uuid.UUID; Email, Name, PasswordHash string; CreatedAt time.Time}`; `func CreateUser(ctx, pool, email, name, passwordHash string) (User, error)` (`ErrEmailTaken` em violação `23505`); `func GetUserByEmail(ctx, pool, email string) (User, error)`; `func GetUserByID(ctx, pool, id uuid.UUID) (User, error)`.
  - `store.SessionInfo{SessionID, UserID uuid.UUID; HouseholdID *uuid.UUID; Role string; ExpiresAt time.Time}`; `func CreateSession(ctx, pool, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error`; `func GetSessionByTokenHash(ctx, pool, tokenHash []byte, now time.Time) (SessionInfo, error)` (join `household_members`; filtra `expires_at > now`; `ErrNotFound` se nada); `func DeleteSessionByTokenHash(ctx, pool, tokenHash []byte) error`; `func ExtendSession(ctx, pool, sessionID uuid.UUID, expiresAt time.Time) error`.
  - `store.GetHouseholdName(ctx, pool, householdID uuid.UUID) (string, error)`.
  - `httpapi`: `writeJSON(w, status int, v any)`, `writeError(w, status int, code, message string)`, `decodeJSON(w, r, dst any) bool`; `type authCtx struct { SessionID, UserID uuid.UUID; HouseholdID *uuid.UUID; Role string; TokenHash []byte }`; `(s *Server) requireAuth(next func(http.ResponseWriter, *http.Request, authCtx)) http.HandlerFunc`; `authFromContext(ctx context.Context) (authCtx, bool)`.
- Rotas: `POST /v1/auth/register`, `POST /v1/auth/login`, `POST /v1/auth/logout`, `GET /v1/me`.
- `decodeJSON`: `http.MaxBytesReader(w, r.Body, 1<<20)`, `DisallowUnknownFields`, exige um único valor JSON; `*http.MaxBytesError` → 413 `payload_too_large`; resto → 400 `validation_error` ("corpo inválido").
- `writeError` body: `{"error":{"code":"...","message":"..."}}`.
- Cookie: nome `cfg.CookieName`; `Path=/`, `HttpOnly`, `SameSite=Lax`, `Secure=cfg.CookieSecure`, `Expires=now+cfg.SessionTTL`; logout/expiração limpa com `MaxAge=-1`.
- `requireAuth`: token = cookie `cfg.CookieName` ou `Authorization: Bearer <token>` (header malformado → 401 `unauthenticated`); ausente/inválido/expirado/revogado → 401 `unauthenticated` (e limpa cookie se havia cookie); se `ExpiresAt.Sub(now) < 15*24h` → `ExtendSession(now+SessionTTL)` + re-seta cookie. Ao estender sessão, `ExpiresAt` no contexto fica o novo.
- Limiter (`ratelimit.go`): `loginLimiter{mu, failures map[string][]time.Time, max int, window time.Duration, now func() time.Time}`; `newLoginLimiter(now func() time.Time) *loginLimiter` com `max=10`, `window=15*time.Minute`; métodos `allow(key) bool`, `recordFailure(key)`, `reset(key)`. Em `NewServer`: `s.now = time.Now`, `s.limiter = newLoginLimiter(func() time.Time { return s.now() })`. Chave = e-mail normalizado.
- `POST /v1/auth/register`: body `{"email","name","password"}`; normaliza e-mail; valida e-mail (400), nome 1..80 após trim (400), senha via `ValidatePassword` (400); `HashPassword` com `DefaultPasswordParams`; cria usuário; cria sessão; seta cookie; 201 `{"user":{"id","email","name"}}`. E-mail repetido → 409 `email_taken`.
- `POST /v1/auth/login`: body `{"email","password"}`; e-mail normalizado; `!limiter.allow(email)` → 429 `rate_limited` ("muitas tentativas; tente novamente em alguns minutos"); usuário inexistente ou `VerifyPassword` falso → `recordFailure` + 401 `invalid_credentials` ("e-mail ou senha inválidos"); sucesso → `reset`, nova sessão, cookie, 200 `{"user":{"id","email","name"}}`. Para usuário inexistente, executar `VerifyPassword` contra um hash dummy gerado uma vez no `NewServer` para não vazar existência por timing.
- `POST /v1/auth/logout`: se houver token, `DeleteSessionByTokenHash`; limpa cookie; 204 sem corpo (mesmo sem sessão).
- `GET /v1/me` (requireAuth): 200 `{"user":{"id","email","name"},"household":{"id","name","role"} | null}`.

- [ ] **Step 1: Escrever os testes que falham**

`validate_test.go`: `TestNormalizeEmail` (`"  Ana@Example.COM "` → `ana@example.com`); `TestValidateEmail` (aceita `a@b.co`, rejeita `a@b`, `a b@c.com`, ``).

`httpapi/auth_handlers_test.go` (integração, helper `do(t, h, method, path, body, cookies...) (*httptest.ResponseRecorder, []*http.Cookie)` e `findCookie(rec, name)`):
- `TestRegisterLoginMeLogoutFlow`: register → 201, cookie `fd_session` presente com `HttpOnly` e `SameSite=Lax`; `GET /v1/me` com cookie → 200, `user.email` correto, `household == nil`; logout → 204; `GET /v1/me` com o cookie antigo → 401 `unauthenticated`; login → 200 + novo cookie; `GET /v1/me` com novo cookie → 200.
- `TestRegisterEmailVariants`: register `" Ana@Example.com "` → 201; register `"ana@example.com"` → 409 `email_taken`; login `" ANA@EXAMPLE.COM"` com a senha → 200.
- `TestLoginInvalidCredentials`: senha errada → 401 `invalid_credentials`; e-mail inexistente → 401 `invalid_credentials`; corpo `{"email":"x@y.co"}` sem senha → 400 `validation_error`.
- `TestRegisterValidation`: senha `"1234567"`, e-mail `"invalido"`, nome `"  "` → 400 `validation_error` cada.
- `TestMeRejectsBadSession`: sem cookie → 401 `unauthenticated`; cookie aleatório → 401; `Authorization: Bearer` sem token → 401 (não 500).
- `TestExpiredSessionRejected`: insere sessão via `store.CreateSession` com `expires_at` no passado + hash de um token conhecido → `GET /v1/me` com cookie → 401.
- `TestMeRenewsSession`: sessão criada com `expires_at = now + 10 dias` (via `store.CreateSession`) → `GET /v1/me` → 200 e `Set-Cookie` com nova expiração (~30 dias).
- `TestLoginRateLimit`: com `s.now` substituído por relógio falso (o limiter lê `s.now` via closure): 10 logins com senha errada → 401; 11º (mesmo com senha certa) → 429 `rate_limited`; avançar relógio 16 min → login correto → 200.
- `TestMalformedJSON`: `POST /v1/auth/login` com corpo `{` → 400 `validation_error`; corpo de `1<<20+10` bytes → 413 `payload_too_large`; campo desconhecido → 400.

- [ ] **Step 2: Rodar e ver falhar**

```bash
cd apps/api && TEST_DATABASE_URL='postgres://financas:financas@localhost:5432/financas?sslmode=disable' go test ./internal/httpapi ./internal/auth -v
```
Expected: FAIL.

- [ ] **Step 3: Implementar store, helpers HTTP, middleware e handlers**

Mapear erros: `store.ErrEmailTaken` → 409 `email_taken`; `store.ErrNotFound` em login/me → conforme acima; `pgx.ErrNoRows` → `store.ErrNotFound`. `CreateUser`/`CreateSession` usam `uuid.New()`. `GetSessionByTokenHash` SQL: `SELECT s.id, s.user_id, s.expires_at, hm.household_id, COALESCE(hm.role,'') FROM sessions s LEFT JOIN household_members hm ON hm.user_id = s.user_id WHERE s.token_hash = $1 AND s.expires_at > $2`. Registrar as 4 rotas em `Handler()`.

- [ ] **Step 4: Rodar e ver passar**

```bash
cd apps/api && TEST_DATABASE_URL='postgres://financas:financas@localhost:5432/financas?sslmode=disable' go test ./... -race
```
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/api && git commit -m "feat: auth endpoints with sessions, cookies, rate limit and error envelope"
```

---

### Task 5: Household, membros e convites

**Files:**
- Create: `apps/api/internal/store/households.go`, `apps/api/internal/httpapi/households_handlers.go`, `apps/api/internal/httpapi/households_handlers_test.go`
- Modify: `apps/api/internal/httpapi/server.go`

**Interfaces:**
- Produces (package `store`):
  - `type Household struct { ID uuid.UUID; Name string; CreatedAt time.Time }`
  - `type Member struct { UserID uuid.UUID; Name, Email, Role string; JoinedAt time.Time }`
  - `func CreateHouseholdWithOwner(ctx, pool, userID uuid.UUID, name string) (Household, error)` — tx: insere household + membership `owner`; violação do `UNIQUE (user_id)` em `household_members` → `ErrAlreadyInHousehold`.
  - `func GetCurrentHousehold(ctx, pool, userID uuid.UUID) (Household, string, []Member, error)` — retorna household, role do usuário e membros (ordem: owner primeiro, depois `joined_at`); `ErrNotFound` se usuário sem casa.
  - `func CreateInvite(ctx, pool, householdID, createdBy uuid.UUID, codeHash []byte, expiresAt time.Time) error`
  - `func AcceptInvite(ctx, pool, userID uuid.UUID, codeHash []byte, now time.Time) (Household, error)` — tx: `SELECT ... FROM invites WHERE code_hash=$1 FOR UPDATE`; não achou ou `used_at IS NOT NULL` → `ErrInviteInvalid`; `expires_at <= now` → `ErrInviteExpired`; usuário já tem casa → `ErrAlreadyInHousehold`; marca `used_at=now, used_by=userID`; insere membership `member`; retorna household.
  - `func RemoveMember(ctx, pool, householdID, userID uuid.UUID) error` — `DELETE ... WHERE household_id=$1 AND user_id=$2`; 0 linhas → `ErrNotFound`.
  - `func DeleteHousehold(ctx, pool, householdID uuid.UUID) error`
- Rotas (todas `requireAuth`):
  - `POST /v1/households` body `{"name"}` (trim, 1..80 → senão 400) → 201 `{"household":{"id","name","role":"owner"}}`; `ErrAlreadyInHousehold` → 409 `already_in_household` ("você já pertence a uma casa").
  - `GET /v1/households/current` → 200 `{"household":{"id","name","role"},"members":[{"id","name","email","role","joined_at"}]}`; sem casa → 404 `not_found`.
  - `POST /v1/households/invites` (exige `authCtx.HouseholdID != nil` e `Role == "owner"`, senão 403 `forbidden`) → `NewInviteCode()`, expira em `now + 7*24h`, 201 `{"code":"XXXX-XXXX-XXXX-XXXX","expires_at":"<RFC3339>"}`.
  - `POST /v1/invites/accept` body `{"code"}` (vazio após normalizar → 400) → 200 `{"household":{"id","name","role":"member"}}`; `ErrInviteInvalid` → 404 `invite_invalid` ("código de convite inválido"); `ErrInviteExpired` → 410 `invite_expired` ("convite expirado"); `ErrAlreadyInHousehold` → 409 `already_in_household`.
  - `DELETE /v1/households/members/{userId}` (owner) → 204; `userId` não-UUID ou não membro da mesma casa → 404 `not_found`; alvo == próprio usuário → 400 `validation_error` ("o dono não pode remover a si mesmo").
  - `DELETE /v1/households` (owner) → 204; cascata remove casa, memberships e convites; contas de usuário permanecem (sem casa).

- [ ] **Step 1: Escrever os testes que falham** (`households_handlers_test.go`, com helper `registerAndLogin(t, h, email) (userID uuid.UUID, cookies []*http.Cookie)` lendo o id de `GET /v1/me`)

- `TestCreateHouseholdAndCurrent`: cria casa → 201 role owner; `GET current` → membros com 1 owner; criar de novo → 409 `already_in_household`.
- `TestInviteAcceptFlow`: user A cria casa e convite (201, código `^[A-Z2-7]{4}(-[A-Z2-7]{4}){3}$`); user B aceita (com código em minúsculas/espaços) → 200 role member; `GET current` de B → casa certa com 2 membros; `GET /v1/me` de B → `household.role == "member"`.
- `TestInviteInvalidAndExpired`: código inexistente → 404 `invite_invalid`; convite inserido direto com `expires_at` passado → 410 `invite_expired`; reusar convite já aceito → 404 `invite_invalid`.
- `TestInviteConcurrentAccept`: um convite, dois usuários novos (C e D) aceitam simultaneamente (duas goroutines, `sync.WaitGroup`); exatamente um recebe 200 e o outro 404 `invite_invalid`; `household_members` tem 3 linhas no total (owner + 1).
- `TestHouseholdAuthorization`: member tentando gerar convite → 403 `forbidden`; member tentando `DELETE /v1/households` → 403; owner de A tentando remover membro de B → 404; owner tentando remover a si mesmo → 400; usuário sem casa gerando convite → 403.
- `TestOwnerRemovesMemberAndDeleteHousehold`: B removido → `GET current` de B → 404; `GET /v1/me` de B → `household == nil`; B consegue criar nova casa. Dono apaga casa → 204; ex-membros `GET /v1/me` → household null; login continua funcionando; `GET current` → 404.
- `TestMalformedIDs`: `DELETE /v1/households/members/nao-e-uuid` (como owner) → 404 `not_found`; `PUT` na mesma rota → 405.

- [ ] **Step 2: Rodar e ver falhar**

```bash
cd apps/api && TEST_DATABASE_URL='postgres://financas:financas@localhost:5432/financas?sslmode=disable' go test ./internal/httpapi -run 'TestCreateHousehold|TestInvite|TestHousehold|TestOwner|TestMalformedIDs' -v
```
Expected: FAIL.

- [ ] **Step 3: Implementar store e handlers**

`pgconn.PgError` código `"23505"` em `household_members_user_id_key` → `ErrAlreadyInHousehold`. `AcceptInvite` usa `pool.Begin(ctx)` + `defer tx.Rollback(ctx)` + `tx.Commit(ctx)`; leitura do convite com `FOR UPDATE`. `authCtx` em `requireAuth` já vem com `HouseholdID`/`Role` (join da sessão). Registrar as 6 rotas.

- [ ] **Step 4: Rodar e ver passar**

```bash
cd apps/api && TEST_DATABASE_URL='postgres://financas:financas@localhost:5432/financas?sslmode=disable' go test ./... -race
```
Expected: PASS (rodar com `-count=2` para conferir limpeza do testutil entre execuções).

- [ ] **Step 5: Commit**

```bash
git add apps/api && git commit -m "feat: households, members and invite flow"
```

---

### Task 6: Scaffold da web (Next.js + shadcn/ui), rewrite `/api/v1`, OpenAPI e tipos

**Files:**
- Create: `apps/web/` (projeto Next.js), `apps/web/next.config.ts` (modificar), `apps/web/src/app/healthz/route.ts`, `apps/web/src/lib/api.ts`, `apps/web/.env.example`, `apps/api/openapi.yaml`
- Modify: `apps/web/package.json` (scripts), `Makefile`

**Interfaces:**
- Produces:
  - `apps/web/src/lib/api.ts`: `export const INTERNAL_API_URL: string` (env `INTERNAL_API_URL`, default `http://localhost:8080`); `export class ApiError extends Error { constructor(readonly status: number, readonly code: string, message: string) }`; `export async function serverApi<T>(path: string, init?: RequestInit): Promise<T>` (server-only: lê `await cookies()` de `next/headers`, injeta `cookie`, `cache: 'no-store'`, path começa com `/v1/`, 204 → `undefined as T`, erro → `ApiError` a partir do envelope); `export async function browserApi<T>(path: string, init?: RequestInit): Promise<T>` (fetch em `/api/v1` + path sem o `/v1`; mesma regra de erro; envia `content-type: application/json` quando há body).
  - `next.config.ts`: `output: 'standalone'`; `async rewrites() { return [{ source: '/api/v1/:path*', destination: `${process.env.INTERNAL_API_URL ?? 'http://localhost:8080'}/v1/:path*` }] }`.
  - `apps/web/src/app/healthz/route.ts`: `export function GET() { return Response.json({ status: 'ok' }) }`.
  - `apps/api/openapi.yaml`: OpenAPI 3.1 com paths `/v1/auth/register`, `/v1/auth/login`, `/v1/auth/logout`, `/v1/me`, `/v1/households` (POST, DELETE), `/v1/households/current`, `/v1/households/invites`, `/v1/invites/accept`, `/v1/households/members/{userId}` (DELETE); schemas `Error`, `User`, `HouseholdRef` (`id,name,role`), `Member` (`id,name,email,role,joined_at`), `RegisterRequest`, `LoginRequest`, `CreateHouseholdRequest`, `CreateHouseholdResponse`, `CurrentHouseholdResponse`, `InviteResponse`, `AcceptInviteRequest`, `MeResponse` (`user`, `household: HouseholdRef | null`).

- [ ] **Step 1: Criar o app Next.js e adicionar shadcn/ui**

```bash
cd apps/web 2>/dev/null || cd /Users/srdim/Labs/projects/agent-fic/apps
pnpm dlx create-next-app@latest web --typescript --eslint --tailwind --app --src-dir --import-alias "@/*" --use-pnpm
cd web
pnpm dlx shadcn@latest init
pnpm dlx shadcn@latest add button input label card
pnpm add -D openapi-typescript
```
(Se algum flag tiver mudado na versão atual, escolha interativamente as mesmas opções: TypeScript, ESLint, Tailwind, App Router, `src/`, alias `@/*`.) Confirmar `"strict": true` em `tsconfig.json`. Scripts em `package.json`: `"typecheck": "tsc --noEmit"`, `"gen:api": "openapi-typescript ../api/openapi.yaml -o src/lib/api-types.ts"`.

- [ ] **Step 2: Escrever OpenAPI e implementar config/helpers**

Criar `apps/api/openapi.yaml` conforme Interfaces (respostas de erro com schema `Error`). Implementar `next.config.ts`, `healthz/route.ts`, `lib/api.ts`, `.env.example` (`INTERNAL_API_URL=http://localhost:8080`). Remover o conteúdo de exemplo da home (a Task 7 a substitui).

- [ ] **Step 3: Verificar**

```bash
cd apps/web && pnpm gen:api && pnpm typecheck && pnpm lint && pnpm build
mkdir -p .next/standalone/.next && cp -r .next/static .next/standalone/.next/static && cp -r public .next/standalone/public
PORT=3000 HOSTNAME=127.0.0.1 node .next/standalone/server.js & sleep 3; curl -s localhost:3000/healthz; kill %1
```
Expected: `gen:api` gera `src/lib/api-types.ts`; typecheck/lint/build passam; `/healthz` → `{"status":"ok"}`. (O app roda como `node .next/standalone/server.js`, não por `next start`, porque `output: 'standalone'`.)

- [ ] **Step 4: Commit**

```bash
cd /Users/srdim/Labs/projects/agent-fic && git add apps/web apps/api/openapi.yaml Makefile && git commit -m "feat(web): next.js scaffold with shadcn, api proxy rewrite, openapi types"
```

---

### Task 7: UI de entrar/criar conta, guarda de rotas e Playwright

**Files:**
- Create: `apps/web/src/app/page.tsx`, `apps/web/src/app/entrar/page.tsx`, `apps/web/src/app/criar-conta/page.tsx`, `apps/web/src/app/inicio/page.tsx` (placeholder até a Task 8), `apps/web/src/components/auth/login-form.tsx`, `apps/web/src/components/auth/register-form.tsx`, `apps/web/src/components/auth/logout-button.tsx`, `apps/web/playwright.config.ts`, `apps/web/e2e/auth.spec.ts`, `scripts/e2e.sh`
- Modify: `apps/web/package.json` (scripts `test:e2e`), `Makefile`

**Interfaces:**
- `src/app/page.tsx` (Server Component, `export const dynamic = 'force-dynamic'`): `serverApi<MeResponse>('/v1/me')`; `ApiError` com status 401 → `redirect('/entrar')`; `me.household === null` → `redirect('/onboarding')`; senão `redirect('/inicio')`.
- `login-form.tsx` / `register-form.tsx` (client): campos com `<Label>` + `<Input>` (`name`, `email` type email, `password` type password, `autoComplete` adequado); botão submit desabilitado enquanto envia; em erro exibe mensagem em pt-BR do `ApiError.message` (ou "Não foi possível conectar. Tente novamente."); sucesso → `router.replace('/')` e `router.refresh()`. Textos: título "Entrar" / "Criar conta"; links cruzados "Criar conta" / "Já tenho conta".
- `logout-button.tsx`: `POST /v1/auth/logout` via `browserApi` → `router.replace('/entrar')` + `router.refresh()`.
- `inicio/page.tsx` placeholder (Task 7): se `GET /v1/me` 401 → `/entrar`; mostra "Olá, {name}" e `<LogoutButton />`.
- `playwright.config.ts`: `testDir: './e2e'`, `use: { baseURL: process.env.E2E_BASE_URL ?? 'http://localhost:3000', viewport: { width: 390, height: 844 } }`, `projects: [{ name: 'mobile-chromium', use: { ...devices['Desktop Chrome'], viewport: { width: 390, height: 844 } } }]`.
- `scripts/e2e.sh` (executável): descrito no Step 3.

- [ ] **Step 1: Escrever o e2e que falha**

`apps/web/e2e/auth.spec.ts`:
- `redireciona visitante para /entrar`: `page.goto('/')` → URL termina em `/entrar`.
- `cadastro leva ao onboarding`: em `/criar-conta`, preencher nome "Ana", e-mail único `ana+${Date.now()}@example.com`, senha "segredo123" → URL `/onboarding`.
- `login com senha errada mostra erro`: criar usuário via API pelo contexto do browser (`await page.request.post('/api/v1/auth/register', { data: { email, name: 'Ana', password: 'segredo123' } })`), depois `await page.request.post('/api/v1/auth/logout')`; em `/entrar` com e-mail certo e senha errada → texto "e-mail ou senha inválidos" visível e URL continua `/entrar`.
- `login correto e logout`: cadastrar pela UI (leva a `/onboarding`); criar casa via API (`await page.request.post('/api/v1/households', { data: { name: 'Casa Teste' } })` → 201); `page.goto('/inicio')` → mostra "Olá, Ana" e "Casa Teste"; clicar "Sair" → `/entrar`; visitar `/inicio` de novo → volta para `/entrar`.

- [ ] **Step 2: Criar `scripts/e2e.sh` e rodar vendo falhar**

`scripts/e2e.sh`:

```bash
#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DB_URL="${TEST_DATABASE_URL:-postgres://financas:financas@localhost:5432/financas?sslmode=disable}"
TRUNC='TRUNCATE households, users, sessions, invites, household_members RESTART IDENTITY CASCADE'
if [[ "${E2E_EXTERNAL_DB:-0}" != "1" ]]; then
  docker compose -f "$ROOT/docker-compose.yml" up -d --wait db
  docker compose -f "$ROOT/docker-compose.yml" exec -T db psql -U financas -d financas -c "$TRUNC" >/dev/null
else
  psql "$DB_URL" -c "$TRUNC" >/dev/null
fi
(cd "$ROOT/apps/api" && DATABASE_URL="$DB_URL" go run ./cmd/migrate up)
(cd "$ROOT/apps/api" && DATABASE_URL="$DB_URL" PORT=8080 go run ./cmd/api) & API_PID=$!
(cd "$ROOT/apps/web" && INTERNAL_API_URL=http://localhost:8080 pnpm build)
rm -rf "$ROOT/apps/web/.next/standalone/.next/static" "$ROOT/apps/web/.next/standalone/public"
cp -r "$ROOT/apps/web/.next/static" "$ROOT/apps/web/.next/standalone/.next/static"
cp -r "$ROOT/apps/web/public" "$ROOT/apps/web/.next/standalone/public"
(cd "$ROOT/apps/web" && PORT=3000 HOSTNAME=127.0.0.1 INTERNAL_API_URL=http://localhost:8080 node .next/standalone/server.js) & WEB_PID=$!
trap 'kill $API_PID $WEB_PID 2>/dev/null || true' EXIT
for _ in $(seq 1 60); do
  curl -fsS http://localhost:8080/healthz >/dev/null 2>&1 && curl -fsS http://localhost:3000/healthz >/dev/null 2>&1 && break
  sleep 1
done
cd "$ROOT/apps/web" && pnpm exec playwright test "$@"
```

Adicionar `"test:e2e": "playwright test"` em `apps/web/package.json`, `e2e: ; ./scripts/e2e.sh` no Makefile, e `chmod +x scripts/e2e.sh`. Instalar browser: `cd apps/web && pnpm exec playwright install chromium`. Rodar `./scripts/e2e.sh` → Expected: FAIL (páginas/redirects não existem).

- [ ] **Step 3: Implementar páginas e componentes**

Layout das páginas de auth: container centralizado `max-w-sm mx-auto px-4 pt-16`, `<Card>` com título e formulário; `use client` nos forms; `aria-live="polite"` na mensagem de erro. Em `inicio/page.tsx` (placeholder) tratar `ApiError` 401 com `redirect('/entrar')`.

- [ ] **Step 4: Rodar e ver passar**

```bash
./scripts/e2e.sh
```
Expected: PASS (4 testes). Conferir visualmente em viewport 390px (`pnpm dev` + navegador) que os campos não dão zoom/overflow e os alvos de toque têm ≥ 44px.

- [ ] **Step 5: Commit**

```bash
git add apps/web scripts/e2e.sh Makefile && git commit -m "feat(web): login, register, logout and route guard with playwright e2e"
```

---

### Task 8: Onboarding (criar casa / aceitar convite) e página da casa

**Files:**
- Create: `apps/web/src/app/onboarding/page.tsx`, `apps/web/src/app/inicio/page.tsx` (substituir), `apps/web/src/components/household/onboarding-forms.tsx`, `apps/web/src/components/household/invite-card.tsx`, `apps/web/src/components/household/members-card.tsx`, `apps/web/e2e/household.spec.ts`

**Interfaces:**
- `onboarding/page.tsx` (Server Component): `serverApi<MeResponse>('/v1/me')`; 401 → `/entrar`; `me.household !== null` → `redirect('/inicio')`; renderiza dois cards: "Criar minha casa" (`Input` nome + botão; `browserApi<CreateHouseholdResponse>('/v1/households', { method: 'POST', body: JSON.stringify({ name }) })` → `router.replace('/inicio'); router.refresh()`) e "Entrar com um convite" (`Input` código + botão; `browserApi('/v1/invites/accept', { method: 'POST', body: JSON.stringify({ code }) })` → idem; erro exibido em pt-BR).
- `inicio/page.tsx` (Server Component): `me = serverApi('/v1/me')` (401 → `/entrar`; `household === null` → `/onboarding`); `current = serverApi<CurrentHouseholdResponse>('/v1/households/current')`; mostra "Olá, {me.user.name}" no cabeçalho (mantém o texto do e2e de auth da Task 7), nome da casa, papel ("Dono(a)"/"Membro"), `<MembersCard household={current.household} members={current.members} canRemove={role==='owner'} currentUserId={me.user.id} />`, `<InviteCard />` só se `role === 'owner'`, `<LogoutButton />`.
- `invite-card.tsx` (client): botão "Gerar código de convite" → `browserApi<InviteResponse>('/v1/households/invites', { method: 'POST' })`; exibe o código em fonte mono (`select-all`) e "válido até {data pt-BR}".
- `members-card.tsx` (client): lista nome, e-mail, papel; se `canRemove` e membro não é o próprio usuário, botão "Remover" → abre `AlertDialog` do shadcn (adicionar via `pnpm dlx shadcn@latest add alert-dialog`) com botão de confirmação "Confirmar remoção" → `browserApi('/v1/households/members/' + id, { method: 'DELETE' })` → `router.refresh()`.

- [ ] **Step 1: Escrever o e2e que falha** (`e2e/household.spec.ts`)

- `dono cria casa, convida e membro entra`: contexto A cadastra (`dono+${Date.now()}@example.com`), em `/onboarding` preenche "Casa da Ana" e cria → `/inicio` mostra "Casa da Ana" e "Dono(a)"; clica "Gerar código de convite", lê o código do elemento `data-testid="invite-code"`. Contexto B (novo browser context) cadastra outro e-mail, em `/onboarding` preenche o código e aceita → `/inicio` mostra "Casa da Ana", "Membro", e a lista com os dois e-mails; B **não** vê o botão "Gerar código de convite".
- `dono remove membro`: no contexto A, recarregar `/inicio`, clicar "Remover" do membro e "Confirmar remoção" no diálogo → lista fica só com o dono; no contexto B, recarregar `/inicio` → redireciona para `/onboarding`.
- `usuário com casa é redirecionado do onboarding`: contexto A com casa em `/onboarding` → `/inicio`.

- [ ] **Step 2: Rodar e ver falhar**

```bash
./scripts/e2e.sh household
```
Expected: FAIL.

- [ ] **Step 3: Implementar páginas e componentes**

Adicionar `data-testid="invite-code"` no código exibido; textos de papel: owner → "Dono(a)", member → "Membro". `force-dynamic` nas páginas que leem sessão.

- [ ] **Step 4: Rodar e ver passar**

```bash
./scripts/e2e.sh
```
Expected: PASS (7 testes no total, incluindo os de auth da Task 7).

- [ ] **Step 5: Commit**

```bash
git add apps/web && git commit -m "feat(web): onboarding, household page, invite and member management"
```

---

### Task 9: Containers, `fly.toml` dos dois apps e guia de deploy

**Files:**
- Create: `apps/api/Dockerfile`, `apps/api/.dockerignore`, `apps/api/fly.toml`, `apps/web/Dockerfile`, `apps/web/.dockerignore`, `apps/web/fly.toml`, `docs/deploy.md`

**Interfaces:**
- `apps/api/Dockerfile` (contexto `apps/api`): stage `golang:1.25-alpine` → `WORKDIR /src`, `COPY go.mod go.sum ./`, `RUN go mod download`, `COPY . .`, build `CGO_ENABLED=0 /api` (`./cmd/api`) e `/migrate` (`./cmd/migrate`) com `-trimpath -ldflags="-s -w"`; runtime `gcr.io/distroless/static-debian12:nonroot`, copia `/api` e `/migrate`, `EXPOSE 8080`, `CMD ["/api"]`.
- `apps/web/Dockerfile` (contexto `apps/web`): `ARG INTERNAL_API_URL=http://financas-api.internal:8080`; stage `node:22-alpine` + `corepack enable` → copia `package.json pnpm-lock.yaml`, `pnpm install --frozen-lockfile`, copia o resto, `ENV INTERNAL_API_URL=$INTERNAL_API_URL`, `pnpm build`; runtime `node:22-alpine`, `USER node`, `WORKDIR /app`, copia `.next/standalone`, `.next/static`, `public`, `ENV NODE_ENV=production PORT=3000 HOSTNAME=0.0.0.0`, `CMD ["node","server.js"]`.
- `apps/api/fly.toml`: `app = "financas-api"`, `primary_region = "gru"`, `[build] dockerfile = "Dockerfile"`, `[deploy] release_command = "/migrate up"`, `[env]` `APP_ENV="production"`, `PORT="8080"`, `COOKIE_NAME="__Host-fd_session"`, `COOKIE_SECURE="true"`, `[http_service]` `internal_port=8080`, `force_https=false`, `auto_stop_machines=false`, `auto_start_machines=true`, `min_machines_running=1`; `[[http_service.checks]]` GET `/readyz` (`interval 15s`, `timeout 2s`, `grace_period 10s`). **Sem IP público** (não alocar IPs para esse app; a porta interna é alcançável só via 6PN).
- `apps/web/fly.toml`: `app = "financas-web"`, `primary_region = "gru"`, `[build] dockerfile = "Dockerfile"`, `[build.args] INTERNAL_API_URL = "http://financas-api.internal:8080"`, `[env] NODE_ENV="production"`, `[http_service]` `internal_port=3000`, `force_https=true`, `auto_stop_machines=false`, `auto_start_machines=true`, `min_machines_running=1`, `[[http_service.checks]]` GET `/healthz`.
- `docs/deploy.md`: passo a passo (pré-requisitos `flyctl` + `fly auth login`; criar Postgres gerenciado em `gru` — Fly MPG ou Neon — e obter `DATABASE_URL`; `fly apps create` para os dois apps (ou editar `app`/`INTERNAL_API_URL` se o nome estiver em uso); `fly secrets set -a <api> DATABASE_URL=...`; deploy api a partir de `apps/api` com `fly deploy --remote-only`; conferir `fly ips list -a <api>` vazio; deploy web a partir de `apps/web` com `fly deploy --remote-only`; alocar IPs públicos só no web (`fly ips allocate-v4 --shared` / `v6`); smoke: `curl https://<web>/healthz`, `curl -i https://<web>/api/v1/me` → 401 `unauthenticated`, `fly proxy 8080:8080 -a <api>` + `curl localhost:8080/readyz`; como rodar as migrações (automático via `release_command`); variáveis `FLY_API_TOKEN`, `FLY_API_APP`, `FLY_WEB_APP` do CI).

- [ ] **Step 1: Escrever Dockerfiles, `.dockerignore` (excluir `.next`, `node_modules`, `e2e`, `playwright-report`) e `fly.toml`**

- [ ] **Step 2: Validar build e execução local dos containers**

```bash
cd /Users/srdim/Labs/projects/agent-fic
docker compose up -d --wait db
docker build -t financas-api apps/api
docker build -t financas-web --build-arg INTERNAL_API_URL=http://api:8080 apps/web
docker network create financas-test 2>/dev/null || true
docker run --rm --network financas-test -e DATABASE_URL='postgres://financas:financas@host.docker.internal:5432/financas?sslmode=disable' financas-api /migrate up
```
(alternativa sem `host.docker.internal`: conectar `db` à rede `financas-test` via `docker network connect financas-test $(docker compose ps -q db)` e usar host `db`). Subir `api` e `web` na mesma rede com as envs `DATABASE_URL`, `PORT=8080`, `APP_ENV=production`, `COOKIE_NAME=__Host-fd_session`, `COOKIE_SECURE=false` (local é http) e `INTERNAL_API_URL=http://api:8080`, mapeando `-p 8080:8080 -p 3000:3000`. Conferir:
- `curl -s localhost:8080/healthz` → `{"status":"ok"}`; `curl -s localhost:8080/readyz` → `{"status":"ok"}`;
- `curl -s localhost:3000/healthz` → `{"status":"ok"}`;
- `curl -s -i localhost:3000/api/v1/me` → 401 com `{"error":{"code":"unauthenticated",...}}` (prova o rewrite);
- `curl -s -i -X POST localhost:3000/api/v1/auth/register -H 'content-type: application/json' -d '{"email":"smoke@example.com","name":"Smoke","password":"segredo123"}'` → 201 com `Set-Cookie`.
Limpar containers/rede depois (`docker rm -f ...`).

- [ ] **Step 3: Validar configs do Fly**

```bash
cd apps/api && fly config validate -c fly.toml 2>&1 | tail -5 || true
cd ../web && fly config validate -c fly.toml 2>&1 | tail -5 || true
```
Expected: configs reconhecidas (`flyctl` pode pedir login; se não estiver instalado/autenticado, revisar campos manualmente contra os valores acima e registrar no commit que a validação fica para o primeiro deploy). Verificar que `fly.toml` da api não contém alocação de IP e que o web tem `INTERNAL_API_URL` igual ao nome do app da api + `.internal:8080`.

- [ ] **Step 4: Commit**

```bash
cd /Users/srdim/Labs/projects/agent-fic && git add apps/api/Dockerfile apps/api/.dockerignore apps/api/fly.toml apps/web/Dockerfile apps/web/.dockerignore apps/web/fly.toml docs/deploy.md && git commit -m "build: dockerfiles, fly configs and deploy guide"
```

---

### Task 10: CI/CD no GitHub Actions

**Files:**
- Create: `.github/workflows/ci.yml`, `.github/workflows/deploy.yml`
- Modify: `Makefile` (target `ci`)

**Interfaces:**
- `ci.yml`: em `pull_request` e `push` para `main`:
  - job `api`: `services.postgres` (`postgres:17-alpine`, env `POSTGRES_USER/PASSWORD/DB=financas`, porta `5432:5432`, healthcheck `pg_isready -U financas -d financas`); `actions/checkout`; `actions/setup-go` (`go-version-file: apps/api/go.mod`); `golangci/golangci-lint-action` em `apps/api`; `go vet ./...` e `go test -race ./...` em `apps/api` com `TEST_DATABASE_URL=postgres://financas:financas@localhost:5432/financas?sslmode=disable`.
  - job `web`: `pnpm/action-setup` (v4), `actions/setup-node` (22, cache pnpm, `cache-dependency-path: apps/web/pnpm-lock.yaml`); em `apps/web`: `pnpm install --frozen-lockfile`, `pnpm gen:api`, `git diff --exit-code src/lib/api-types.ts`, `pnpm lint`, `pnpm typecheck`, `pnpm build`.
  - job `e2e`: `needs: [api, web]`; service postgres igual; instala Go, pnpm, node, `sudo apt-get update && sudo apt-get install -y postgresql-client` (se `psql` não vier no runner), `cd apps/web && pnpm install --frozen-lockfile && pnpm exec playwright install --with-deps chromium`, depois `E2E_EXTERNAL_DB=1 TEST_DATABASE_URL=... ./scripts/e2e.sh` (com `DATABASE_URL` do mesmo Postgres).
- `deploy.yml`: disparado por `workflow_run` (`workflows: [CI]`, `types: [completed]`, condição `github.event.workflow_run.conclusion == 'success'` e branch `main`): job `deploy` no environment `production`, checkout com `ref: ${{ github.event.workflow_run.head_sha }}`, `superfly/flyctl-actions/setup-flyctl@master`, `flyctl deploy --remote-only -a ${{ vars.FLY_API_APP }}` em `apps/api`, `flyctl deploy --remote-only -a ${{ vars.FLY_WEB_APP }} --build-arg INTERNAL_API_URL=http://${{ vars.FLY_API_APP }}.internal:8080` em `apps/web`; `env: FLY_API_TOKEN: ${{ secrets.FLY_API_TOKEN }}`. Fallback se `vars.FLY_API_APP`/`FLY_WEB_APP` não existirem: usar `financas-api`/`financas-web` (`${{ vars.FLY_API_APP || 'financas-api' }}`).
- `Makefile` `ci`: `db-up`, `test-api` (com `-race`), e na web `pnpm install --frozen-lockfile && pnpm gen:api && pnpm lint && pnpm typecheck && pnpm build` — mesma sequência dos jobs.

- [ ] **Step 1: Escrever os workflows e o target `ci`**

- [ ] **Step 2: Validar localmente**

```bash
cd /Users/srdim/Labs/projects/agent-fic && make ci && ./scripts/e2e.sh
```
Expected: todos os passos verdes localmente. Se `actionlint` estiver disponível, rodar `actionlint .github/workflows/*.yml` (esperado: sem erros). Sem `actionlint`, validar YAML com `ruby -ryaml -e 'YAML.load_file(ARGV[0])' .github/workflows/ci.yml` (idem `deploy.yml`).

- [ ] **Step 3: Provar no GitHub (manual, quando houver remoto)**

Criar o repositório remoto, `git push -u origin main`, aguardar os 4 checks verdes; com `FLY_API_TOKEN`/`FLY_API_APP`/`FLY_WEB_APP` configurados, o `deploy` roda e o smoke de `docs/deploy.md` passa. Se o remoto ainda não existir, registrar no commit que este passo fica pendente de remoto.

- [ ] **Step 4: Commit**

```bash
git add .github Makefile && git commit -m "ci: test, lint, e2e and fly deploy workflows"
```

---

## Critério de saída da Fase 1

- `make ci` e `./scripts/e2e.sh` verdes localmente.
- Fluxo completo em produção no Fly (`gru`): criar conta → criar casa → gerar convite → segunda conta aceita → lista de membros → remover membro → sair/login.
- `curl -i https://<web>/api/v1/me` → 401 `unauthenticated`; `fly ips list -a <api>` vazio; `/healthz` e `/readyz` ok; `release_command` aplicou a migração no deploy.
- Próximo plano: Fase 2 — Núcleo financeiro.
