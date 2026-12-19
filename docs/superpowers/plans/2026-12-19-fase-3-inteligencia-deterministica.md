# Fase 3 — Inteligência Determinística Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Score de saúde financeira, projeção de fluxo de caixa, simulação de quitação de dívidas (avalanche/snowball/custom), motor de alertas com jobs agendados e UI (card de saúde + projeção no Início, inbox de alertas, tela de simulação de dívidas).

**Architecture:** Matemática pura em `internal/finance` (`score.go`, `simulation.go`, `min_payment` helpers — testes de unidade). Orquestração de dados em novo pacote `internal/intel` (junta dados do `store` + `finance`, sem HTTP). Handlers finos em `internal/httpapi`. Alertas determinísticos avaliados em `intel.Evaluate` (idempotente por dedupe) — chamado pelo `cmd/jobs` (hora em hora, Fly scheduled machine) e sob demanda no `GET /v1/alerts` para o inbox ficar sempre fresco. UI consome os endpoints no server component do Início e em páginas próprias.

**Tech Stack:** Go 1.26 (`pgx/v5`, `goose`), Postgres 17, OpenAPI 3.1, React/Next.js 16 + Playwright.

**Spec:** `docs/superpowers/specs/2026-12-18-financas-domesticas-design.md` (§7, §8, §10, §13). **Contrato:** `apps/api/openapi.yaml`.

## Global Constraints

- pt-BR; BRL em centavos (`int64`); datas civis `YYYY-MM-DD` (UTC meia-noite em Go); "hoje"/mês em `America/Sao_Paulo` (`finance.Today(s.now())`/`time.Now()`); erros no envelope e códigos já existentes (400 `validation_error`, 403 `forbidden`, 404 `not_found`, 409 `conflict`).
- Tudo escopado por household (`requireHousehold`); listas `{"items":[...]}`; POST de simulação é leitura computada (não grava nada).
- Determinismo: nenhuma regra de score/simulação/alerta usa LLM; tudo em Go com constantes versionadas (`finance.ScoreVersion = "v1"`).
- Arredondamentos: percentuais em centavos `round half up` = `(x*p + 50) / 100`; score dos componentes e final arredondados para inteiro; `Value` arredondado a 4 casas.
- Testes: `finance` (unidade) + `httpapi`/`intel` (integração com `testutil.NewTestPool`). `testutil` TRUNCATE inclui `alerts, health_score_snapshots`. `gofmt`, `go vet`, `golangci-lint` 0 issues. Web: `pnpm typecheck`, `pnpm lint`, Playwright.

## Contract Decisions

- **Score v1** (`finance.Score(in ScoreInputs) ScoreResult`): pesos 30/20/25/25.
  - `comprometimento_renda`: `r = (monthly_debt_installments_cents + min_card_payment_cents) / monthly_income_cents`; 100 se r ≤ 0,10; 0 se r ≥ 0,50; linear `100*(0.50-r)/0.40`.
  - `folga_mensal`: `r = (renda − despesas médias − parcelas de dívidas − min_card_payment) / renda`; 100 se r ≥ 0,20; 0 se r ≤ −0,10; linear `100*(r+0.10)/0.30`.
  - `liquidez`: `r = balance_total / despesas médias`; despesas = 0 → 100 se saldo > 0, senão 0; 100 se r ≥ 3; 0 se r ≤ 0; linear `100*r/3`.
  - `peso_dividas`: `r = (card_outstanding + debt_outstanding) / (renda*12)`; 100 se 0; 0 se r ≥ 1; linear `100*(1-r)`; renda anual ≤ 0 → 0.
  - `min_card_payment_cents = (card_outstanding*15 + 50) / 100` (15% via `finance.MinCardPayment`); `finance.DebtMinPayment(installment *int64, balance int64)`: installment se não nulo (limitado ao saldo), senão `max((balance*5+50)/100, 5000)` (5%, mínimo R$ 50) limitado ao saldo.
  - Total = `round(Σ score_i*weight_i/100)`; faixas: ≥70 `saudavel`, 40–69 `atencao`, <40 `critico`. Cada componente: `key,label,weight,score,value,explanation` (pt-BR).
- **Inputs do score** (`intel.ScoreInputs`): renda mensal de referência = média (divisão inteira por 3) das transações `kind='income'` com `category_id IS NOT NULL` nos 3 meses completos anteriores (meses sem receita contam 0); se resultado 0 → soma das `future_incomes` `status='expected'` com `expected_on` no mês corrente (`income_source`: `history`|`future_incomes`). Despesas médias = média dos últimos 3 meses completos de (despesas bancárias com categoria e `debt_id IS NULL` + `purchases.total_amount_cents` por `purchase_date`). `monthly_debt_installments_cents` = Σ `DebtMinPayment` das dívidas ativas com saldo > 0. `card_outstanding_cents` = Σ `outstanding_cents` das faturas (todos os cartões não arquivados, via `CardInvoices`). `debt_outstanding_cents` = Σ saldos das dívidas ativas. `balance_total_cents` = Σ saldos das contas não arquivadas.
  - **Insuficiente**: se renda de referência ≤ 0 → `{"status":"insufficient_data","missing":["registre receitas/despesas ou cadastre uma entrada futura prevista para este mês"],"score_version":"v1","computed_at":"..."}` (nunca inventa score).
  - Resposta ok: `{"status":"ok","score","band","score_version","computed_at","components":[...],"inputs":{"monthly_income_cents","income_source","monthly_expense_cents","monthly_debt_installments_cents","min_card_payment_cents","card_outstanding_cents","debt_outstanding_cents","balance_total_cents"}}`.
- **Fluxo de caixa** (`GET /v1/cashflow?days=30|60|90`, default 30; outro valor → 400): `from = today`, `to = today+days-1`; `starting_balance_cents` = saldos atuais das contas ativas; eventos no intervalo `[from,to]`:
  - `future_income` (entrada): `once` com `expected_on` no intervalo (ou `expected_on < today` → evento em `today`); `monthly`: ocorrências mensais com clamping ≥ today até `to`, valor nominal.
  - `card_invoice` (saída): faturas de cartões não arquivados com `outstanding_cents > 0` e `due_date` no intervalo → valor `outstanding_cents`, descrição `Fatura {cartão} {fechamento dd/mm}`.
  - `debt_installment` (saída): dívidas ativas com `due_day` e `installment_amount_cents` não nulos; ocorrências mensais no `due_day` ≥ today até `to`, no máximo `installments_remaining` (se presente), valor limitado ao saldo devedor restante (projeta no máximo o saldo).
  - Buckets diários (um por dia de `from` a `to`): `{date,incomes_cents,outflows_cents,balance_cents}` (saldo ao fim do dia); `lowest_balance_cents`, `lowest_balance_date`; `first_negative_date` = primeiro bucket com saldo < 0 (ou null); `ending_balance_cents`; `events`: `[{date,type,description,amount_cents,counts_as:"income"|"outflow"}]` ordenados por data/tipo.
- **Simulação** (`POST /v1/debt-strategies/simulate`): body `{strategy:"avalanche"|"snowball"|"custom", custom_order?:[uuid], extra_monthly_cents?: int ≥ 0}`. Calcula sempre `avalanche` e `snowball`; `custom` só se `custom_order` vier (deve conter exatamente os ids das dívidas ativas → senão 400). `strategy` inválida/ausente → 400; `extra_monthly_cents < 0` → 400. Simulação (`finance.SimulateDebts(debts, order, extra)`): mês a mês até 600 meses; juros `round(balance*bps/10000)` (bps nulo = 0); mínimo por dívida = `DebtMinPayment`; orçamento do mês = `extra + Σ mínimos das dívidas ativas`; paga mínimos; sobra (inclui mínimos liberados de dívidas já quitadas, pois só as ativas entram em Σ) vai para a dívida priorizada, transbordando para a próxima; quitar registra `payoff_month`; `unpayable: true` se estourar 600 meses. Ordem: avalanche = bps desc (nulo=0), empate saldo desc, depois id; snowball = saldo asc, empate bps desc, depois id. `assumptions` inclui `"taxa_ausente"` se alguma dívida ativa tem bps nulo. **Alerta de folga**: com `incomeRef > 0` e `Σ DebtMinPayment(dívidas ativas) > incomeRef − despesas médias` → `extra` efetivo = 0, `extra_monthly_cents_requested` = pedido, `alert = "As parcelas mínimas das dívidas excedem a folga mensal; simulação feita sem aporte extra."` (sem renda de referência → sem alerta, usa extra pedido). Sem dívidas ativas → resultados zerados (`months: 0`, `unpayable: false`, listas vazias).
  - Resposta: `{"assumptions":[...],"alert":string|null,"extra_monthly_cents_requested","extra_monthly_cents_used","strategies":{"avalanche":R,"snowball":R,"custom"?:R},"comparison":{"best_by_total_interest":"avalanche"|"snowball"|"custom","best_by_months":...,"interest_saved_cents":int}}` onde `R = {strategy,order:[uuid],months,total_interest_cents,total_paid_cents,unpayable,timeline:[{month,total_balance_cents,interest_cents,paid_cents}],debts:[{debt_id,name,payoff_month,total_interest_cents,total_paid_cents}]}`. `interest_saved_cents` = juros da pior estratégia pagável − juros da melhor (se todas unpayable → 0; unpayable conta como pior).
- **Alertas** (`alerts`): `{id,type,severity:"info"|"warning"|"critical",title,body,data,dedupe_key,period,read_at,created_at}`, único por `(household_id, dedupe_key, period)`. Regras determinísticas (severidade/tipo/dedupe/period):
  1. `invoice_closing_soon` warning — fatura com `outstanding > 0` e `closing_date` em `[today, today+3]`; dedupe `invoice_closing:{card_id}:{closing}`, period = closing (YYYY-MM-DD).
  2. `invoice_overdue` critical — `outstanding > 0` e `due_date < today`; dedupe `invoice_overdue:{card_id}:{closing}`, period = closing.
  3. `income_commitment_high` warning / `income_commitment_critical` critical — comprometimento (parcelas + min faturas)/renda > 0,30 / > 0,50 (só com renda > 0); dedupe = tipo, period = mês corrente.
  4. `negative_cashflow` warning/critical — `cashflow(30).first_negative_date` não nulo; critical se ≤ today+7, senão warning; dedupe `negative_cashflow`, period = mês corrente.
  5. `category_spike` info — gasto do mês corrente na categoria (despesas sem `debt_id` + compras do mês) > 1,5× média dos 3 meses completos anteriores **e** > R$ 100,00 **e** média > 0; dedupe `category_spike:{category_id}`, period = mês corrente.
  6. `card_limit_high` warning — cartão ativo com `limit > 0` e `used_cents ≥ 80%` do limite; dedupe `card_limit_high:{card_id}`, period = mês corrente.
  7. `future_income_overdue` warning — entrada futura `expected` com `expected_on + 3 dias < today`; dedupe `future_income_overdue:{id}`, period = `expected_on`.
  8. `score_band_drop` warning — score atual em faixa inferior à do último `health_score_snapshots` de período anterior; dedupe `score_band_drop`, period = mês corrente.
  9. `debt_overdue` critical — dívida ativa com `due_day` não nulo, `due_day < dia(today)` e sem transação com `debt_id` no mês corrente; dedupe `debt_overdue:{debt_id}`, period = mês corrente.
  - `intel.Evaluate(ctx, pool, householdID, now)` insere alertas via `INSERT ... ON CONFLICT DO NOTHING`, faz upsert do snapshot do mês corrente em `health_score_snapshots` (score, band, computed_at) após comparar com o snapshot anterior (regra 8), e devolve a quantidade inserida. Idempotente.
  - Rotas: `GET /v1/alerts?unread=true` (avalia `Evaluate` com `s.now()` antes de listar; `unread_count` = total não lidos do household), `POST /v1/alerts/{id}/read` (200 Alert; 404), `POST /v1/alerts/read-all` → `{"updated": n}`.
  - `cmd/jobs`: conecta no banco, `intel.RunJobs(ctx, pool, now)` itera todos os households chamando `Evaluate`; logs JSON com totais; exit 1 se algum household falhar. Binário `/jobs` incluído na imagem da API (`Dockerfile`).
- **UI**: Início ganha card "Saúde financeira" (score, faixa, barra, 4 componentes com explicação; estado insuficiente com mensagem), seção "Alertas" (até 3 não lidos + link "Ver todos" → `/mais/alertas`) e card "Próximos 30 dias" (saldo inicial, saldo final, menor saldo + data, alerta de negativo com data, até 5 eventos). `/mais` ganha link "Alertas". `/mais/alertas`: lista com badge de severidade, título, corpo, período, "Marcar como lido" e "Marcar todos como lidos". `/mais/dividas` ganha botão/link "Simular quitação" → `/mais/dividas/simulacao`: input "Aporte extra mensal" (parseBRL; default 0,00), botão "Simular" → `POST /v1/debt-strategies/simulate` (strategy `"avalanche"`), exibe alerta/assumptions, cards "Avalanche" e "Snowball" (meses, juros totais, total pago, ordem por nome), destaque "Melhor opção: …" e juros economizados.

## Review Focus

1. Score insuficiente (sem renda de referência) nunca retorna número inventado; com dados, bandas e pesos batem com as curvas (Task 1/3).
2. Simulação: dívida sem juros entra como taxa 0 + `assumptions: ["taxa_ausente"]`; parcelas > folga forçam extra 0 + alerta; dívida impagável em 600 meses → `unpayable: true` (Tasks 2, 5).
3. Projeção: faturas vencidas/parcelas com vencimento no intervalo entram na data certa; entradas `monthly` projetam múltiplas ocorrências; saldo negativo detectado (Task 4).
4. Alertas: dedupe impede duplicar no mesmo período; `GET /v1/alerts` é idempotente (duas chamadas seguidas não criam alertas novos); marcar como lido não recria (Task 6/7).
5. Isolamento: alertas/score/cashflow/simulação de outra casa não vazam; simulação `custom_order` com id de outra casa → 400; usuário sem casa → 403 (Tasks 3–6).
6. UI: Início mostra saúde/alertas/projeção sem quebrar com dados insuficientes; inbox marca lidos; simulação mostra ordem correta (avalanche x snowball invertem quando faz sentido) (Tasks 9–11).

---

### Task 1: Migração 00003 + matemática pura do score

**Files:** Create `apps/api/migrations/00003_intelligence.sql`, `apps/api/internal/finance/score.go`, `score_test.go`; Modify `apps/api/internal/testutil/db.go` (TRUNCATE inclui `alerts, health_score_snapshots`).

**Interfaces (`finance`)**: `ScoreVersion = "v1"`, `BandSaudavel/BandAtencao/BandCritico`, `type ScoreInputs struct{...}` (Contract Decisions), `type ScoreComponent struct{ Key, Label string; Weight, Score int; Value float64; Explanation string }`, `type ScoreResult struct{ Score int; Band string; Components []ScoreComponent }`, `func Score(in ScoreInputs) ScoreResult`, `func MinCardPayment(cardOutstandingCents int64) int64`, `func DebtMinPayment(installment *int64, balanceCents int64) int64`, `func BandFor(score int) string`, `func BandRank(band string) int` (critico 0, atencao 1, saudavel 2). Migration: `health_score_snapshots(household_id uuid REFERENCES households ON DELETE CASCADE, period text, score int, band text, computed_at timestamptz, PRIMARY KEY (household_id, period))`; `alerts(id uuid PK, household_id uuid NOT NULL REFERENCES households ON DELETE CASCADE, type text, severity text CHECK IN (info,warning,critical), title text, body text, data jsonb NOT NULL DEFAULT '{}', dedupe_key text, period text, read_at timestamptz, created_at timestamptz NOT NULL DEFAULT now(), UNIQUE (household_id, dedupe_key, period))` + índice `(household_id, read_at)`.

- [ ] **Step 1:** testes de unidade falhando: `TestScoreHealthy` (inputs folgados → score ≥ 70, band saudavel, componentes 100), `TestScoreCritical` (comprometimento 0.60, folga −0.2, liquidez 0, dívida 1.2× renda anual → todos 0, score 0, band critico), `TestScoreCurves` (tabela: comprometimento r=0.10→100, 0.30→50, 0.50→0; folga r=0.20→100, 0.05→50, −0.10→0; liquidez r=3→100, 1.5→50, 0→0 e despesas 0/saldo 0→0; peso r=0→100, 0.5→50, 1→0), `TestMinPayments` (`MinCardPayment(100000)=15000`; `MinCardPayment(333)=50`; `DebtMinPayment(nil, 100000)=5000`; `DebtMinPayment(nil, 200000)=10000`; `DebtMinPayment(nil, 2000)=2000`; `DebtMinPayment(&inst 8000, 5000)=5000`), `TestBandFor` (70→saudavel, 69→atencao, 40→atencao, 39→critico), componentes sempre com weight/explanation não vazios e soma dos pesos 100.
- [ ] **Step 2:** `cd apps/api && go test ./internal/finance -run 'TestScore|TestMinPayments|TestBand'` → FAIL.
- [ ] **Step 3:** implementar `score.go` (curvas conforme Contract Decisions; `math.Round` para scores; value arredondado 4 casas) + migração + TRUNCATE.
- [ ] **Step 4:** `TEST_DATABASE_URL=... go test ./... -count=1` → PASS. **Step 5:** commit `feat(finance): health score v1 math and alerts/snapshots schema`.

---

### Task 2: Simulação pura de quitação (`finance/simulation.go`)

**Files:** Create `apps/api/internal/finance/simulation.go`, `simulation_test.go`.

**Interfaces:** `type SimDebt struct{ ID uuid.UUID; Name string; BalanceCents int64; RateMonthlyBps *int; InstallmentAmountCents *int64 }`; `type SimTimelinePoint struct{ Month int; TotalBalanceCents, InterestCents, PaidCents int64 }`; `type SimDebtSummary struct{ DebtID uuid.UUID; Name string; PayoffMonth int; TotalInterestCents, TotalPaidCents int64 }`; `type SimResult struct{ Strategy string; Order []uuid.UUID; Months int; TotalInterestCents, TotalPaidCents int64; Unpayable bool; Timeline []SimTimelinePoint; Debts []SimDebtSummary }`; `const MaxSimulationMonths = 600`; `func OrderForStrategy(debts []SimDebt, strategy string) []uuid.UUID` (avalanche/snowball conforme Contract Decisions); `func SimulateDebts(debts []SimDebt, order []uuid.UUID, extraMonthlyCents int64) SimResult` (preenche Strategy vazio; `order` deve conter todos os ids; ids fora de `order` são anexados ao final na ordem de entrada).

- [ ] **Step 1:** testes falhando: `TestOrderForStrategy` (dívidas A bps 1000 saldo 1000; B bps 200 saldo 500; C bps nulo saldo 100: avalanche = [A,B,C]; snowball = [C,B,A]; empate de bps pelo saldo desc), `TestSimulateSingleDebt` (saldo 100000, bps 1000, parcela 20000, extra 0 → mês1 juros 10000, pagamento 20000, saldo 90000; meses e juros totais calculados à mão; `TotalPaid = total principal + juros`; timeline consistente), `TestSimulateZeroInterest` (10000, bps 0, parcela 5000, extra 0 → months 2, juros 0, total pago 10000), `TestSimulateSnowballFreesPayment` (duas dívidas: bola de neve quita a menor e redireciona; juros totais da avalanche ≤ snowball no exemplo com juros diferentes), `TestSimulateExtraGoesToPriority` (extra reduz meses/juros; ordem do leftover respeita `order`), `TestSimulateInstallmentFallback` (installment nil → mínimo 5% com piso R$50: saldo 100000, bps 0, extra 0 → parcela mensal 5000 → 20 meses), `TestSimulateUnpayable` (saldo 100000, bps 2000 (20%/mês), parcela 5000, extra 0 → mínimo 5000 < juros 20000 → unpayable true, months 600, timeline len 600), `TestSimulateNoDebts` (vazio → months 0, order [], timeline [], unpayable false).
- [ ] **Step 2:** ver falhar. **Step 3:** implementar. **Step 4:** `go test ./internal/finance -count=1` PASS. **Step 5:** commit `feat(finance): debt payoff simulation (avalanche/snowball/custom)`.

---

### Task 3: `intel` inputs + `GET /v1/health-score`

**Files:** Create `apps/api/internal/intel/inputs.go`, `apps/api/internal/intel/health.go`, `apps/api/internal/intel/health_test.go`, `apps/api/internal/httpapi/intel_handlers.go` (health; cashflow/simulate/alerts nas próximas), `health_score_test.go`; Modify `apps/api/internal/httpapi/server.go`, `intel` inputs need exported helpers? `score.go` etc.

**Interfaces (`intel`)**: `type ScoreInputs struct{ finance.ScoreInputs; IncomeSource string; HasIncome bool }`; `func ScoreInputsFor(ctx, pool, householdID, today time.Time) (ScoreInputs, error)`; `func HealthScore(ctx, pool, householdID, today time.Time) (HealthScoreResult, error)` onde `HealthScoreResult{ OK bool; Resp map[string]any }`? Melhor: struct `HealthScoreResult{ Status string; Score int; Band string; ScoreVersion string; ComputedAt time.Time; Components []finance.ScoreComponent; Inputs *ScoreInputsJSON; Missing []string }` com `ToJSON()` no handler. `ScoreInputsFor` implementa Contract Decisions (3 meses completos anteriores: `addMonths(monthFirst(today), -1/-2/-3)`; queries de receita/despesa/purchases; `CardInvoices` por cartão ativo; `ListBankAccounts(false)`; dívidas ativas). Handler `GET /v1/health-score` (`requireHousehold`): `today := finance.Today(s.now())`; JSON conforme Contract (ok ou insufficient_data). `computed_at = s.now().UTC().RFC3339`.

- [ ] **Step 1:** testes de integração falhando (`health_score_test.go`, `s.now` fixo em 2026-12-19): `TestHealthScoreInsufficientData` (casa nova → 200 `status: insufficient_data`, `missing` não vazio, sem `score`); `TestHealthScoreWithHistory` (conta inicial 300000; receita 600000 em 2026-11-05 Salário; despesa 150000 em 2026-11-10 Mercado; dívida 120000 bps 0 parcela 10000; cartão sem compras: renda ref = 600000/3=200000, despesas médias = 150000/3=50000, parcelas=10000, min fatura 0 → comprometimento 0,05→100; folga (200000−50000−10000)/200000=0,70→100; liquidez 300000/50000=6→100; peso dívidas (0+120000)/(200000*12)=0,05→95 → score = round((30*100+20*100+25*100+25*95)/100)=99? conferir: 3000+2000+2500+2375=9875/100=98.75→99; band saudavel; componentes com keys/labels/explanation; inputs batem), `TestHealthScoreFutureIncomesFallback` (sem histórico; duas entradas futuras expected no mês corrente somando 300000 → `income_source: future_incomes`, status ok), `TestHealthScoreNoHousehold` (403).
- [ ] **Step 2:** ver falhar. **Step 3:** implementar `intel/inputs.go`, `intel/health.go`, handler e rota. **Step 4:** testes verdes; `go test ./... -count=1`. **Step 5:** commit `feat(intel): health score endpoint with inputs from ledger`.

---

### Task 4: `GET /v1/cashflow`

**Files:** Create `apps/api/internal/intel/cashflow.go`, `cashflow_test.go`, `apps/api/internal/httpapi/cashflow_handler_test.go`; Modify `intel_handlers.go`/`server.go`.

**Interfaces:** `type CashflowEvent struct{ Date time.Time; Type, Description string; AmountCents int64; CountsAs string }`; `type CashflowBucket struct{ Date time.Time; IncomesCents, OutflowsCents, BalanceCents int64 }`; `type CashflowResult struct{ Days int; From, To time.Time; StartingBalanceCents, EndingBalanceCents, LowestBalanceCents int64; LowestBalanceDate time.Time; FirstNegativeDate *time.Time; Buckets []CashflowBucket; Events []CashflowEvent }`; `func Cashflow(ctx, pool, householdID, today time.Time, days int) (CashflowResult, error)` com regras do Contract Decisions. Rota `GET /v1/cashflow?days=` (default 30; só 30/60/90 → senão 400 "days deve ser 30, 60 ou 90"). JSON conforme Contract (datas `YYYY-MM-DD`, `first_negative_date` null ou data).

- [ ] **Step 1:** testes falhando (`s.now` fixo 2026-12-19, days=30 → from 2026-12-19 to 2027-01-17): `TestCashflowEventsAndBuckets`: conta inicial 100000; entrada `once` 20000 expected 2026-12-25; entrada `once` 5000 expected 2026-12-10 (vencida → evento em 2026-12-19); entrada `monthly` 30000 expected 2026-12-20 (ocorrências 12-20 e 01-20? 2027-01-20 > to 01-17 → só 1); cartão fech 10 venc 20 com compra 30000 1x em 2026-12-11 → fatura closing 2027-01-10 due 2027-01-20 (fora do horizonte? to = 2027-01-17 → due 01-20 fora → sem evento de fatura! usar due_day 15: fech 10 venc 15 → due 2027-01-15 dentro → evento 30000 em 01-15); dívida ativa 100000 bps 0 parcela 20000 due_day 5 installments_remaining 2 → ocorrências 2027-01-05 (20000) e 2027-02-05 fora; dívida com saldo 15000 parcela 20000 due_day 10 remaining 5 → 1 ocorrência 2027-01-10 de 15000 (limitado ao saldo); conferir eventos, buckets len 30, saldo de cada bucket (dia a dia), lowest/first_negative/ending; `TestCashflowNegativeBalance` (conta 0, dívida parcela 50000 vencendo 2026-12-25 → first_negative_date 2026-12-25, lowest é negativo); `TestCashflowMonthlyFutureIncome` (monthly expected 2026-12-20, days=60 → ocorrências 12-20, 01-20, 02-20? to = 2027-02-16 → 2 ocorrências); `TestCashflowDebtWithoutInstallmentIgnored`; `TestCashflowValidationAndHousehold` (days=45 → 400; sem casa → 403).
- [ ] **Step 2:** ver falhar. **Step 3:** implementar. **Step 4:** verde. **Step 5:** commit `feat(intel): cashflow projection endpoint`.

---

### Task 5: `POST /v1/debt-strategies/simulate`

**Files:** Create `apps/api/internal/intel/simulate.go`, `simulate_test.go`, `apps/api/internal/httpapi/simulate_handler_test.go`; Modify `intel_handlers.go`/`server.go`.

**Interfaces:** `type SimulateRequest struct{ Strategy string; CustomOrder []uuid.UUID; ExtraMonthlyCents int64 }`; `type SimulateResult struct{ Assumptions []string; Alert *string; ExtraRequested, ExtraUsed int64; Strategies map[string]finance.SimResult; Comparison { BestByTotalInterest, BestByMonths string; InterestSavedCents int64 } }`; `func Simulate(ctx, pool, householdID, today time.Time, req SimulateRequest) (SimulateResult, error)` com `ErrInvalidInput` (novo sentinel em `intel`? usar `intel.ValidationError{Message}` → handler 400) para regras inválidas. Ordem custom validada contra dívidas ativas. `assumptions` e alerta de folga conforme Contract. Rota `POST /v1/debt-strategies/simulate` (`requireHousehold`; não idempotente necessário — leitura).

- [ ] **Step 1:** testes falhando (`s.now` fixo 2026-12-19): `TestSimulateAvalancheVsSnowball` (dívidas: "Caro" saldo 100000 bps 1000 parcela 15000; "Barato" saldo 50000 bps 200 parcela 10000; sem histórico de renda → sem alerta; extra 0: avalanche order [Caro, Barato], snowball [Barato, Caro]; ambos pagáveis; avalanche.total_interest_cents ≤ snowball; comparison.best_by_total_interest == "avalanche"; strategies tem avalanche e snowball, não custom), `TestSimulateCustomOrder` (custom_order [Barato, Caro] → strategies.custom presente com order nessa ordem; id faltando/duplicado/inexistente/de outra casa → 400 validation_error), `TestSimulateTaxaAusente` (dívida com bps nulo → assumptions contém "taxa_ausente"; juros 0 nela), `TestSimulateExtraAndFolgaAlert` (renda ref 300000/mês via entradas futuras? mais simples: histórico receita em out/nov: renda ref 100000; despesas médias 50000; dívida parcela 60000 → 60000 > 50000 → alerta não nulo, extra_used 0, extra_requested 50000; outro caso com folga 80000 > parcela 30000 e extra 20000 → sem alerta, extra_used 20000), `TestSimulateValidationAndHousehold` (strategy inválida → 400; extra negativo → 400; sem casa → 403; sem dívidas → strategies zeradas, months 0).
- [ ] **Step 2:** ver falhar. **Step 3:** implementar. **Step 4:** verde. **Step 5:** commit `feat(intel): debt payoff strategy simulation endpoint`.

---

### Task 6: Motor de alertas + rotas de alertas

**Files:** Create `apps/api/internal/store/alerts.go`, `apps/api/internal/intel/alerts.go`, `alerts_test.go`, `apps/api/internal/httpapi/alerts_handler_test.go`; Modify `intel_handlers.go`/`server.go`.

**Interfaces (`store`)**: `type Alert struct{ ID, HouseholdID uuid.UUID; Type, Severity, Title, Body string; Data []byte; DedupeKey, Period string; ReadAt *time.Time; CreatedAt time.Time }`; `type AlertInput struct{ Type, Severity, Title, Body string; Data any; DedupeKey, Period string }`; `func InsertAlert(ctx, pool, householdID uuid.UUID, in AlertInput) (bool, error)` (true se inseriu; `ON CONFLICT DO NOTHING`); `func ListAlerts(ctx, pool, householdID uuid.UUID, unreadOnly bool) ([]Alert, error)` (created_at DESC, id DESC); `func CountUnreadAlerts(ctx, pool, householdID uuid.UUID) (int, error)`; `func MarkAlertRead(ctx, pool, householdID, id uuid.UUID, now time.Time) (Alert, error)` (`ErrNotFound`); `func MarkAllAlertsRead(ctx, pool, householdID uuid.UUID, now time.Time) (int64, error)`. `intel.Evaluate(ctx, pool, householdID, now) (int, error)` implementa as 9 regras do Contract Decisions e o upsert do snapshot (`INSERT ... ON CONFLICT (household_id, period) DO UPDATE SET score, band, computed_at`), usando `finance.Today(now)`; `intel.RunJobs(ctx, pool, now) (households int, inserted int, firstErr error)` itera `SELECT id FROM households ORDER BY id`. Rotas: `GET /v1/alerts?unread=true` → chama `Evaluate` e retorna `{"items":[Alert...],"unread_count":n}`; `POST /v1/alerts/{id}/read` → 200 Alert; `POST /v1/alerts/read-all` → `{"updated":n}`. JSON do alerta: `{id,type,severity,title,body,data,dedupe_key,period,read_at,created_at}`.

- [ ] **Step 1:** testes falhando (`alerts_handler_test.go` com `s.now` controlável): `TestAlertsGetIsIdempotentAndDeduped` (cenário: entrada futura expected vencida há 5 dias → `GET /v1/alerts` cria alerta `future_income_overdue`; segunda chamada não duplica (`items` len 1, unread_count 1); marcar lido → `unread_count` 0, item com read_at; nova chamada de GET não recria); `TestAlertRules` (cobrir cada regra com cenário próprio: fatura fechando em 2 dias → invoice_closing_soon warning; fatura vencida (vencimento ontem, outstanding > 0) → invoice_overdue critical; comprometimento > 50% → income_commitment_critical; saldo projetado negativo em 3 dias → negative_cashflow critical e em 20 dias → warning; categoria com gasto atual 25000 vs média 10000 (3 meses) → category_spike info; cartão usado 80% → card_limit_high warning; dívida due_day 5 com hoje dia 19 sem pagamento → debt_overdue critical; dívida com pagamento no mês não gera); `TestAlertScoreBandDrop` (snapshot mês anterior `saudavel`, score atual `atencao` → score_band_drop warning; snapshot atualizado no upsert); `TestAlertsIsolationAndRead` (B não vê alertas de A; read de outra casa → 404; read-all só da casa; unread=true filtra); `TestRunJobs` (2 households → Evaluate em ambos, retorna contagens, sem erro).
- [ ] **Step 2:** ver falhar. **Step 3:** implementar store, `intel/alerts.go`, handlers, rotas. **Step 4:** verde + `go test ./... -race -count=1`. **Step 5:** commit `feat(intel): deterministic alert rules, evaluation and alerts API`.

---

### Task 7: `cmd/jobs`, Dockerfile e agendamento

**Files:** Create `apps/api/cmd/jobs/main.go`; Modify `apps/api/Dockerfile` (build `./cmd/jobs` → `/out/jobs`, copiar `/jobs` no runtime), `docs/deploy.md` (seção "Job agendado de alertas": comando `fly machine run --app financas-domestica-api --schedule hourly --region gru --entrypoint /jobs <imagem>` — confirmar sintaxe com `fly machine run --help`; alternativa `fly deploy` mantém release command; rodar manual `fly machine run ... --schedule hourly` uma vez), `apps/api/internal/intel/jobs_test.go`? (coberto no TestRunJobs da Task 6).

**Steps:** implementar `cmd/jobs` (config: `DATABASE_URL` obrigatória, `LOG_LEVEL`; `slog` JSON; `ctx` com signal.NotifyContext; `store.Connect`; `intel.RunJobs(ctx, pool, time.Now())`; log `{"households":n,"alerts_inserted":m}`; exit 1 se `firstErr != nil`). `go build ./... && go vet ./...`; testar local `DATABASE_URL=... go run ./cmd/jobs` (roda e sai 0). Commit `feat(api): scheduled jobs binary for alert evaluation`.

---

### Task 8: OpenAPI + tipos TS + README

**Files:** Modify `apps/api/openapi.yaml`, `apps/web/src/lib/api-types.ts` (regerar), `README.md` (tabela API Fase 3, roadmap, interface).

**Interfaces:** schemas `HealthScoreResponse` (ok/insufficient_data com campos opcionais: `status, score, band, score_version, computed_at, components, inputs, missing`), `ScoreComponent`, `ScoreInputs`, `CashflowResponse`, `CashflowBucket`, `CashflowEvent`, `SimulateRequest`, `SimulateResponse`, `SimStrategyResult`, `SimTimelinePoint`, `SimDebtSummary`, `SimComparison`, `Alert`, `AlertsResponse`, `AlertReadAllResponse`; paths `/v1/health-score` (GET), `/v1/cashflow` (GET), `/v1/debt-strategies/simulate` (POST), `/v1/alerts` (GET), `/v1/alerts/{id}/read` (POST), `/v1/alerts/read-all` (POST).

**Steps:** atualizar `openapi.yaml`; `cd apps/web && pnpm gen:api && pnpm typecheck && pnpm lint && pnpm build`; atualizar README; `go test ./... -count=1`; commit `docs(api): openapi contract and TS types for phase 3 intelligence`.

---

### Task 9: Início — saúde financeira, alertas e próximos 30 dias

**Files:** Create `apps/web/src/components/health/health-card.tsx`, `apps/web/src/components/alerts/alert-item.tsx` (compartilhado com inbox), `apps/web/src/components/cashflow/projection-card.tsx`, `apps/web/e2e/intelligence.spec.ts`; Modify `apps/web/src/lib/types.ts` (aliases `HealthScore`, `CashflowResponse`, `SimulateResponse`, `AlertsResponse`, `Alert`), `apps/web/src/app/(app)/inicio/page.tsx` (fetch em paralelo: dashboard, `/v1/health-score`, `/v1/cashflow?days=30`, `/v1/alerts?unread=true`).

**Interfaces:** `HealthCard({ health })`: `status === "ok"` → `data-testid="health-score"` com score, rótulo da faixa (Saudável/Atenção/Crítico) com cor, barra de progresso e lista dos 4 componentes (label, score/100, explanation); `insufficient_data` → texto "Ainda não há dados suficientes para calcular a saúde financeira." + `missing.join(" ")`. `AlertItem({ alert })`: badge severidade (Info/Atenção/Crítico), título, corpo, período. `ProjectionCard({ cashflow })`: "Próximos 30 dias": saldo inicial, saldo final, menor saldo (data), se `first_negative_date` → aviso "Saldo pode ficar negativo em dd/mm"; até 5 eventos (data, descrição, valor). Início: ordem Saúde → Alertas (só se houver não lidos; até 3 + "Ver todos" → `/mais/alertas`) → cards atuais.

- [ ] **Step 1:** e2e `intelligence.spec.ts` (parte Início): seed via API: conta inicial 300000; receita 600000 em 2026-11-05 (Salário); despesa 150000 em 2026-11-10 (Mercado); entrada futura "Freela" 50000 expected 2026-12-25; `goto /inicio` (networkidle) → `health-score` visível com texto `/Saudável/`; texto "Próximos 30 dias" visível e "Freela"; ver falhar.
- [ ] **Step 2:** implementar; rodar `./scripts/e2e.sh intelligence` verde; typecheck/lint. **Step 3:** commit `feat(web): health score, 30-day projection and alerts on home`.

---

### Task 10: Inbox de alertas (`/mais/alertas`)

**Files:** Create `apps/web/src/components/alerts/alerts-view.tsx`, `apps/web/src/app/(app)/mais/alertas/page.tsx`, `apps/web/e2e/alerts.spec.ts`; Modify `apps/web/src/app/(app)/mais/page.tsx` (link Alertas com ícone Bell, após Casa).

**Interfaces:** página server: `serverApi<AlertsResponse>("/v1/alerts")` (GET avalia regras) → `AlertsView({ alerts, unreadCount })`: header "Alertas" + contagem; botão "Marcar todos como lidos" (desabilitado se unread 0) → `POST /v1/alerts/read-all` + `router.refresh()`; lista de `AlertItem` com botão "Marcar como lido" para não lidos → `POST /v1/alerts/{id}/read` + `router.refresh()`; vazio → "Nenhum alerta."; erro inline.

- [ ] **Step 1:** e2e: seed user+casa+conta; criar entrada futura expected com `expected_on` 10 dias atrás via API; `goto /mais` → link "Alertas" → `/mais/alertas` mostra alerta com título (ex.: "Entrada futura atrasada") e badge "Atenção"; clicar "Marcar como lido" → o botão some e `unread_count` zera; `goto /inicio` → seção de alertas não mostra mais o alerta não lido. Ver falhar.
- [ ] **Step 2:** implementar; `./scripts/e2e.sh alerts` verde. **Step 3:** commit `feat(web): alerts inbox with mark-as-read`.

---

### Task 11: Simulação de quitação (`/mais/dividas/simulacao`) + fluxo final

**Files:** Create `apps/web/src/components/debts/simulation-view.tsx`, `apps/web/src/app/(app)/mais/dividas/simulacao/page.tsx`, `apps/web/e2e/simulation.spec.ts`; Modify `apps/web/src/components/debts/debts-view.tsx` (link/botão "Simular quitação" → `/mais/dividas/simulacao`), `apps/web/src/components/debts/debt-detail-view.tsx` (link "Simular quitação"), `README.md` (Fase 3 concluída, roadmap Fase 4 próxima).

**Interfaces:** página server busca `GET /v1/debts?status=active` (mapa id→nome) → `SimulationView({ debts })`: input "Aporte extra mensal" (default "0,00"), botão "Simular" → `POST /v1/debt-strategies/simulate` `{strategy:"avalanche", extra_monthly_cents}`; render: se `alert` → caixa de aviso; se `assumptions` contém `taxa_ausente` → nota "Há dívidas sem taxa de juros informada; tratadas como 0%."; grid/lista de cards por estratégia presente (`avalanche`, `snowball`, `custom`): título (Avalanche / Snowball / Ordem personalizada), meses, juros totais, total pago, ordem das dívidas por nome, aviso se `unpayable`; destaque "Melhor opção: {Avalanche|Snowball} — economiza R$ x em juros"; erro 400/API inline; vazio (sem dívidas ativas) → mensagem.

- [ ] **Step 1:** e2e `simulation.spec.ts`: seed user+casa+conta; via API criar dívidas "Cartão caro" (100000, bps 1000, parcela 15000) e "Empréstimo barato" (50000, bps 200, parcela 10000); `goto /mais/dividas` → clicar "Simular quitação" → `/mais/dividas/simulacao`; preencher "Aporte extra mensal" "100,00" → "Simular" → visível "Avalanche", "Snowball", "Melhor opção"; no card Avalanche "Cartão caro" aparece antes de "Empréstimo barato" (assert via locator de ordem ou texto da ordem "Cartão caro → Empréstimo barato"); no card Snowball ordem inversa "Empréstimo barato → Cartão caro". Ver falhar.
- [ ] **Step 2:** implementar; `./scripts/e2e.sh simulation` verde; rodar suíte completa `make ci && ./scripts/e2e.sh`; atualizar README. **Step 3:** commit `feat(web): debt payoff simulation screen`.

## Critério de saída da Fase 3

- `make ci` e `./scripts/e2e.sh` verdes; CI/deploy verdes na `main`; `/jobs` incluído na imagem da API e documentado (scheduled machine).
- Score, fluxo de caixa, simulação e alertas determinísticos, testados e visíveis na UI (Início + `/mais/alertas` + `/mais/dividas/simulacao`).
- Próximo plano: Fase 4 — agente especialista (assistant-ui + AI SDK + OpenRouter, ferramentas somente leitura consumindo estes endpoints).
