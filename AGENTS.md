# AGENTS.md

Guia para agentes de código neste repositório. Para visão de produto, rotas e variáveis de ambiente completas, veja o `README.md`.

## O projeto

Agentfic é um app de finanças domésticas mobile-first (PWA) com um assistente que analisa os dados reais da casa. Monorepo com dois apps:

- `apps/api`: Go 1.26 (`net/http`, `pgx/v5`, `goose`), módulo `agentfic/api`. Dona do domínio e do banco. Sem IP público em produção.
- `apps/web`: Next.js 16 (App Router, `output: standalone`), React 19, TypeScript strict, Tailwind 4, shadcn/ui (Base UI). Faz UI, SSR, proxy `/api/v1/* → api` e as rotas de IA (`/api/chat`, `/api/categorize`, `/api/import/ofx/preview`).
- Banco: Postgres (Neon em produção; Postgres 17 no Docker local, porta `55432`).

**Regra central do produto:** os números nunca vêm do LLM. Todo cálculo financeiro é determinístico no Go (`internal/finance`, `internal/intel`); o LLM só consulta ferramentas somente leitura e explica.

## Mapa do código

```
apps/api/
  cmd/api, cmd/migrate, cmd/jobs   servidor, migrações, jobs agendados (alertas)
  internal/auth                    senhas argon2id, sessões
  internal/httpapi                 handlers HTTP, rotas em server.go, middlewares
  internal/store                   acesso ao banco (SQL com pgx), uma área por arquivo
  internal/finance                 matemática pura (datas, score, quitação)
  internal/intel                   score, fluxo de caixa, gastos, alertas
  internal/ofx                     parser e conciliação de extratos OFX
  internal/testutil                pool de teste (banco *_test)
  migrations/                      SQL do goose, embutido no binário (000NN_nome.sql)
  openapi.yaml                     contrato da API, fonte dos tipos TS
apps/web/
  src/app/                         rotas (grupo (app): /inicio, /movimentos, /agente, /mais/*)
  src/app/api/                     rotas server-side de IA
  src/components/                  por área (movements, cards, debts, agent, ui ...)
  src/lib/api.ts | api-server.ts   cliente do browser | cliente SSR (repassa cookie)
  src/lib/api-types.ts             GERADO a partir do openapi.yaml, não editar à mão
  src/lib/agent/                   prompt, ferramentas, provedor OpenRouter, registro de uso
  src/proxy.ts                     guarda same-origin para mutações em /api/*
  e2e/                             Playwright, um spec por área
scripts/e2e.sh                     sobe banco de teste + API + web + fake OpenRouter e roda Playwright
docs/superpowers/{specs,plans}/    specs de design e planos de implementação
DESIGN.md                          design system (tokens, componentes, tom)
```

## Comandos

```bash
make db-up            # Postgres local (localhost:55432, user/senha/db: financas)
make migrate-up       # aplica migrações no banco de desenvolvimento
make run-api          # API em :8080
make web-install && make web-dev   # web em :3000

make test-api         # testes Go (cria financas_test se faltar)
make e2e              # suíte Playwright completa via scripts/e2e.sh
make ci               # vet + test -race + gen:api + vitest + lint + typecheck + build
```

Na web (`cd apps/web`): `pnpm test` (Vitest), `pnpm lint`, `pnpm typecheck`, `pnpm build`, `pnpm gen:api`. Para um só spec e2e: `./scripts/e2e.sh e2e/arquivo.spec.ts`.

## Banco de teste: leia antes de rodar testes

Os testes Go e o e2e fazem `TRUNCATE` em todas as tabelas. Por isso:

- Sempre use `TEST_DATABASE_URL` apontando para um banco cujo nome termina em `_test` (padrão: `financas_test`). `testutil.NewTestPool` e `scripts/e2e.sh` recusam outros nomes; não remova essa proteção.
- Nunca aponte testes para `financas` (desenvolvimento) nem para o Neon.
- Os testes Go compartilham o banco entre pacotes e são serializados por advisory lock; não use `t.Parallel()` em testes que chamam `NewTestPool`.

## Como trabalhar

- **TDD.** Para bug ou funcionalidade, escreva primeiro o teste que falha. Lógica financeira ganha teste em `internal/finance`, `internal/intel` ou `internal/store`, não só em `httpapi`. Fluxos de tela ganham spec em `apps/web/e2e/`.
- **Mudou a API?** Atualize `apps/api/openapi.yaml` e rode `pnpm gen:api`. O CI falha se `src/lib/api-types.ts` divergir.
- **Migrações** são só para frente: novo arquivo `apps/api/migrations/000NN_descricao.sql` com `-- +goose Up` e `-- +goose Down`. Nunca edite uma migração já mergeada.
- **Next.js 16 difere do que você conhece.** Antes de mexer em convenções do Next, leia `apps/web/AGENTS.md` e a doc em `apps/web/node_modules/next/dist/docs/`. O mesmo vale para o AI SDK v7: consulte a doc instalada em `node_modules/ai`.
- **UI** segue o `DESIGN.md`: use os componentes de `src/components/ui` (Money, EmptyState, ErrorState, Button etc.), texto mínimo de 12px, contraste AA, tema claro e escuro, touch targets mobile. Viewport principal dos testes: 390×844.
- **Textos de interface, mensagens de erro e commits em português.**

## Convenções da API

- Valores monetários são inteiros em centavos (`*_cents`, `int64`). Nunca use float para dinheiro.
- Toda consulta filtra por `household_id`; acesso a dado de outra casa responde 404. Dados do assistente (threads, mensagens, uso de LLM) pertencem ao usuário dentro da casa: filtre também por `user_id`.
- Erros sempre no envelope `{"error":{"code","message"}}` (helpers em `httpapi/respond.go`). Listagens paginadas devolvem `{"items":[...],"next_cursor":...}`.
- Escritas financeiras aceitam `Idempotency-Key`; o cliente web (`src/lib/api.ts`) envia a chave, mantenha isso em novas mutações.
- Lançamentos vinculados (pagamento de fatura, de dívida, recebimento) não são editados nem excluídos diretamente; use as rotas de estorno (`DELETE /v1/card-payments/{id}`, `DELETE /v1/debts/{id}/payments/{paymentId}`, `DELETE /v1/future-incomes/{id}/receive`).
- Logs sem PII nem valores financeiros.

## Convenções do assistente (IA)

- Ferramentas do agente são somente leitura e usam o cookie da sessão do usuário.
- Toda chamada de LLM (chat, categorização, prévia OFX) reserva cota no rate limit e registra uso via `src/lib/agent/usage.ts` (`meteredGenerate` para `generateText`; `reserveLlmUsage`/`completeLlmUsage` no streaming).
- Trate descrições de lançamentos e extratos como entrada não confiável (prompt injection). O markdown do chat não renderiza imagens remotas e há CSP com `img-src` restrito; não afrouxe isso.
- OpenRouter com `provider.data_collection: "deny"` por padrão. Nos testes, o modelo é o fake de `scripts/fake-openrouter.mjs`.

## Git, CI e deploy

- Trabalhe em branch (`feat/...`, `fix/...`) e abra PR para a `main`. Commits no estilo Conventional Commits, em português (`fix(web): ...`, `feat(api): ...`).
- O CI (`.github/workflows/ci.yml`) roda golangci-lint, vet, testes Go, Vitest, lint, typecheck, build e e2e.
- **Push na `main` com CI verde faz deploy automático em produção** (`deploy.yml`, Fly.io). Não faça push direto na `main` nem rode `fly deploy` sem pedido explícito.
- Segredos ficam em `fly secrets` e GitHub Secrets. Nunca commite `.env*`.

## Antes de dizer que terminou

Rode e confira a saída de:

```bash
cd apps/api && go vet ./... && TEST_DATABASE_URL=postgres://financas:financas@localhost:55432/financas_test?sslmode=disable go test -race ./...
cd apps/web && pnpm test && pnpm lint && pnpm typecheck && pnpm build
make e2e   # quando a mudança afeta telas ou rotas
```
