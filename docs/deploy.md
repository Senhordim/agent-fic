# Deploy no Fly.io

Arquitetura: dois apps Fly na mesma organização, região `gru`:

- `financas-domestica-api` (Go, interno): **sem IP público**, alcançável só pela rede privada
  em `http://financas-domestica-api.internal:8080`. `release_command = "/migrate up"` roda as
  migrações a cada deploy.
- `financas-domestica-web` (Next.js, público): serve a UI e faz rewrite de `/api/v1/*` para a
  API interna; check em `/healthz`.

Os nomes `financas-domestica-api` e `financas-domestica-web` são valores padrão nos `fly.toml`. Nomes de
app no Fly são globais: se estiverem em uso, crie nomes próprios e ajuste:

1. `apps/api/fly.toml` → `app = "<seu-api>"`
2. `apps/web/fly.toml` → `app = "<seu-web>"` e `[build.args] INTERNAL_API_URL = "http://<seu-api>.internal:8080"`
3. Variáveis de repositório do CI: `FLY_API_APP=<seu-api>`, `FLY_WEB_APP=<seu-web>`.

> O `INTERNAL_API_URL` é lido em tempo de **build** do Next (rewrites são gravados
> no `routes-manifest`); mudar só a env em runtime não altera o proxy.

## Pré-requisitos

- `flyctl` instalado e autenticado: `fly auth login`
- Repositório remoto no GitHub (para o deploy automático via Actions)

## 1. Banco de dados (Postgres gerenciado em `gru`)

Opção A — Fly Managed Postgres (MPG): crie pelo dashboard do Fly (região `gru`) ou
`fly mpg --help` para os comandos atuais; anexe ao app da API de forma que
`DATABASE_URL` chegue como segredo ao `financas-domestica-api`.

Opção B — Neon em `gru` (ou outro provedor): crie o projeto e copie a connection
string com `sslmode=require`.

O banco deve ser acessível pela rede privada do Fly (MPG) ou público com TLS
(Neon). Em ambos os casos, a única credencial usada é `DATABASE_URL` no app da API.

## 2. Apps

```bash
fly apps create financas-domestica-api
fly apps create financas-domestica-web
```

## 3. Segredos

```bash
fly secrets set -a financas-domestica-api 'DATABASE_URL=postgres://USUARIO:SENHA@HOST:5432/BANCO?sslmode=require'
# assistente (fase 4): obrigatório para o chat responder
fly secrets set -a financas-domestica-web 'OPENROUTER_API_KEY=sk-or-...'
# opcionais:
# OPENROUTER_MODEL=openai/gpt-5-mini            (default)
# OPENROUTER_MODEL_FALLBACKS=openrouter/free,deepseek/deepseek-v4.1-flash-1214
# OPENROUTER_DATA_COLLECTION=deny               (padrão; `allow` libera provedores que treinam, ex.: BYOK DeepSeek)
# OPENROUTER_PROVIDER_ORDER=deepseek            (opcional: prioriza slugs de provedor na rotação)
# CHAT_RATE_LIMIT_PER_HOUR=20                   (limite por usuário/hora)
```

Para usar uma chave BYOK da DeepSeek: configure `OPENROUTER_DATA_COLLECTION=allow`,
`OPENROUTER_PROVIDER_ORDER=deepseek` e inclua `deepseek/deepseek-v4.1-flash-1214` em
`OPENROUTER_MODEL_FALLBACKS`; além disso, habilite em **OpenRouter → Settings → Privacy**
os endpoints pagos que podem treinar dados (o endpoint oficial da DeepSeek é bloqueado
pela política de privacidade padrão). Isso troca privacidade por uso da sua própria chave.

> No dashboard do Fly, cole o valor **sem aspas**; via CLI, as aspas do shell não
> entram no valor. O app remove aspas acidentais em `OPENROUTER_MODEL`/fallbacks,
> mas o valor correto é, por exemplo, `z-ai/glm-5.3:free` (sem `'` ou `"`).

Sem `OPENROUTER_API_KEY`, o restante do app continua funcionando e `POST /api/chat`
responde 503 com `{"error":{"code":"assistant_unavailable",...}}`; a UI mostra um aviso
amigável. O modelo é chamado via OpenRouter com `provider.data_collection = "deny"` e
fallback permitido. O custo por chamada vem do OpenRouter e é gravado em `llm_usage`
(tokens/custo) para o resumo em `/mais/uso`.

Em testes locais/CI, `scripts/e2e.sh` sobe `scripts/fake-openrouter.mjs` na porta 4010 e
define `OPENROUTER_API_KEY=test-key`, `OPENROUTER_BASE_URL=http://127.0.0.1:4010/v1`,
`OPENROUTER_MODEL=fake/model` e `CHAT_RATE_LIMIT_PER_HOUR=2` — `OPENROUTER_BASE_URL`
nunca deve ser configurado em produção.

Os apps Fly usam `[deploy] strategy = "bluegreen"` em `fly.toml`: durante cada deploy
uma máquina nova sobe ao lado da atual, passa no health check e só então recebe tráfego,
evitando a janela de indisponibilidade do restart em máquina única.

O limite de `CHAT_RATE_LIMIT_PER_HOUR` é compartilhado por todas as chamadas LLM do
usuário (chat, categorização com IA e sugestão de categorias no preview OFX) e é
reservado atomicamente em `llm_usage` antes de chamar o OpenRouter; chamadas abortadas
continuam contando e o uso é completado com tokens/custo/latência. A categorização
não tem limite separado — isso evita custo sem teto em todas as rotas de IA.

Proteções adicionais da API (opcionais via env): `PASSWORD_HASH_CONCURRENCY` (default 2
hashes argon2 simultâneos), `PASSWORD_HASH_WAIT_TIMEOUT` (default 2s; retorna 503 quando
a fila estoura), `AUTH_IP_RATE_LIMIT` (default 120 req/min por IP em `/v1/auth/*`) e
`TRUST_PROXY_HEADERS=true` para confiar em `Fly-Client-IP`/`X-Forwarded-For` fora da rede
privada/loopback (na rede interna do Fly o IP privado já é tratado como proxy confiável).
A VM da API está declarada em `fly.toml` com 512 MiB e CPU compartilhada.

Testes de API/E2E usam um banco separado `financas_test` (nunca o banco de
desenvolvimento): `make test-api`/`make ci` apontam `TEST_DATABASE_URL` para ele e
`testutil`/`scripts/e2e.sh` recusam qualquer banco cujo nome não termine em `_test`.

Segredos nunca vão para o repositório. `COOKIE_NAME=__Host-fd_session`,
`COOKIE_SECURE=true` e `APP_ENV=production` já estão no `fly.toml` da API.

## 4. Deploy da API (primeiro)

```bash
cd apps/api
fly deploy --remote-only
```

- O `release_command` executa `/migrate up` antes de liberar a nova versão.
- Acompanhe: `fly logs -a financas-domestica-api` e `fly status -a financas-domestica-api`.
- **Confirme que a API não tem IP público:**

```bash
fly ips list -a financas-domestica-api   # deve listar nenhum IP
```

A imagem é distroless (sem shell): não há `fly ssh console`. Diagnóstico é por
`fly logs` e pelo endpoint interno de health.

## 5. Deploy da Web e IPs públicos

```bash
cd apps/web
fly deploy --remote-only
fly ips list -a financas-domestica-web
fly ips allocate-v4 --shared -a financas-domestica-web   # se ainda não houver IPv4
fly ips allocate-v6 -a financas-domestica-web             # se ainda não houver IPv6
```

- Check do app web: `GET /healthz` na porta 3000.
- TLS é gerenciado pelo Fly no domínio `*.fly.dev`; para domínio próprio:
  `fly certs add seu.dominio.com -a financas-domestica-web`.
- O Next aplica `src/proxy.ts` (same-origin) em mutações `/api/*` e serve
  `public/sw.js` com `Cache-Control: no-store` e `Service-Worker-Allowed: /`;
  `manifest.webmanifest` é gerado por `app/manifest.ts`.
- Páginas públicas novas: `/privacidade` e `/offline`. Em `/mais/casa` ficam a
  exportação JSON e a exclusão de casa/conta (LGPD). A importação de extrato fica em
  `/mais/importar-ofx` (upload até 2 MiB; parser OFX no Go; IA só sugere categoria via
  Next/OpenRouter; arquivos `.ofx` reais não são versionados).

## 6. Smoke test em produção

```bash
curl -s https://financas-domestica-web.fly.dev/healthz
# {"status":"ok"}

curl -s -o /dev/null -w '%{http_code} %{redirect_url}\n' https://financas-domestica-web.fly.dev/
# 307 https://financas-domestica-web.fly.dev/entrar  (SSR chamando a API interna)

curl -s -i https://financas-domestica-web.fly.dev/api/v1/me
# HTTP/2 401 + {"error":{"code":"unauthenticated","message":"sessão inválida ou expirada"}}

curl -s https://financas-domestica-web.fly.dev/manifest.webmanifest
# 200 application/manifest+json (PWA instalável)

curl -s -o /dev/null -w '%{http_code}\n' https://financas-domestica-web.fly.dev/privacidade
curl -s -o /dev/null -w '%{http_code}\n' https://financas-domestica-web.fly.dev/offline
# 200 200

curl -s -o /dev/null -w '%{http_code}\n' -X POST https://financas-domestica-web.fly.dev/api/v1/chat/threads \
  -H 'content-type: application/json' -H 'Origin: https://evil.example' -d '{}'
# 403 (guard same-origin do Next)

curl -s -o /dev/null -w '%{http_code}\n' -X POST https://financas-domestica-web.fly.dev/api/chat \
  -H 'content-type: application/json' -H 'Origin: https://evil.example' -d '{}'
# 403

curl -s -i -X POST https://financas-domestica-web.fly.dev/api/v1/auth/register \
  -H 'content-type: application/json' \
  -d '{"email":"smoke@example.com","name":"Smoke","password":"segredo123"}'
# HTTP/2 201 + Set-Cookie: __Host-fd_session=...
```

Health da API pela rede privada:

```bash
fly proxy 8080:8080 -a financas-domestica-api &
curl -s http://localhost:8080/readyz
# {"status":"ok"}
kill %1
```

Fluxo funcional: criar conta → criar casa → gerar convite → segunda conta aceita →
membros listados → remover membro → sair/login.

## 7. Migrações

- Automáticas: `release_command = "/migrate up"` no `fly.toml` da API.
- Status/manual (quando precisar inspecionar): exponha o Postgres localmente
  (`fly mpg proxy ...` para MPG ou o proxy do seu provedor) e rode:

```bash
cd apps/api
DATABASE_URL='postgres://...localhost...' go run ./cmd/migrate status
```

## 8. Deploy contínuo (GitHub Actions)

Configure no repositório:

- Secret: `FLY_API_TOKEN` (token de deploy do Fly: `fly tokens create deploy -x 999999h`)
- Variables: `FLY_API_APP` (ex.: `financas-domestica-api`) e `FLY_WEB_APP` (ex.: `financas-domestica-web`)

O workflow `deploy.yml` roda após o CI ficar verde na `main`: deploya primeiro a
API (com migrações) e depois a Web, passando
`--build-arg INTERNAL_API_URL=http://<FLY_API_APP>.internal:8080` para a Web.

## 9. Rollback e diagnóstico

```bash
fly releases -a financas-domestica-api
fly releases -a financas-domestica-web
fly logs -a financas-domestica-api
fly logs -a financas-domestica-web
```

Para voltar: faça checkout do commit anterior e `fly deploy --remote-only`, ou
`fly deploy --image <imagem-da-release-anterior>` a partir da pasta do app.

## 10. Job agendado de alertas

A imagem da API inclui o binário `/jobs` (`cmd/jobs`), que avalia as regras de alerta e
atualiza os snapshots mensais de saúde financeira de todas as casas. Ele é idempotente
(dedupe por household/período), então pode rodar quantas vezes quiser.

Crie uma Machine agendada uma única vez (a cada hora), usando a imagem já deployada da API
e a mesma organização/região:

```bash
# descubra a imagem atual da API
fly image show -a financas-domestica-api --json | jq -r '.ImageRef' 2>/dev/null || fly releases -a financas-domestica-api
fly machine run <IMAGEM_DA_API> /jobs --schedule hourly --app financas-domestica-api --region gru
# confira
fly machine list -a financas-domestica-api
```

- O comando posicional `/jobs` sobrescreve o `CMD ["/api"]` da imagem.
- O job usa o segredo `DATABASE_URL` do app (defina `-e DATABASE_URL=...` se a sua
  instalação não herdar os segredos no `fly machine run`).
- Também é possível rodar uma vez a qualquer momento: `fly machine run <IMAGEM> /jobs -a financas-domestica-api --region gru --restart no`.
- Alternativamente, o inbox de alertas (`GET /v1/alerts`) avalia as regras sob demanda a
  cada abertura, então os alertas aparecem mesmo sem o job ter rodado.

## Notas de custo e região

- Dois apps em `gru`, uma máquina cada (`shared-cpu-1x`), `min_machines_running = 1`
  e `auto_stop_machines = false` para evitar cold start em login/chat.
- Postgres gerenciado com backup automático do provedor.
