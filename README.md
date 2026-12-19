# Finanças Domésticas — AI-First

Sistema financeiro doméstico **mobile-first** (PWA) com um **agente especialista** que
analisa os dados reais da casa, monta estratégia de quitação de dívidas e avisa
quando a saúde financeira pede atenção.

> **Status:** Fases 1–5 concluídas e no ar no Fly.io — fundação (auth, casa,
> convites, deploy), núcleo financeiro (API + UI mobile), inteligência
> determinística (score de saúde, fluxo de caixa, simulação de quitação, alertas
> com job agendado), agente especialista no chat (ferramentas somente leitura,
> cards generativos, histórico e custo por uso) e polimento (PWA instalável com
> fallback offline, LGPD com exportação/exclusão, a11y mobile, guarda
> same-origin, uso diário e roteiro de avaliação do agente).

- **Produção:** https://financas-domestica-web.fly.dev
- **Banco:** Neon Postgres em São Paulo (`sa-east-1`), branch `production`
- **Foco do produto:** registrar o dia a dia sem atrito e transformar os dados em
  análise e ação confiável — **os números nunca vêm do LLM**: cálculo é
  determinístico no Go; o LLM só consulta ferramentas e explica.

## Arquitetura

```
┌──────────────┐   HTTPS    ┌──────────────────────────┐  rede 6PN  ┌────────────────────┐
│ PWA (React)  │ ─────────▶ │ web · Next.js (público)  │ ─────────▶ │ api · Go (interno) │
│ mobile-first │  mesmo     │ UI + SSR + /api/chat     │  /v1/*     │ auth, casa,        │
└──────────────┘  domínio   │ rewrite /api/v1 → api    │  cookie    │ ledger, dívidas,   │
                            └──────────────────────────┘            │ analytics, alertas │
                                                                     └─────────┬──────────┘
                                                                               │
                                                                               ▼
                                                                         Neon Postgres
```

- **`apps/web`** — Next.js (App Router, `output: standalone`) + TypeScript strict +
  Tailwind CSS + shadcn/ui. Faz a UI, o SSR autenticado (repassa o cookie para a
  API interna), o proxy same-origin `/api/v1/*` e o chat `POST /api/chat`
  (assistant-ui + AI SDK v7 + OpenRouter) com ferramentas somente leitura.
- **`apps/api`** — Go (`net/http`, `pgx/v5`, `goose` embutido, `argon2id`),
  **sem IP público** (só rede privada `financas-domestica-api.internal:8080`).
  Dona do domínio e do banco. `cmd/migrate` roda no `release_command` do deploy.
- **Banco** — Postgres gerenciado na região de São Paulo. Em produção a API usa a
  connection string direta (`DATABASE_URL_UNPOOLED` do Neon).
- **Deploy** — Fly.io, região `gru`, uma máquina por app:
  `financas-domestica-api` (interno) e `financas-domestica-web` (público).
  Push na `main` com CI verde → GitHub Actions deploya API (com migrações) e Web.

### Decisões de segurança e privacidade

- Senhas com **argon2id** (`m=64MiB, t=3, p=2`); sessões opacas de 32 bytes com
  apenas SHA-256 no banco; TTL 30 dias renovado ao usar.
- Cookie de sessão `HttpOnly`, `SameSite=Lax`, `Path=/`; em produção `Secure` e
  prefixo `__Host-` (`__Host-fd_session`).
- Rate limit de login por e-mail (10 falhas / 15 min) e do chat por usuário/hora
  (20 por padrão, contado em `llm_usage` no Postgres, funciona com múltiplas
  máquinas); corpo JSON limitado a 1 MiB; erros sempre no envelope
  `{"error":{"code","message"}}`.
- Isolamento por household em todas as consultas; acesso cruzado responde 404/403.
  Threads e mensagens do agente pertencem ao usuário dentro da casa.
- API sem IP público; banco acessível só pela rede privada / TLS; segredos só em
  `fly secrets` e GitHub Secrets; logs sem PII nem valores financeiros.
- Agente é somente leitura na v1: todas as ferramentas usam o cookie da sessão e
  os números vêm de cálculos determinísticos no Go; o LLM só consulta e explica.
  Texto do modelo e dados de ferramentas são renderizados como texto puro, nunca
  HTML; o OpenRouter recebe `provider.data_collection: "deny"`.
- Mutações em `/api/*` passam por `src/proxy.ts` no Next e exigem origem
  same-origin (`Origin`/`Sec-Fetch-Site`), além de `SameSite=Lax` no cookie.
- LGPD: consentimento com link para `/privacidade` no cadastro; exportação JSON
  completa da casa (`GET /v1/households/export`) e exclusão em cascata de casa
  (`DELETE /v1/households`, dono) ou conta (`DELETE /v1/me`) em `/mais/casa`.
- PWA: manifest + ícones + service worker (`public/sw.js`) cacheiam apenas shell
  estático e `/offline`; `/api/*` e HTML autenticado nunca são cacheados; sem
  escrita offline.

## Stack

| Camada | Tecnologia |
|---|---|
| Frontend | React 19, Next.js 16 (App Router), TypeScript strict, Tailwind CSS 4, shadcn/ui (Base UI) |
| Agente | assistant-ui, Vercel AI SDK v7, `@openrouter/ai-sdk-provider`, OpenRouter |
| Backend | Go 1.26+, `net/http`, `pgx/v5`, `goose` (migrações embutidas), `argon2id` |
| Banco | Postgres (Neon em `sa-east-1` em produção; Postgres 17 no Docker local em `55432`) |
| Testes | `go test -race`, Playwright (viewport mobile 390×844), golangci-lint v2 |
| Infra | Docker multi-stage, Fly.io (`gru`), GitHub Actions |

## Estrutura do repositório

```
apps/
  api/                    módulo Go "agentfic/api"
    cmd/api/              servidor HTTP
    cmd/migrate/          runner de migrações (up | down | status)
    internal/{auth,config,httpapi,store,testutil}/
    migrations/           SQL do goose embutido no binário
    openapi.yaml          contrato OpenAPI 3.1 (fonte dos tipos TS)
    Dockerfile, fly.toml
  web/                    projeto pnpm autocontido (lockfile próprio)
    src/app/              /, /entrar, /criar-conta, /onboarding, /healthz e route group (app):
                          /inicio, /movimentos, /agente, /mais/* (casa, contas, categorias,
                          cartoes, entradas-futuras, dividas)
    src/components/       shell, auth, household, quick-add, movements, accounts,
                          categories, cards, future-incomes, debts, ui (shadcn)
    src/lib/              api.ts (browser), api-server.ts (SSR), api-types.ts (gerado), format.ts
    e2e/                  spec por área (auth, household, nav, dashboard, quickadd,
                          movements, accounts, cards, future-incomes, debts, phase2-flow)
    Dockerfile, fly.toml, playwright.config.ts
scripts/e2e.sh            orquestra Postgres + API + Web + Playwright
docs/
  deploy.md               passo a passo de deploy e operação no Fly/Neon
  superpowers/specs/      design do produto (spec)
  superpowers/plans/      planos de implementação por fase
docker-compose.yml        Postgres 17 local (porta 55432)
neon.ts, package.json     vínculo do projeto Neon (via `neon init`)
Makefile                  atalhos de desenvolvimento
```

## Rodando localmente

Pré-requisitos: Go 1.26+, Node 22+, pnpm 10, Docker (para o Postgres local),
`psql` opcional.

```bash
make db-up          # sobe o Postgres local (localhost:55432; user/pass/db: financas)
make migrate-up     # aplica as migrações
make run-api        # API Go em http://localhost:8080 (healthz, readyz, /v1/*)

make web-install    # instala dependências da web
make web-dev        # Next.js em http://localhost:3000 (rewrite /api/v1 → :8080)
```

Crie `apps/web/.env.local` se precisar sobrescrever o alvo da API:

```
INTERNAL_API_URL=http://localhost:8080
```

### Variáveis de ambiente

**API** (`apps/api`):

| Variável | Default | Descrição |
|---|---|---|
| `DATABASE_URL` | — (obrigatória) | connection string Postgres |
| `PORT` | `8080` | porta HTTP |
| `APP_ENV` | `dev` | `dev` ou `production` |
| `COOKIE_NAME` | `fd_session` | em produção precisa do prefixo `__Host-` |
| `COOKIE_SECURE` | `false` | em produção precisa ser `true` |
| `SESSION_TTL` | `720h` | validade da sessão |
| `LOG_LEVEL` | `info` | `debug`/`info`/`warn`/`error` |

**Web** (`apps/web`):

| Variável | Default | Descrição |
|---|---|---|
| `INTERNAL_API_URL` | `http://localhost:8080` | URL da API (lida em build para o rewrite e em runtime no SSR) |

## Testes e qualidade

```bash
make test-api      # go test ./... (integração roda com TEST_DATABASE_URL; sem ela, é skip)
make ci            # db-up + go vet + go test -race + install + gen:api + lint + typecheck + build
make e2e           # ./scripts/e2e.sh: banco + migrate + API + build/web + Playwright (7 testes)
```

- Testes Go de integração usam `TEST_DATABASE_URL` (o `Makefile` aponta para o
  Postgres do compose em `localhost:55432`; em CI, service container na `5432`).
- O Playwright local usa o **Chrome instalado** (`channel: "chrome"`); em CI
  (`CI=true`) usa o Chromium baixado por `playwright install`. Para forçar:
  `E2E_CHANNEL=chrome|chromium`.
- Contrato: `pnpm --dir apps/web gen:api` regenera `src/lib/api-types.ts` a partir
  de `apps/api/openapi.yaml`; o CI falha se houver divergência.

## API

Autenticação por cookie de sessão (ou `Authorization: Bearer <token>`). Contrato
completo em `apps/api/openapi.yaml`. Listagens paginadas retornam
`{"items":[...],"next_cursor":...}`; escritas financeiras POST aceitam
`Idempotency-Key` (replay devolve `Idempotent-Replayed: true`).

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/v1/auth/register` | cria conta (e-mail normalizado) e inicia sessão |
| `POST` | `/v1/auth/login` | inicia sessão (rate limit por e-mail) |
| `POST` | `/v1/auth/logout` | revoga a sessão e limpa o cookie |
| `GET` | `/v1/me` | usuário autenticado e casa atual (ou `null`) |
| `POST` | `/v1/households` | cria a casa (usuário vira owner) |
| `GET` | `/v1/households/current` | casa atual e membros |
| `POST` | `/v1/households/invites` | gera código de convite, uso único, 7 dias (owner) |
| `POST` | `/v1/invites/accept` | aceita convite e entra como membro |
| `DELETE` | `/v1/households/members/{userId}` | remove membro (owner) |
| `DELETE` | `/v1/households` | apaga a casa em cascata (owner) |
| `GET` | `/healthz` · `/readyz` | liveness · readiness (inclui ping no banco) |

### Fase 2A — núcleo financeiro

| Método | Rotas | Descrição |
|---|---|---|
| `GET/POST` · `PATCH/DELETE` | `/v1/categories`, `/v1/categories/{id}` | categorias (11 padrão semeadas na casa), arquivar, excluir só sem uso |
| `GET/POST` · `GET/PATCH` | `/v1/bank-accounts`, `/v1/bank-accounts/{id}` | contas com saldo derivado (inicial + receitas − despesas) |
| `GET/POST` · `GET/PATCH/DELETE` | `/v1/transactions`, `/v1/transactions/{id}` | lançamentos manuais; vinculados não editam/excluem direto |
| `POST` | `/v1/transfers` | transferência entre contas (2 linhas, mesmo `transfer_group_id`) |
| `GET/POST` · `GET/PATCH` | `/v1/credit-cards`, `/v1/credit-cards/{id}` | cartões com `used_cents`/`available_cents` |
| `GET` · `POST` | `/v1/credit-cards/{id}/invoices` · `/v1/credit-cards/{id}/payments` | faturas derivadas por ciclo (parcelas/pagamentos) e pagamento total/parcial |
| `GET/POST` · `GET/PATCH/DELETE` | `/v1/purchases`, `/v1/purchases/{id}` | compras parceladas (1..60x, sobra na 1ª parcela) |
| `GET/POST` · `PATCH/DELETE` · `POST` | `/v1/future-incomes`, `/v1/future-incomes/{id}`, `.../receive`, `.../cancel` | entradas futuras (`once`/`monthly`), receber gera transação e avança a data |
| `GET/POST` · `GET/PATCH/DELETE` · `POST` | `/v1/debts`, `/v1/debts/{id}`, `.../payments`, `.../balance-updates` | dívidas declaradas, pagamentos (categoria "Dívidas" por padrão) e histórico de saldo |
| `GET` | `/v1/movements` | movimentos unificados (transações + compras) com filtros e cursor |
| `GET` | `/v1/dashboard` | saldos, cartões/fatura corrente, dívidas ativas, resumo do mês e últimos movimentos |

### Fase 3 — inteligência determinística

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/v1/health-score` | score 0–100 (v1: comprometimento 30, folga 20, liquidez 25, peso das dívidas 25), faixa, componentes explicados; `insufficient_data` quando não há renda de referência |
| `GET` | `/v1/cashflow?days=30\|60\|90` | projeção diária com entradas futuras, faturas e parcelas de dívidas; menor saldo e primeira data negativa |
| `POST` | `/v1/debt-strategies/simulate` | simula avalanche/snowball/(custom) com aporte extra, alerta de folga, premissas e comparação |
| `GET` | `/v1/alerts` | alertas da casa (avalia as 9 regras determinísticas sob demanda; dedupe por período) + `unread_count` |
| `POST` | `/v1/alerts/{id}/read` · `/v1/alerts/read-all` | marca um/todos como lidos |

O job `cmd/jobs` (`/jobs` na imagem da API) roda as mesmas regras para todas as casas e
atualiza os snapshots mensais do score — agende com `fly machine run <imagem> /jobs --schedule hourly ...` (ver `docs/deploy.md`).

### Fase 5 — polimento, LGPD e PWA

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/v1/households/export` | exporta todos os dados da casa em JSON (LGPD), sem hashes/segredos |
| `DELETE` | `/v1/me` | exclui a conta em cascata; se dono, apaga também a casa |
| `POST` | `/v1/me/password` | troca a senha (verifica a atual, revoga sessões e emite novo cookie) |
| `POST` | `/v1/households/reset` | reset da casa (dono): apaga dados financeiros/conversas/uso e recria categorias padrão, mantendo login, casa e membros |
| `GET` | `/v1/llm-usage/summary` | resumo mensal + bloco `today` (dia de São Paulo) de chamadas/tokens/custo |
| `POST` | `/v1/ofx/preview` | lê extrato OFX de conta bancária (multipart, até 2 MiB) e devolve prévia conciliada: novos, já importados/conciliados e lançamentos do app fora do extrato |
| `POST` | `/v1/ofx/import` | grava a importação conciliada em transação (idempotente por FITID); ações manter/excluir/ignorar nos ausentes; 409 para exclusão de lançamento vinculado |

A importação OFX fica em `/mais/importar-ofx`: o Go lê valores/datas/FITID de forma
determinística; a rota Next `/api/import/ofx/preview` usa o OpenRouter apenas para
**sugerir categoria** (envia só descrição, tipo, FITID e categorias — nunca valores,
datas ou conta) e cai nas sugestões determinísticas do Go se a IA falhar. O arquivo
não é armazenado; reimportar não duplica. Arquivos `.ofx` reais ficam fora do git
(`*.ofx` no `.gitignore`, exceto a fixture sintética dos testes).

### Fase 4 — agente especialista

| Método | Rota | Descrição |
|---|---|---|
| `GET/POST` | `/v1/chat/threads` | lista/cria conversas do usuário |
| `GET/PATCH/DELETE` | `/v1/chat/threads/{id}` | detalhe (com mensagens), renomear, excluir |
| `PUT` | `/v1/chat/threads/{id}/messages` | upsert idempotente das mensagens + título automático |
| `POST` · `GET` | `/v1/llm-usage` · `/v1/llm-usage/summary?month=` | registra uso (tokens/custo/latência) e resumo mensal |
| `GET` | `/v1/chat/rate-limit?limit=` | limite de mensagens por hora do usuário (contado em `llm_usage`) |
| `GET` | `/v1/spending-by-category?from&to` | gastos por categoria com média dos 3 meses anteriores |

O chat em si é `POST /api/chat` no Next (`apps/web/src/app/api/chat/route.ts`): AI SDK +
OpenRouter, 10 ferramentas somente leitura (`obter_panorama`, `listar_lancamentos`,
`gastos_por_categoria`, `fluxo_de_caixa`, `saude_financeira`, `listar_dividas`,
`listar_entradas_futuras`, `listar_cartoes`, `listar_alertas`,
`simular_estrategia_dividas`) chamando `/v1/*` com o cookie do usuário. A rota valida a
thread no Go, aplica o limite por hora, usa `stopWhen: stepCountIs(8)`, temperatura 0.2
e `maxOutputTokens` 1200, e persiste mensagens e uso no callback de fim do stream
(`PUT /v1/chat/threads/{id}/messages` e `POST /v1/llm-usage`), de forma idempotente.
Requer `OPENROUTER_API_KEY` em `fly secrets` do app `financas-domestica-web`;
`OPENROUTER_MODEL` (default `openai/gpt-5-mini`), `OPENROUTER_MODEL_FALLBACKS` e
`CHAT_RATE_LIMIT_PER_HOUR` (default 20) são opcionais. Sem a chave, o chat responde
503 amigável e o restante do app segue funcionando. Em testes locais/CI, um fake
OpenAI-compatible (`scripts/fake-openrouter.mjs`) faz o papel do OpenRouter via
`OPENROUTER_BASE_URL`; ver `docs/deploy.md`.

## Interface (Fases 2–5)

PWA responsivo em `apps/web` (mobile-first, viewport base 390×844; no mobile usa
navegação inferior fixa Início · Movimentos · ＋ · Assistente · Mais, e em telas
`md+` troca para sidebar recolhível/expansível — preferência salva no navegador —
com navegação lateral, botão “Novo lançamento” e conteúdo ocupando 100% do espaço
disponível; dashboard, movimentos e hub “Mais” reorganizam em colunas/grade; paleta
flat em verde-petróleo com acentos de cor, toasts de sucesso/erro nas ações e
indicador animado “Assistente pensando...” com resposta em streaming no chat):

- **`/inicio`** — dashboard: prompt de instalação do PWA (quando o navegador
  oferece), saúde financeira (score/faixa/componentes), alertas não lidos, saldo
  total, faturas em aberto, dívidas ativas, projeção dos próximos 30 dias
  (compromissos conhecidos), contas, resumo do mês, cartões (limite usado e
  fatura corrente) e últimos movimentos.
- **`/movimentos`** — lista unificada (lançamentos + compras no cartão) com abas
  Tudo/Receitas/Despesas, filtros de período, categoria, conta, cartão, busca,
  paginação por cursor e detalhe com exclusão (transferências em grupo; itens
  vinculados a fatura/entrada futura/dívida não são excluíveis).
- **＋ (botão central)** — registro rápido em bottom sheet: Despesa, Receita,
  Compra no cartão (1..60x), Transferência, Entrada futura e Dívida.
- **`/mais`** — **Perfil** (`/mais/perfil`: dados do usuário, troca de senha, reset da
  conta para o dono e exclusão da conta), **Importar OFX**
  (`/mais/importar-ofx`: upload do extrato, prévia com categorias sugeridas pela IA,
  revisão de ausentes com manter/excluir/ignorar e confirmação), Casa (membros, convite, sair), Contas bancárias, Cartões de crédito
  (detalhe com faturas/itemização e pagamento total ou parcial), Entradas futuras
  (criar, editar, receber, cancelar), Dívidas (criar, pagar, atualizar saldo
  devedor com histórico, quitar, excluir, e **Simular quitação** em
  `/mais/dividas/simulacao` com comparação avalanche × snowball), Categorias,
  **Alertas** (`/mais/alertas`: inbox com severidade, marcar como lido/todos) e
  **Uso do assistente** (`/mais/uso`: chamadas, tokens e custo de hoje e do mês).
  Em **`/mais/casa`** ficam também a Política de Privacidade, o download dos dados
  da casa em JSON e a zona de risco para excluir a casa (dono) ou a própria conta.
- **`/agente`** — lista de conversas e criação de nova thread; **`/agente/{id}`** —
  chat com o agente especialista (assistant-ui + AI SDK), sugestões iniciais,
  streaming, histórico persistido e cards generativos para saúde financeira,
  simulação de quitação, fluxo de caixa, gastos por categoria, dívidas, entradas
  futuras, cartões, alertas, panorama e lançamentos, com links para as telas
  correspondentes. O agente é somente leitura e erro/timeout do provedor aparece
  como aviso amigável na conversa.

- **`/privacidade`** — página pública com dados coletados, cookies, uso do
  assistente via OpenRouter, direitos LGPD e segurança.
- **`/offline`** — fallback do service worker quando a navegação ocorre sem rede.
- **Acessibilidade** — skip link, `main#conteudo`, alvos de toque ≥44px nos
  controles principais, foco visível e suporte a `prefers-reduced-motion`.

Formulários usam sheets com validação inline em pt-BR; valores em BRL são
convertidos para centavos no cliente (`parseBRLToCents`) e toda mutação recarrega
os dados do servidor (`router.refresh`).

## Deploy

Guia completo em [`docs/deploy.md`](docs/deploy.md). Resumo:

1. Banco: Neon em `sa-east-1` (projeto `rapid-pine-02189198`, branch `production`).
   A `DATABASE_URL_UNPOOLED` fica no `.env.local` local (ignorado pelo git) e no
   segredo `DATABASE_URL` do app `financas-domestica-api`.
2. Apps Fly (org `personal`, região `gru`):
   - `financas-domestica-api` — interno, sem IPs públicos, `release_command = "/migrate up"`,
     check `GET /readyz`.
   - `financas-domestica-web` — público, IPv4 compartilhado + IPv6, check `GET /healthz`,
     `build.arg`/`[env]` `INTERNAL_API_URL=http://financas-domestica-api.internal:8080`.
3. CI/CD (`.github/workflows`):
   - `ci.yml` (PR e push na `main`): jobs `api` (lint, vet, `go test -race` com
     Postgres), `web` (install, `gen:api` + diff, lint, typecheck, build) e `e2e`
     (Playwright com Chromium).
   - `deploy.yml` (`workflow_run` do CI verde na `main`, environment `production`):
     deploya a API (com migrações) e depois a Web.
   - Configuração no GitHub: secret `FLY_API_TOKEN` (token de deploy da org Fly) e
     variables `FLY_API_APP` / `FLY_WEB_APP` (fallback já aponta para os apps atuais).

Smoke em produção:

```bash
curl -s https://financas-domestica-web.fly.dev/healthz          # {"status":"ok"}
curl -s -o /dev/null -w '%{http_code}\n' https://financas-domestica-web.fly.dev/   # 307 → /entrar
curl -s -i https://financas-domestica-web.fly.dev/api/v1/me      # 401 unauthenticated
curl -s https://financas-domestica-web.fly.dev/manifest.webmanifest   # 200 JSON (PWA)
curl -s -o /dev/null -w '%{http_code}\n' https://financas-domestica-web.fly.dev/privacidade  # 200
curl -s -o /dev/null -w '%{http_code}\n' https://financas-domestica-web.fly.dev/offline      # 200
curl -s -o /dev/null -w '%{http_code}\n' -X POST -H 'Origin: https://evil.example' \
  -H 'content-type: application/json' -d '{}' https://financas-domestica-web.fly.dev/api/v1/chat/threads # 403
fly ips list -a financas-domestica-api                           # vazio (sem IP público)
```

## Roadmap (spec)

| Fase | Escopo | Status |
|---|---|---|
| 1. Fundação & deploy | monorepo, auth/casa/convites, Postgres, Docker, Fly, CI/CD | ✅ concluída |
| 2. Núcleo financeiro | categorias, contas, cartões e faturas, compras parceladas, lançamentos, entradas futuras, dívidas, dashboard — API (2A) + UI mobile (2B) | ✅ concluída |
| 3. Inteligência determinística | score de saúde, fluxo de caixa, simulação de quitação (avalanche/snowball/custom), alertas + jobs | ✅ concluída |
| 4. Agente especialista | chat assistant-ui + AI SDK + OpenRouter, ferramentas somente leitura, cards generativos, threads, uso/custo e rate limit | ✅ concluída |
| 5. Polimento | PWA instalável, UX mobile, a11y, LGPD (exportação/exclusão), avaliação do agente, custos | ✅ concluída |

Fora do escopo da v1 (só após validação em uso real): Open Finance, escrita pelo
agente e notificações push.

## Design

O design system oficial está em [`DESIGN.md`](DESIGN.md) (Manual de Marca Agentfic v2.0): tokens de cor claro/escuro, tipografia Inter/Poppins, logo oficial do kit de marca em `apps/web/public/brand/`, botões `brand` em degradê, cards com sombra suave no light, tema Claro/Escuro/Sistema (`next-themes`), ícones lucide e microcopy acolhedora. O app usa os tokens semânticos de `apps/web/src/app/globals.css` (sem cores hardcoded nos componentes).

## Documentação

- **Design system (marca):** [`DESIGN.md`](DESIGN.md)
- **Design (spec):** [`docs/superpowers/specs/2026-12-18-financas-domesticas-design.md`](docs/superpowers/specs/2026-12-18-financas-domesticas-design.md)
- **Plano da Fase 1:** [`docs/superpowers/plans/2026-12-18-fase-1-fundacao-deploy.md`](docs/superpowers/plans/2026-12-18-fase-1-fundacao-deploy.md)
- **Plano da Fase 4 (agente):** [`docs/superpowers/plans/2026-12-19-fase-4-agente-especialista.md`](docs/superpowers/plans/2026-12-19-fase-4-agente-especialista.md)
- **Plano da Fase 5 (polimento):** [`docs/superpowers/plans/2026-12-19-fase-5-polimento.md`](docs/superpowers/plans/2026-12-19-fase-5-polimento.md)
- **Avaliação do agente:** [`docs/agent-evaluation.md`](docs/agent-evaluation.md)
- **Deploy e operação:** [`docs/deploy.md`](docs/deploy.md)
- **Contrato da API:** [`apps/api/openapi.yaml`](apps/api/openapi.yaml)
