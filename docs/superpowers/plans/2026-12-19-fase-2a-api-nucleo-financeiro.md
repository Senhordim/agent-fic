# Fase 2A — Núcleo Financeiro (API) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Entregar a API do núcleo financeiro (categorias, contas, cartões, compras parceladas/faturas/pagamentos, lançamentos/transferências, entradas futuras, dívidas, movimentos unificados e dashboard) com saldos e faturas corretos, cobertos por testes de integração — a base para a UI da Fase 2B e para o agente da Fase 4.

**Architecture:** Toda a matemática de datas/ciclos/parcelas vive num pacote puro `internal/finance` (testes de unidade). Persistência e transações de banco em `internal/store` (pgx). Handlers HTTP em `internal/httpapi` validam entrada, checam posse por household, chamam o store e respondem JSON. Escritas financeiras POST aceitam `Idempotency-Key` (claim em tabela + replay). Faturas de cartão são derivadas de compras + pagamentos (nunca persistidas como saldo editável).

**Tech Stack:** Go 1.26 (`net/http`, `pgx/v5`, `goose` embutido, `uuid`), Postgres 17, OpenAPI 3.1 + `openapi-typescript`.

**Spec:** `docs/superpowers/specs/2026-12-18-financas-domesticas-design.md` (§6, §7, §8, §12, §13).

> Este plano cobre só a **API** da Fase 2. A UI (Início, Movimentos, ＋, Mais) é o plano 2B, escrito depois, consumindo o contrato daqui.

## Global Constraints

- pt-BR em mensagens de erro; dinheiro em centavos (`int64`, sempre > 0 nos lançamentos); datas civis `YYYY-MM-DD` (query/body/JSON) e `YYYY-MM` para mês; representadas em Go como `time.Time` UTC meia-noite (civil date). "Hoje" = data civil em `America/Sao_Paulo` a partir de `s.now()` (tzdata embutido via `time/tzdata`).
- Erros de handler sempre no envelope `{"error":{"code","message"}}`: 400 `validation_error`, 401 `unauthenticated`, 403 `forbidden` (usuário sem household em rota financeira), 404 `not_found`, 409 `conflict` (duplicidade, estado inválido, em uso, vínculo), 413 `payload_too_large`, 429 `rate_limited`, 500 `internal`.
- Listagens retornam `{"items":[...]}` (e `"next_cursor": string|null` quando paginadas); recurso único retorna o objeto JSON direto; POST de criação retorna 201 com o objeto.
- Isolamento: toda query é escopada por `household_id` do `authCtx`; recurso de outra casa em path → 404 `not_found`; referência de outra casa/arquivada no body → 400 `validation_error` com mensagem específica.
- Arquivar (`archived_at`) em vez de apagar para categorias/contas/cartões; entidade arquivada não pode ser referenciada em novas escritas.
- Endpoints financeiros exigem household (`authCtx.HouseholdID != nil`), senão 403 `forbidden` (`requireHousehold`).
- `Idempotency-Key` em POSTs de escrita financeira: transações, transferências, compras, pagamentos de fatura, recebimento de entrada futura, pagamentos de dívida, atualizações de saldo devedor.
- Ordenações padrão: categorias `kind, lower(name)`; contas/cartões `lower(name)`; transações/movimentos `occurred_on DESC, created_at DESC, id DESC`; compras `purchase_date DESC, created_at DESC, id DESC`; entradas futuras `expected_on ASC, created_at ASC`; dívidas `created_at DESC`; faturas `closing_date ASC`.
- Paginação por cursor keyset: `limit` default 50, máx 100; cursor opaco base64url de JSON `{"d":"YYYY-MM-DD","c":"<RFC3339Nano>","i":"<uuid>"}`; `next_cursor` nulo quando não há próxima página.
- Testes de integração usam `testutil.NewTestPool(t)` (migra + trunca todas as tabelas: atualizar a lista do TRUNCATE para incluir as novas tabelas na Task 1). Testes de unidade não tocam o banco. Rodar com `TEST_DATABASE_URL=postgres://financas:financas@localhost:55432/financas?sslmode=disable`.
- Sem PII/financeiro em logs. `go vet`, `golangci-lint` (0 issues) e `gofmt -l` limpos.

## Contract Decisions

- **Cartão**: `closing_day`/`due_day` em 1..28. `InvoiceClosingDate(d, closingDay)` = data no mês de `d` no dia `closingDay` se `d.Day() <= closingDay`, senão no mês seguinte. A fatura identificada por `closing_date` C contém as parcelas do ciclo `(C - 1 mês, C]`. `InvoiceDueDate(C, closingDay, dueDay)` = dia `dueDay` no mesmo mês de C se `dueDay > closingDay`, senão no mês seguinte.
- **Compra parcelada**: `total_amount_cents >= installments_count` (cada parcela ≥ 1 centavo); sobra da divisão inteira vai na parcela 1 (`Installments`). Parcela `i` (1..n) cai na fatura `AddMonths(InvoiceClosingDate(purchase_date, closing_day), i-1)`.
- **Fatura derivada**: `total_cents` = soma das parcelas do ciclo; `paid_cents` = soma de `card_payments` do ciclo; `outstanding_cents = max(0, total_cents - paid_cents)`; `is_closed = closing_date < today`. `GET /v1/credit-cards/{id}/invoices` lista ciclos com parcelas ou pagamentos, mais o ciclo corrente (mesmo vazio), em ordem crescente de `closing_date`.
- **Limite usado do cartão**: `used_cents = max(0, Σ purchases.total_amount_cents − Σ card_payments.amount_cents)`; `available_cents = limit_cents − used_cents` (pode ser negativo).
- **Saldo da conta**: `initial_balance_cents + Σ(transactions.kind='income') − Σ(transactions.kind='expense')` incluindo todos os `bank_account_id` da conta (transferências entram como expense na origem e income no destino; pagamento de fatura e de dívida são expense).
- **Transferência**: cria 2 linhas em `transactions` (expense na origem, income no destino) com o mesmo `transfer_group_id`, `category_id = NULL`. Default de descrição: `Transferência para {destino}` / `Transferência de {origem}`. `DELETE /v1/transactions/{id}` numa linha de transferência apaga o grupo todo.
- **Pagamento de fatura**: gera `card_payments` + uma `transaction` expense na conta escolhida, `category_id = NULL`, `card_payment_id = payment.id` (não conta como despesa em resumo/movimentos por categoria).
- **Entrada futura**: `once` recebida → `status='received'`; `monthly` recebida → cria transação, `expected_on = NextMonthlyAfter(expected_on, occurred_on)`, `status` continua `expected`, `received_transaction_id` = última transação. `expected_on` de `monthly` avança em meses mantendo o dia ou clamping no último dia do mês.
- **Dívida**: pagamento gera expense na conta com `category_id` (default: categoria expense chamada "Dívidas", case-insensitive; se não existir → 400) e `debt_id`; reduz `outstanding_balance_cents`; chegar a 0 → `settled`. Pagamento > saldo devedor → 400; dívida `settled` → 409. `balance-updates` altera saldo (>= 0, registra histórico) e settle em 0. `GET /v1/debts/{id}` → `{"debt": Debt, "balance_updates": [...], "payments": [Transaction...]}`.
- **Transações vinculadas**: linhas com `transfer_group_id`, `card_payment_id`, `future_income_id` ou `debt_id` não podem ser editadas por `PATCH` (409 `conflict` "lançamento vinculado"); `DELETE` só remove manuais (sem vínculo) e transferências (grupo); demais → 409.
- **Resumo do mês (dashboard)**: `income_cents` = Σ transactions `kind='income'` com `category_id IS NOT NULL` no mês (`occurred_on`); `expense_cents` = Σ transactions `kind='expense'` com `category_id IS NOT NULL` + Σ `purchases.total_amount_cents` com `purchase_date` no mês; `net_cents = income − expense`. Transferências e pagamentos de fatura têm `category_id NULL` e ficam de fora; pagamento de dívida entra como despesa (categoria "Dívidas").
- **Movimentos unificados** (`GET /v1/movements`): união de `transactions` (todas, `entry_type="transaction"`, `bank_account` preenchido) e `purchases` (`entry_type="purchase"`, `kind="expense"`, `occurred_on=purchase_date`, `amount_cents=total_amount_cents`, `credit_card` preenchido). Ordenação e cursor por `(occurred_on, created_at, id) DESC`. Filtros: `from,to,kind,category_id,bank_account_id,credit_card_id,search`.
- **Seed de categorias padrão** na criação da casa (`CreateHouseholdWithOwner`) e backfill das casas existentes na migração: income `Salário` (`#16a34a`,`wallet`), `Outros ganhos` (`#22c55e`,`plus-circle`); expense `Moradia` (`#ef4444`,`home`), `Mercado` (`#f97316`,`shopping-cart`), `Transporte` (`#eab308`,`car`), `Saúde` (`#ec4899`,`heart-pulse`), `Educação` (`#3b82f6`,`book-open`), `Lazer` (`#8b5cf6`,`gamepad-2`), `Assinaturas` (`#06b6d4`,`repeat`), `Dívidas` (`#dc2626`,`landmark`), `Outros` (`#64748b`,`circle`).
- **Idempotência**: `Idempotency-Key` (1..255 chars). Claim via `INSERT ... ON CONFLICT DO NOTHING` em `idempotency_keys`; hash SHA-256 de `METHOD\nPATH\nBODY`. Chave existente: hash diferente → 409 `conflict`; `status_code IS NULL` e claim com < 60s → 409 `conflict` "requisição em andamento"; claim expirado (> 60s) → retoma; completo → replay do status/corpo com header `Idempotent-Replayed: true`. Resposta 2xx grava status/corpo; não-2xx libera a chave.

## Review Focus

1. Compra no dia do fechamento, no dia seguinte, virada de ano e fechamento 28 → parcela cai na fatura certa (Tasks 1, 7).
2. Total não divisível (ex.: R$ 10,00 em 3x; R$ 1,00 em 7x) → soma exata, sobra na 1ª parcela, nunca parcela zero (Tasks 1, 7).
3. Transferência e pagamento de fatura não contam como despesa/receita no resumo do mês e não dobram saldo (Tasks 4, 8, 11).
4. Entrada futura mensal recebida com atraso → próxima ocorrência estritamente após o recebimento; `once` vira `received` e rejeita novo recebimento (Task 9).
5. Referenciar categoria/conta/cartão/dívida de outra casa ou arquivado → 400/404, nunca 500; pagar mais que o saldo devedor ou que a fatura em aberto → 400; estados inválidos → 409 (Tasks 2–11).
6. Mesma `Idempotency-Key` com corpo diferente → 409; reenvio idêntico → replay sem duplicar; falha não bloqueia retry; corrida simultânea cria no máximo 1 recurso (Task 5).

---

### Task 1: Migração do núcleo financeiro + pacote `finance`

**Files:**
- Create: `apps/api/migrations/00002_finance_core.sql`, `apps/api/internal/finance/dates.go`, `cycles.go`, `installments.go`, `defaults.go`, `dates_test.go`, `cycles_test.go`, `installments_test.go`
- Modify: `apps/api/internal/testutil/db.go` (TRUNCATE inclui todas as tabelas novas, ordem `households, users, sessions, invites, household_members, categories, bank_accounts, credit_cards, purchases, transactions, card_payments, future_incomes, debts, debt_balance_updates, idempotency_keys RESTART IDENTITY CASCADE`)

**Interfaces:**
- `package finance` (nomes exportados):
  - `const DateLayout = "2006-01-02"`
  - `func Location() *time.Location` (America/Sao_Paulo; `_ "time/tzdata"` embutido no pacote)
  - `func Today(now time.Time) time.Time` — data civil de SP como `time.Time` UTC meia-noite
  - `func ParseDate(s string) (time.Time, error)` (estrito `YYYY-MM-DD`), `func FormatDate(d time.Time) string`
  - `func ParseMonth(s string) (first, last time.Time, err error)` (estrito `YYYY-MM`), `func MonthRange(d time.Time) (first, last time.Time)`
  - `func Installments(total int64, n int) []int64`
  - `func InvoiceClosingDate(d time.Time, closingDay int) time.Time`
  - `func AddMonths(d time.Time, months int) time.Time` (mantém dia; usado com dias 1..28)
  - `func InvoiceDueDate(closingDate time.Time, closingDay, dueDay int) time.Time`
  - `func PurchaseInvoiceClosings(purchaseDate time.Time, closingDay, n int) []time.Time`
  - `func AddMonthsClamped(d time.Time, months int) time.Time`
  - `func NextMonthlyAfter(expectedOn, after time.Time) time.Time` (menor ocorrência mensal de `expectedOn` (clamping) estritamente > `after`)
  - `type DefaultCategory struct{ Name, Kind, Color, Icon string }`; `var DefaultCategories []DefaultCategory` (11 itens do Contract Decisions)
- Schema: tabelas do Contract Decisions (`categories`, `bank_accounts`, `credit_cards`, `purchases`, `transactions`, `card_payments`, `future_incomes`, `debts`, `debt_balance_updates`, `idempotency_keys`) com os CHECKs/índices/FKs descritos, incluindo `idempotency_keys.claimed_at timestamptz NOT NULL DEFAULT now()`, backfill das categorias padrão para households existentes via `INSERT ... SELECT ... CROSS JOIN (VALUES ...) ... ON CONFLICT DO NOTHING`, e `-- +goose Down` com `DROP TABLE` na ordem inversa de dependência.

- [ ] **Step 1: Escrever os testes de unidade que falham**

`dates_test.go`:
- `TestTodayUsesSaoPaulo`: `Today(time.Date(2026, 12, 19, 2, 30, 0, 0, time.UTC))` → 2026-12-18; `Today(time.Date(2026, 12, 19, 3, 0, 0, 0, time.UTC))` → 2026-12-19.
- `TestParseDate`: aceita `2026-12-18`; rejeita `2026-2-3`, `2026-02-30`, `18/12/2026`, ``.
- `TestParseMonthAndRange`: `ParseMonth("2026-02")` → 2026-02-01..2026-02-28; `MonthRange(2028-02-10)` → ..2028-02-29; `ParseMonth("2026-13")` erro; `MonthRange(2026-12-18)` → 2026-12-01..2026-12-31.
- `TestAddMonthsClamped`: `2026-01-31 +1` → 2026-02-28; `2026-03-31 -1` → 2026-02-28; `2026-12-15 +2` → 2027-02-15.
- `TestNextMonthlyAfter`: `(2026-12-05, 2026-12-10)` → 2027-01-05; `(2026-11-05, 2026-12-10)` → 2027-01-05; `(2026-01-31, 2026-02-01)` → 2026-02-28; `(2026-01-31, 2026-03-01)` → 2026-03-31.

`cycles_test.go`:
- `TestInvoiceClosingDate` (tabela): fechamento 10: `2026-12-10`→`2026-12-10`; `2026-12-11`→`2027-01-10`; `2027-01-10`→`2027-01-10`; fechamento 28: `2026-02-28`→`2026-02-28`; `2026-03-01`→`2026-03-28`; `2024-02-29`→`2024-03-28`.
- `TestInvoiceDueDate`: (fechamento 10, venc 20) closing 2026-12-10 → 2026-12-20; (20, 10) → 2027-01-10; (28, 28) → mês seguinte 2027-01-28.
- `TestPurchaseInvoiceClosings`: `2026-12-11`, fechamento 10, n=3 → `[2027-01-10, 2027-02-10, 2027-03-10]`; `2026-12-10`, fechamento 10, n=2 → `[2026-12-10, 2027-01-10]`.

`installments_test.go`: tabela `{total, n, want}`: `{1000,3,[334,333,333]}`, `{100,7,[16,14,14,14,14,14,14]}`, `{120000,12, 12×10000}`, `{5,5,[1,1,1,1,1]}`, `{1,1,[1]}`; somatório de cada caso igual a `total`.

- [ ] **Step 2: Rodar e ver falhar**

```bash
cd apps/api && go test ./internal/finance -v
```
Expected: FAIL (pacote inexistente).

- [ ] **Step 3: Implementar o pacote `finance`, a migração e atualizar o TRUNCATE do testutil**

Datas sempre em UTC meia-noite (`time.Date(y,m,d,0,0,0,0,time.UTC)`); funções de ciclo operam sobre `Year()/Month()/Day()` do valor recebido.

- [ ] **Step 4: Rodar e ver passar**

```bash
cd apps/api && TEST_DATABASE_URL='postgres://financas:financas@localhost:55432/financas?sslmode=disable' go test ./... -count=1
```
Expected: PASS (inclui `TestReadyzOK`, que aplica a migração 00002 no banco de teste). Rodar `go test ./internal/finance -v` para ver todos os casos.

- [ ] **Step 5: Commit**

```bash
git add apps/api && git commit -m "feat(finance): core finance schema and pure domain math (cycles, installments, dates)"
```

---

### Task 2: Categorias (CRUD, arquivamento, seed padrão)

**Files:**
- Create: `apps/api/internal/store/categories.go`, `apps/api/internal/httpapi/categories_handlers.go`, `apps/api/internal/httpapi/categories_handlers_test.go`
- Modify: `apps/api/internal/store/errors.go` (novos sentinelas `ErrDuplicate`, `ErrInUse`, `ErrConflict`, `ErrLinked`), `apps/api/internal/store/households.go` (seed de categorias dentro da tx de `CreateHouseholdWithOwner`), `apps/api/internal/httpapi/server.go`

**Interfaces:**
- `store`:
  - `type Category struct { ID, HouseholdID uuid.UUID; Name, Kind, Color, Icon string; ArchivedAt *time.Time; CreatedAt time.Time }`
  - `type CategoryUpdate struct { Name, Color, Icon *string; Archived *bool }`
  - `func ListCategories(ctx, pool, householdID uuid.UUID, kind string, includeArchived bool) ([]Category, error)`
  - `func GetCategory(ctx, pool, householdID, id uuid.UUID) (Category, error)` (`ErrNotFound`)
  - `func CreateCategory(ctx, pool, householdID uuid.UUID, name, kind, color, icon string) (Category, error)` (`ErrDuplicate`)
  - `func UpdateCategory(ctx, pool, householdID, id uuid.UUID, up CategoryUpdate) (Category, error)` (`ErrDuplicate`, `ErrNotFound`)
  - `func DeleteCategory(ctx, pool, householdID, id uuid.UUID) error` (`ErrNotFound`; FK `23503` → `ErrInUse`)
- Rotas (todas com `requireHousehold`):
  - `GET /v1/categories?kind=income|expense&include_archived=true` → `{"items":[Category...]}`
  - `POST /v1/categories` body `{name, kind, color?, icon?}` (name trim 1..40; kind enum; defaults `#64748b`/`circle`) → 201 `Category`; duplicado (mesmo kind, nome case-insensitive) → 409 `conflict` ("já existe uma categoria com esse nome")
  - `PATCH /v1/categories/{id}` body parcial `{name?, color?, icon?, archived?}` → 200 `Category`; `archived:true` seta `archived_at=now()`, `false` zera
  - `DELETE /v1/categories/{id}` → 204; em uso → 409 `conflict` ("categoria em uso; arquive em vez de excluir")
- `CreateHouseholdWithOwner` insere as 11 categorias de `finance.DefaultCategories` na mesma tx; demais erros inalterados.

- [ ] **Step 1: Escrever os testes de integração que falham** (`categories_handlers_test.go`, helpers `registerUser`, `createHousehold`, `do`, `errorCode` já existentes)
- `TestCategoryDefaultsSeeded`: criar casa → `GET /v1/categories` tem 11 itens (2 income, 9 expense), inclui "Salário" e "Dívidas".
- `TestCategoryCRUD`: criar expense "Pets" (201, defaults color/icon); listar `kind=expense` traz Pets; `PATCH` renomeia/cor/ícone; arquivar (`archived:true`) some da lista default e aparece com `include_archived=true`; desarquivar volta.
- `TestCategoryDuplicateCaseInsensitive`: criar "pets" depois "Pets" → 409 `conflict`; mesmo nome em kind diferente → 201; casa B pode ter "Pets".
- `TestCategoryDeleteUnused`: criar categoria sem uso → DELETE 204 → `GET` não lista; DELETE de outra casa → 404; `PATCH` de outra casa → 404.
- `TestCategoryValidation`: name vazio/41 chars, kind inválido, cor fora de `#rrggbb` → 400 `validation_error`.
- `TestFinanceRoutesRequireHousehold`: usuário sem casa em `GET /v1/categories` → 403 `forbidden`.

- [ ] **Step 2: Rodar e ver falhar**

```bash
cd apps/api && TEST_DATABASE_URL='postgres://financas:financas@localhost:55432/financas?sslmode=disable' go test ./internal/httpapi -run 'TestCategory|TestFinanceRoutesRequireHousehold' -count=1
```
Expected: FAIL.

- [ ] **Step 3: Implementar store, handlers, seed e rotas**

`requireHousehold(next func(w,r,ac authCtx))` em `middleware.go`: se `ac.HouseholdID == nil` → 403 `forbidden` ("você ainda não pertence a uma casa"). `CreateHouseholdWithOwner` faz loop de insert das categorias padrão na tx (uuid.New para cada). `DeleteCategory`: `DELETE ...`; `pgconn.PgError` `23503` → `ErrInUse`; `RowsAffected()==0` → `ErrNotFound`. Duplicata em create/update: `23505` → `ErrDuplicate`.

- [ ] **Step 4: Rodar e ver passar**

```bash
cd apps/api && TEST_DATABASE_URL='postgres://financas:financas@localhost:55432/financas?sslmode=disable' go test ./... -count=1
```
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/api && git commit -m "feat(api): categories with default seed, archive and delete rules"
```

---

### Task 3: Contas bancárias e saldo

**Files:**
- Create: `apps/api/internal/store/accounts.go`, `apps/api/internal/httpapi/accounts_handlers.go`, `apps/api/internal/httpapi/accounts_handlers_test.go`
- Modify: `apps/api/internal/httpapi/server.go`

**Interfaces:**
- `store`:
  - `type BankAccount struct { ID, HouseholdID uuid.UUID; Name, Institution, Type string; InitialBalanceCents, BalanceCents int64; ArchivedAt *time.Time; CreatedAt, UpdatedAt time.Time }`
  - `type AccountInput struct { Name, Institution, Type string; InitialBalanceCents int64 }`
  - `type AccountUpdate struct { Name, Institution, Type *string; InitialBalanceCents *int64; Archived *bool }`
  - `func ListBankAccounts(ctx, pool, householdID uuid.UUID, includeArchived bool) ([]BankAccount, error)` (balance calculado em SQL: inicial + Σ income − Σ expense das transactions da conta)
  - `func GetBankAccount(ctx, pool, householdID, id uuid.UUID) (BankAccount, error)`
  - `func CreateBankAccount(ctx, pool, householdID uuid.UUID, in AccountInput) (BankAccount, error)` (`ErrDuplicate`)
  - `func UpdateBankAccount(ctx, pool, householdID, id uuid.UUID, up AccountUpdate) (BankAccount, error)` (`ErrDuplicate`, `ErrNotFound`)
- Rotas (`requireHousehold`):
  - `GET /v1/bank-accounts?include_archived=true` → `{"items":[BankAccount...]}`
  - `POST /v1/bank-accounts` body `{name, institution?, type, initial_balance_cents?}` → 201 `BankAccount` (balance = inicial). Validação: name 1..80; type ∈ checking|savings|cash|other; duplicado entre ativas (case-insensitive) → 409 `conflict`.
  - `GET /v1/bank-accounts/{id}` → 200; `PATCH /v1/bank-accounts/{id}` body parcial `{name?, institution?, type?, initial_balance_cents?, archived?}` → 200.
  - Sem DELETE (apenas arquivar).

- [ ] **Step 1: Escrever os testes que falham**
- `TestBankAccountCRUDAndBalance`: criar conta `initial_balance_cents: 100000` → 201 com `balance_cents: 100000`; `PATCH` nome/instituição/tipo; `PATCH archived:true` → some da lista default, aparece com `include_archived=true`; desarquivar.
- `TestBankAccountDuplicateAndValidation`: nome duplicado case-insensitive entre ativas → 409 `conflict`; após arquivar uma, pode criar com o mesmo nome; tipo inválido, nome vazio → 400 `validation_error`.
- `TestBankAccountIsolation`: conta de outra casa em GET/PATCH por id → 404 `not_found`.

- [ ] **Step 2: Rodar e ver falhar**: `go test ./internal/httpapi -run TestBankAccount -count=1` (com `TEST_DATABASE_URL`). Expected: FAIL.

- [ ] **Step 3: Implementar store, handlers e rotas**

SQL de lista:
```sql
SELECT a.id, a.household_id, a.name, a.institution, a.type, a.initial_balance_cents,
       a.initial_balance_cents + COALESCE(SUM(CASE t.kind WHEN 'income' THEN t.amount_cents ELSE -t.amount_cents END), 0) AS balance_cents,
       a.archived_at, a.created_at, a.updated_at
  FROM bank_accounts a
  LEFT JOIN transactions t ON t.bank_account_id = a.id
 WHERE a.household_id = $1 [AND a.archived_at IS NULL]
 GROUP BY a.id ORDER BY lower(a.name)
```
(valor `initial_balance_cents` pode ser negativo; sem CHECK restritivo).

- [ ] **Step 4: Rodar e ver passar**: `go test ./... -count=1`. Expected: PASS.

- [ ] **Step 5: Commit**: `git add apps/api && git commit -m "feat(api): bank accounts with derived balance"`

---

### Task 4: Lançamentos manuais, transferências e efeito no saldo

**Files:**
- Create: `apps/api/internal/store/transactions.go`, `apps/api/internal/httpapi/transactions_handlers.go`, `apps/api/internal/httpapi/transactions_handlers_test.go`
- Modify: `apps/api/internal/httpapi/server.go`, `apps/api/internal/httpapi/categories_handlers_test.go` (teste de categoria em uso)

**Interfaces:**
- `store`:
  - `type Transaction struct { ID, HouseholdID uuid.UUID; Kind string; AmountCents int64; OccurredOn time.Time; Description string; CategoryID *uuid.UUID; Category *Category; BankAccountID uuid.UUID; BankAccountName string; TransferGroupID, CardPaymentID, FutureIncomeID, DebtID *uuid.UUID; CreatedAt, UpdatedAt time.Time }`
  - `type TransactionInput struct { Kind string; AmountCents int64; OccurredOn time.Time; Description string; CategoryID, BankAccountID uuid.UUID }`
  - `type TransactionUpdate struct { AmountCents *int64; OccurredOn *time.Time; Description *string; CategoryID *uuid.UUID; BankAccountID *uuid.UUID }`
  - `type TransactionFilter struct { From, To *time.Time; Kind string; CategoryID, BankAccountID *uuid.UUID; Search string; Limit int; Cursor string }`
  - `func CreateTransaction(ctx, pool, householdID, createdBy uuid.UUID, in TransactionInput) (Transaction, error)`
  - `func GetTransaction(ctx, pool, householdID, id uuid.UUID) (Transaction, error)`
  - `func ListTransactions(ctx, pool, householdID uuid.UUID, f TransactionFilter) (items []Transaction, nextCursor string, err error)`
  - `func UpdateTransaction(ctx, pool, householdID, id uuid.UUID, up TransactionUpdate) (Transaction, error)` — `ErrNotFound`; qualquer vínculo (`transfer_group_id`/`card_payment_id`/`future_income_id`/`debt_id` não nulos) → `ErrLinked`
  - `func DeleteTransaction(ctx, pool, householdID, id uuid.UUID) error` — manual: apaga; `transfer_group_id` (sem outros vínculos): apaga todas as linhas do grupo na mesma tx; demais vinculadas → `ErrLinked`; inexistente → `ErrNotFound`
  - `func CreateTransfer(ctx, pool, householdID, createdBy, fromAccountID, toAccountID uuid.UUID, amount int64, occurredOn time.Time, description string) (from, to Transaction, err error)` (tx: 2 inserts com mesmo `transfer_group_id`; `description` vazio → defaults)
  - `func Cursor` helpers internos (encode/decode) no pacote store; `type Cursor struct{ D string `json:"d"`; C string `json:"c"`; I string `json:"i"` }`
- Rotas (`requireHousehold`):
  - `GET /v1/transactions?from&to&kind&category_id&bank_account_id&search&limit&cursor` → `{"items":[Transaction...],"next_cursor":string|null}`
  - `POST /v1/transactions` body `TransactionInput` → 201 `Transaction`. Validação no handler: kind income|expense; amount > 0; occurred_on data válida; description 1..120; `GetCategory` (deve existir na casa, `category.kind == kind`, não arquivada); `GetBankAccount` (existe, não arquivada). Referência inválida → 400 `validation_error` (mensagens: "categoria não encontrada"/"categoria arquivada"/"a categoria deve ser do tipo ..."/"conta não encontrada"/"conta arquivada").
  - `GET /v1/transactions/{id}` → 200 `Transaction`; `PATCH /v1/transactions/{id}` body parcial `TransactionUpdate` → 200 (só manuais; `ErrLinked` → 409 `conflict` "lançamento vinculado"); `DELETE /v1/transactions/{id}` → 204 (`ErrLinked` → 409; transferência apaga o grupo).
  - `POST /v1/transfers` body `{from_account_id, to_account_id, amount_cents, occurred_on, description?}` → 201 `{"transfer_group_id": uuid, "from": Transaction, "to": Transaction}`; contas iguais → 400; alguma inexistente/arquivada/outra casa → 400 `validation_error`.

- [ ] **Step 1: Escrever os testes que falham**
- `TestTransactionCreateUpdatesBalance`: conta A (inicial 0); despesa 5000 em A → saldo −5000; receita 20000 → 15000; `GET /v1/transactions` mostra 2 itens ordenados (data desc) com `category` e `bank_account_name`.
- `TestTransactionValidation`: categoria income com despesa → 400; categoria/arquivada → 400; conta arquivada → 400; amount 0/negativo → 400; descrição vazia/121 → 400; occurred_on inválida → 400; referências de outra casa → 400 `validation_error`; categoria de outra casa em `category_id` de casa A → 400.
- `TestTransactionPatchAndDelete`: PATCH muda valor/data/categoria/conta → saldo das contas reflete; `GET /{id}`; DELETE manual → 204 e saldo volta; DELETE de outro household → 404.
- `TestTransferMovesBalance`: A (10000) → B (0): transferência 3000 → A 7000, B 3000; 2 linhas com mesmo `transfer_group_id`, `category: null`, `kind` expense/income; descrições default; `DELETE` uma linha → apaga as duas e saldos voltam a 10000/0; PATCH numa linha da transferência → 409 `conflict`; transferir para mesma conta → 400; conta arquivada → 400.
- `TestTransactionListFiltersAndPagination`: 3 despesas em datas diferentes/categorias diferentes; filtro `kind`, `category_id`, `from/to`, `search` (case-insensitive em descrição); `limit=2` → 2 itens + `next_cursor`; segunda página com cursor → 1 item e `next_cursor` null; cursor inválido → 400 `validation_error`.
- `TestCategoryDeleteInUse`: despesa usando categoria "Pets" → DELETE categoria → 409 `conflict`.

- [ ] **Step 2: Rodar e ver falhar**: `go test ./internal/httpapi -run 'TestTransaction|TestTransfer|TestCategoryDeleteInUse' -count=1`. Expected: FAIL.

- [ ] **Step 3: Implementar store, handlers e rotas**

Detalhes: `GetTransaction`/`ListTransactions` fazem `LEFT JOIN categories c ...` e `JOIN bank_accounts a ...` para montar `Category` (nil quando `category_id` NULL) e `BankAccountName`; ordenação `t.occurred_on DESC, t.created_at DESC, t.id DESC`; keyset `WHERE (t.occurred_on, t.created_at, t.id) < ($d::date, $c::timestamptz, $i::uuid)`; `limit+1` para decidir `next_cursor`. Busca `description ILIKE '%'||escaped||'%'` (escapar `%`/`_`). `CreateTransfer`: valida contas no handler (`GetBankAccount`); store insere as duas linhas em tx com `uuid.New()` e retorna os dois `Transaction` montados via `GetTransaction` após commit (ou construção direta). `PATCH`: atualizar só campos não nulos de `TransactionUpdate` via query dinâmica; antes checar vínculos (`SELECT ... FOR UPDATE` em tx: se vinculada → `ErrLinked`); validar categoria/conta no handler quando fornecidas.

- [ ] **Step 4: Rodar e ver passar**: `go test ./... -count=1`. Expected: PASS.

- [ ] **Step 5: Commit**: `git add apps/api && git commit -m "feat(api): manual transactions, transfers and balance effects"`

---

### Task 5: Idempotência em escritas financeiras

**Files:**
- Create: `apps/api/internal/store/idempotency.go`, `apps/api/internal/httpapi/idempotency.go`, `apps/api/internal/httpapi/idempotency_test.go`
- Modify: `apps/api/internal/httpapi/server.go` (aplicar `s.idempotent(...)` em `POST /v1/transactions` e `POST /v1/transfers`)

**Interfaces:**
- `store`:
  - `type IdemState struct { Completed bool; StatusCode int; Body string }` (vazio = não existe)
  - `func ClaimIdempotencyKey(ctx, pool, householdID uuid.UUID, key string, requestHash []byte, now time.Time) (state IdemState, won bool, err error)` — tenta `INSERT ... ON CONFLICT DO NOTHING`; se inseriu → `(zero, true, nil)`; senão `SELECT ... FOR UPDATE`:
    - hash diferente → `ErrConflict`
    - `status_code IS NOT NULL` → `(state, false, nil)`
    - `status_code IS NULL` e `claimed_at >= now - 60s` → `ErrConflict` (em andamento)
    - `status_code IS NULL` e claim expirado → `UPDATE ... SET request_hash=$2, claimed_at=$3` → `(zero, true, nil)`
  - `func CompleteIdempotencyKey(ctx, pool, householdID uuid.UUID, key string, status int, body string) error`
  - `func ReleaseIdempotencyKey(ctx, pool, householdID uuid.UUID, key string) error`
- `httpapi`:
  - `func (s *Server) idempotent(next func(http.ResponseWriter, *http.Request, authCtx)) func(http.ResponseWriter, *http.Request, authCtx)`
  - Comportamento: sem header `Idempotency-Key` → `next` direto; header inválido (vazio após trim ou > 255) → 400 `validation_error`; corpo lido (limite `maxBodyBytes`; maior → 413 `payload_too_large`) e restaurado em `r.Body`; hash `sha256(METHOD+"\n"+PATH+"\n"+BODY)`; `ClaimIdempotencyKey`: `ErrConflict` → 409 `conflict` (mensagem "Idempotency-Key reutilizada com outra requisição" ou "requisição em andamento"); `won=false` → escreve status/corpo gravados + header `Idempotent-Replayed: true`; `won=true` → executa `next` com ResponseWriter que captura status/corpo; status 2xx → `CompleteIdempotencyKey`; não-2xx → `ReleaseIdempotencyKey`; copia status/corpo/headers capturados para a resposta real.
  - `store.ErrConflict` (sentinel) já existe da Task 2.

- [ ] **Step 1: Escrever os testes que falham**
- `TestIdempotentCreateTransactionReplays`: POST `/v1/transactions` com `Idempotency-Key: k1` → 201 id X; repetir mesma body/key → 201 id X com header `Idempotent-Replayed: true`; lista tem 1 transação; saldo debitado uma vez.
- `TestIdempotentKeyBodyMismatch`: mesma key `k1` com body diferente → 409 `conflict`.
- `TestIdempotentFailedRequestReleases`: POST inválido (amount 0) com key `k2` → 400; POST válido com a mesma key `k2` → 201 (chave liberada); repetir o válido com `k2` → replay.
- `TestIdempotentConcurrentSameKey`: duas goroutines com mesma key/body → exatamente um 201 sem `Idempotent-Replayed`; a outra resposta é 201 com replay ou 409; exatamente 1 transação criada.
- `TestIdempotentTransferReplays`: POST `/v1/transfers` com key → 201; replay devolve os mesmos ids; saldo movido uma vez.
- `TestIdempotentKeyTooLong`: header com 256 chars → 400 `validation_error`.

- [ ] **Step 2: Rodar e ver falhar**: `go test ./internal/httpapi -run TestIdempotent -count=1`. Expected: FAIL.

- [ ] **Step 3: Implementar store + middleware e aplicar nas rotas**

Captura de resposta: struct `captureWriter{header http.Header; status int; buf bytes.Buffer}` implementando `http.ResponseWriter`; ao final, copiar headers, `WriteHeader(status)`, escrever `buf`. Em `Handler()`: `mux.HandleFunc("POST /v1/transactions", s.requireAuth(s.idempotent(s.handleCreateTransaction)))` e idem para `/v1/transfers`.

- [ ] **Step 4: Rodar e ver passar**: `go test ./... -count=1 -race`. Expected: PASS.

- [ ] **Step 5: Commit**: `git add apps/api && git commit -m "feat(api): Idempotency-Key support on financial writes"`

---

### Task 6: Cartões de crédito (CRUD)

**Files:**
- Create: `apps/api/internal/store/cards.go`, `apps/api/internal/httpapi/cards_handlers.go`, `apps/api/internal/httpapi/cards_handlers_test.go`
- Modify: `apps/api/internal/httpapi/server.go`

**Interfaces:**
- `store`:
  - `type CreditCard struct { ID, HouseholdID uuid.UUID; Name, Issuer string; LimitCents int64; ClosingDay, DueDay int; PaymentAccountID *uuid.UUID; UsedCents, AvailableCents int64; ArchivedAt *time.Time; CreatedAt, UpdatedAt time.Time }`
  - `type CardInput struct { Name, Issuer string; LimitCents int64; ClosingDay, DueDay int; PaymentAccountID *uuid.UUID }`
  - `type CardUpdate struct { Name, Issuer *string; LimitCents *int64; ClosingDay, DueDay *int; PaymentAccountID **uuid.UUID`? — usar `PaymentAccountID *uuid.UUID` + `ClearPaymentAccount bool`}`
  - `func ListCreditCards(ctx, pool, householdID uuid.UUID, includeArchived bool) ([]CreditCard, error)`
  - `func GetCreditCard(ctx, pool, householdID, id uuid.UUID) (CreditCard, error)`
  - `func CreateCreditCard(ctx, pool, householdID uuid.UUID, in CardInput) (CreditCard, error)` (`ErrDuplicate`)
  - `func UpdateCreditCard(ctx, pool, householdID, id uuid.UUID, up CardUpdate) (CreditCard, error)`
  - `func cardUsedCents(ctx, pool, cardID uuid.UUID) (int64, error)` — `max(0, Σ purchases.total_amount_cents − Σ card_payments.amount_cents)`
- Rotas (`requireHousehold`):
  - `GET /v1/credit-cards?include_archived=true` → `{"items":[CreditCard...]}` com `used_cents`/`available_cents`
  - `POST /v1/credit-cards` body `CardInput` → 201 `CreditCard`; validação: name 1..80; issuer ≤ 80; limit ≥ 0; closing_day/due_day 1..28; `payment_account_id` opcional (existe na casa e não arquivada, senão 400); nome duplicado entre ativos → 409 `conflict`.
  - `GET /v1/credit-cards/{id}` → 200; `PATCH /v1/credit-cards/{id}` body parcial `{name?, issuer?, limit_cents?, closing_day?, due_day?, payment_account_id?, clear_payment_account?, archived?}` → 200; `archived:true` só permitido se `used_cents == 0` (senão 409 `conflict` "cartão com faturas em aberto").

- [ ] **Step 1: Escrever os testes que falham**
- `TestCreditCardCRUD`: criar cartão (limit 500000, closing 10, due 20, payment account opcional) → 201 com `used_cents: 0`, `available_cents: 500000`; listar; PATCH limite/dias/nome; `PATCH archived:true` → some da lista default; `include_archived=true` aparece.
- `TestCreditCardValidationAndDuplicate`: closing_day 0/29, due_day 29, limit −1, nome vazio → 400; nome duplicado case-insensitive → 409; `payment_account_id` de outra casa/arquivada → 400; clear payment account via `clear_payment_account: true` → `payment_account_id: null`.
- `TestCreditCardIsolation`: cartão de outra casa em GET/PATCH → 404.

- [ ] **Step 2: Rodar e ver falhar**: `go test ./internal/httpapi -run TestCreditCard -count=1`. Expected: FAIL.

- [ ] **Step 3: Implementar store, handlers e rotas**

- [ ] **Step 4: Rodar e ver passar**: `go test ./... -count=1`. Expected: PASS.

- [ ] **Step 5: Commit**: `git add apps/api && git commit -m "feat(api): credit cards CRUD with used limit"`

---

### Task 7: Compras no cartão e faturas derivadas

**Files:**
- Create: `apps/api/internal/store/purchases.go`, `apps/api/internal/httpapi/purchases_handlers.go`, `apps/api/internal/httpapi/purchases_handlers_test.go`
- Modify: `apps/api/internal/httpapi/server.go` (aplicar `s.idempotent` no `POST /v1/purchases`)

**Interfaces:**
- `store`:
  - `type Purchase struct { ID, HouseholdID uuid.UUID; CreditCardID uuid.UUID; CreditCardName string; Description string; CategoryID uuid.UUID; Category Category; TotalAmountCents int64; InstallmentsCount int; PurchaseDate time.Time; CreatedAt, UpdatedAt time.Time }`
  - `type PurchaseInput struct { CreditCardID uuid.UUID; Description string; CategoryID uuid.UUID; TotalAmountCents int64; InstallmentsCount int; PurchaseDate time.Time }`
  - `type PurchaseUpdate struct { CreditCardID, CategoryID *uuid.UUID; Description, TotalAmountCents, InstallmentsCount, PurchaseDate *... }` (ponteiros por campo)
  - `type PurchaseFilter struct { From, To *time.Time; CreditCardID, CategoryID *uuid.UUID; Search string; Limit int; Cursor string }`
  - `type InstallmentItem struct { PurchaseID uuid.UUID; Description string; Category Category; InstallmentNumber, InstallmentsCount int; AmountCents int64; PurchaseDate time.Time }`
  - `type Invoice struct { ClosingDate, DueDate time.Time; TotalCents, PaidCents, OutstandingCents int64; IsClosed bool; Items []InstallmentItem }`
  - `func CreatePurchase(ctx, pool, householdID, createdBy uuid.UUID, in PurchaseInput) (Purchase, error)`
  - `func GetPurchase(ctx, pool, householdID, id uuid.UUID) (Purchase, error)`
  - `func ListPurchases(ctx, pool, householdID uuid.UUID, f PurchaseFilter) ([]Purchase, string, error)`
  - `func UpdatePurchase(ctx, pool, householdID, id uuid.UUID, up PurchaseUpdate) (Purchase, error)`
  - `func DeletePurchase(ctx, pool, householdID, id uuid.UUID) error`
  - `func CardInvoices(ctx, pool, householdID, cardID uuid.UUID, today time.Time) ([]Invoice, error)` — deriva conforme Contract Decisions; `ErrNotFound` se cartão não existe na casa.
- Rotas (`requireHousehold`):
  - `GET /v1/purchases?from&to&credit_card_id&category_id&search&limit&cursor` → `{"items":[Purchase...],"next_cursor"}`
  - `POST /v1/purchases` body `PurchaseInput` → 201 `Purchase`; validação: cartão existe/não arquivado; categoria existe, `kind == "expense"`, não arquivada; description 1..120; installments_count 1..60; `total_amount_cents >= installments_count`; purchase_date válida. Referências inválidas → 400 `validation_error`.
  - `PATCH /v1/purchases/{id}` body parcial (mesmas regras quando campo presente) → 200; `DELETE /v1/purchases/{id}` → 204.
  - `GET /v1/credit-cards/{id}/invoices` → `{"items":[Invoice...]}` (404 se cartão não existe na casa; `today = finance.Today(s.now())`).

- [ ] **Step 1: Escrever os testes que falham**
- `TestPurchaseInstallmentsAcrossInvoices`: cartão fechamento 10/venc 20; compra `2026-12-11`, total 1000, 3x, categoria Mercado → `GET invoices` com hoje 2026-12-19: faturas `2027-01-10` (total 334, item installment 1/3), `2027-02-10` (333, 2/3), `2027-03-10` (333, 3/3); `due_date` = dia 20 do mesmo mês; `is_closed: false`; `paid_cents: 0`; ciclo corrente `2026-12-10` aparece vazio (total 0) e `is_closed: true`; `used_cents` do cartão = 1000; `available_cents` = limite − 1000.
- `TestPurchaseOnClosingDayAndYearBoundary`: compra no dia 10/12 (fechamento 10, 1x) cai na fatura `2026-12-10`; compra em `2026-12-31` (fechamento 10) cai em `2027-01-10`; fechamento 28 compra `2026-02-28` → fatura `2026-02-28`; compra `2026-03-01` → `2026-03-28`.
- `TestPurchaseValidation`: total 100 com 3 parcelas... válido; `total 2` com 3 parcelas → 400; installments 0/61 → 400; categoria income → 400; categoria/cartão arquivados → 400; cartão de outra casa → 400; descrição vazia → 400.
- `TestPurchaseUpdateAndDeleteRecalculates`: PATCH total/parcelas/data → faturas refletem (soma das faturas = novo total); DELETE compra → faturas com itens somem, cartão `used_cents: 0`.
- `TestPurchaseListFiltersAndPagination`: 3 compras; filtro `credit_card_id`, `category_id`, `from/to`, `search`; `limit=2` + cursor; `GET /v1/purchases/{id}` de outra casa → 404; PATCH/DELETE de outra casa → 404.

- [ ] **Step 2: Rodar e ver falhar**: `go test ./internal/httpapi -run TestPurchase -count=1`. Expected: FAIL.

- [ ] **Step 3: Implementar store e handlers**

`CardInvoices`: carrega cartão; carrega compras do cartão; para cada compra `amounts := finance.Installments(total, n)` e `closings := finance.PurchaseInvoiceClosings(purchaseDate, closingDay, n)`; para `i`: adiciona `InstallmentItem{PurchaseID, Description, Category, InstallmentNumber: i+1, InstallmentsCount: n, AmountCents: amounts[i], PurchaseDate}` em `map[closingDate]`. Soma `card_payments` por `closing_date` → `paid`. Garante o ciclo corrente (`finance.InvoiceClosingDate(today, closingDay)`) no map (mesmo sem itens). `DueDate = finance.InvoiceDueDate(closing, closingDay, dueDay)`; `IsClosed = closing.Before(today)`; ordena `closing_date` asc; `OutstandingCents = max(0, Total-Paid)`; `Items` nunca nil (slice vazio).

- [ ] **Step 4: Rodar e ver passar**: `go test ./... -count=1`. Expected: PASS.

- [ ] **Step 5: Commit**: `git add apps/api && git commit -m "feat(api): card purchases and derived invoices"`

---

### Task 8: Pagamento de fatura do cartão

**Files:**
- Create: `apps/api/internal/store/card_payments.go`, `apps/api/internal/httpapi/card_payments_handlers.go`, `apps/api/internal/httpapi/card_payments_handlers_test.go`
- Modify: `apps/api/internal/httpapi/server.go` (rota `POST /v1/credit-cards/{id}/payments` com `s.idempotent`)

**Interfaces:**
- `store`:
  - `type CardPayment struct { ID, HouseholdID, CreditCardID, BankAccountID uuid.UUID; ClosingDate, PaidOn time.Time; AmountCents int64; CreatedAt time.Time }`
  - `func PayCardInvoice(ctx, pool, householdID, createdBy, cardID uuid.UUID, closingDate time.Time, bankAccountID uuid.UUID, amountCents *int64, paidOn time.Time) (CardPayment, Transaction, error)`
    - tx: `GetCreditCard`; `CardInvoices(..., today=paidOn)`... atenção: fechamento/`is_closed` irrelevante; localizar invoice com `ClosingDate == closingDate`; não achou (ou total 0 e sem pagamentos) → `ErrNotFound`? usar `ErrNotFound` → handler 404 `not_found` "fatura não encontrada"; `outstanding == 0` → `ErrConflict`; `amount = *amountCents` ou `outstanding`; `amount <= 0 || amount > outstanding` → `ErrValidation`-like: retornar `ErrOutOfRange`? Definir em store `ErrInvalidAmount = errors.New("invalid amount")` → handler 400 `validation_error` "valor maior que a fatura em aberto" / "valor deve ser maior que zero". Insere `card_payments` e `transactions` (expense, `category_id NULL`, `card_payment_id`, descrição `Pagamento fatura {card.Name} {closingDate.Format("02/01/2006")}`), retorna ambos.
    - Nota: validação de conta (existe/não arquivada/de outra casa) acontece no handler via `GetBankAccount` antes de chamar o store → 400.
  - `type CardPaymentError`? Não: usar sentinelas `store.ErrInvalidAmount` adicionado em errors.go.
- Rota (`requireHousehold` + `idempotent`):
  - `POST /v1/credit-cards/{id}/payments` body `{closing_date, bank_account_id, amount_cents?, paid_on?}` (`paid_on` default `finance.Today(s.now())`; closing_date/data estrita) → 201 `{"payment": CardPayment, "transaction": Transaction}`; faturas inexistente → 404; já paga → 409; valor inválido → 400; conta inválida/arquivada → 400.

- [ ] **Step 1: Escrever os testes que falham**
- `TestPayInvoicePartialAndFull`: cartão fechamento 10/venc 20, conta com 100000; compra 300 em 1x em 2026-12-11 → fatura `2027-01-10` total 300; pagar 100 com `paid_on 2026-12-20` → 201; fatura: `paid_cents 100`, `outstanding_cents 200`; cartão `used_cents 200`; conta saldo 99900; transação `kind expense`, `category: null`, `card_payment_id` preenchido; pagar restante sem `amount_cents` → usa outstanding 200; fatura `outstanding_cents 0`; cartão `used_cents 0`; conta 99700. `paid_on` default = hoje (via `s.now`).
- `TestPayInvoiceErrors`: pagar fatura inexistente (closing sem compras) → 404 `not_found`; pagar mais que outstanding → 400 `validation_error`; pagar fatura já quitada → 409 `conflict`; amount 0/negativo → 400; `bank_account_id` de outra casa/arquivada → 400; cartão de outra casa → 404; closing_date inválida → 400.
- `TestPayInvoiceIdempotent`: mesma key → replay sem duplicar pagamento nem débito.
- `TestCardInvoicePaymentShowsInInvoices`: após pagamento, `GET invoices` reflete `paid_cents`/`outstanding_cents`.

- [ ] **Step 2: Rodar e ver falhar**: `go test ./internal/httpapi -run TestPayInvoice\|TestCardInvoicePayment -count=1`. Expected: FAIL.

- [ ] **Step 3: Implementar store e handler**

- [ ] **Step 4: Rodar e ver passar**: `go test ./... -count=1`. Expected: PASS.

- [ ] **Step 5: Commit**: `git add apps/api && git commit -m "feat(api): credit card invoice payments"`

---

### Task 9: Entradas futuras (CRUD, receber, cancelar)

**Files:**
- Create: `apps/api/internal/store/future_incomes.go`, `apps/api/internal/httpapi/future_incomes_handlers.go`, `apps/api/internal/httpapi/future_incomes_handlers_test.go`
- Modify: `apps/api/internal/httpapi/server.go` (rotas; `POST .../receive` com `idempotent`)

**Interfaces:**
- `store`:
  - `type FutureIncome struct { ID, HouseholdID uuid.UUID; Description string; AmountCents int64; ExpectedOn time.Time; CategoryID uuid.UUID; Category Category; Recurrence, Status string; ReceivedTransactionID *uuid.UUID; CreatedAt, UpdatedAt time.Time }`
  - `type FutureIncomeInput struct { Description string; AmountCents int64; ExpectedOn time.Time; CategoryID uuid.UUID; Recurrence string }`
  - `type FutureIncomeUpdate struct { Description, AmountCents, ExpectedOn, CategoryID, Recurrence *... }`
  - `func ListFutureIncomes(ctx, pool, householdID uuid.UUID, status string) ([]FutureIncome, error)` (status `""` = todas; `expected|received|cancelled`)
  - `func GetFutureIncome(ctx, pool, householdID, id uuid.UUID) (FutureIncome, error)`
  - `func CreateFutureIncome(ctx, pool, householdID, createdBy uuid.UUID, in FutureIncomeInput) (FutureIncome, error)`
  - `func UpdateFutureIncome(ctx, pool, householdID, id uuid.UUID, up FutureIncomeUpdate) (FutureIncome, error)` — só `status == expected` senão `ErrConflict`
  - `func DeleteFutureIncome(ctx, pool, householdID, id uuid.UUID) error` — `received` → `ErrConflict`; expected/cancelled apaga
  - `func ReceiveFutureIncome(ctx, pool, householdID, createdBy, id, bankAccountID uuid.UUID, occurredOn time.Time, amountCents *int64) (FutureIncome, Transaction, error)` — tx com `SELECT ... FOR UPDATE`; status != expected → `ErrConflict`; amount default = expected amount (`<= 0` → `ErrInvalidAmount`); cria transaction income (categoria/descrição da entrada, `future_income_id`); `once` → status `received`; `monthly` → `expected_on = finance.NextMonthlyAfter(expectedOn, occurredOn)` e status continua `expected`; `received_transaction_id` = tx.id.
  - `func CancelFutureIncome(ctx, pool, householdID, id uuid.UUID) (FutureIncome, error)` — expected → cancelled; senão `ErrConflict`.
- Rotas (`requireHousehold`):
  - `GET /v1/future-incomes?status=expected` → `{"items":[FutureIncome...]}`
  - `POST /v1/future-incomes` body `FutureIncomeInput` → 201; validação: description 1..120; amount > 0; expected_on válida; recurrence `once|monthly`; categoria existe, `kind == "income"`, não arquivada → senão 400.
  - `PATCH /v1/future-incomes/{id}` → 200 (expected apenas; `ErrConflict` → 409); `DELETE /v1/future-incomes/{id}` → 204 (received → 409).
  - `POST /v1/future-incomes/{id}/receive` body `{bank_account_id, occurred_on?, amount_cents?}` (`occurred_on` default hoje) → 200 `{"future_income": FutureIncome, "transaction": Transaction}`; conta inválida/arquivada → 400; valor ≤ 0 → 400; 404 se não existe na casa.
  - `POST /v1/future-incomes/{id}/cancel` body vazio → 200 `FutureIncome`.

- [ ] **Step 1: Escrever os testes que falham**
- `TestFutureIncomeCRUD`: criar `once` e `monthly` → 201 status expected; listar com filtro `status`; PATCH descrição/valor/data (expected) → 200; PATCH em entrada recebida → 409; DELETE expected → 204; categoria expense → 400; `expected_on` inválida → 400; outra casa → 404.
- `TestReceiveFutureIncomeOnce`: conta com saldo 0; entrada 5000 once; receive com conta e `occurred_on` → 200: transaction income 5000 com `future_income_id`, `category` income; saldo da conta +5000; future_income `status: received`, `received_transaction_id` = tx.id; segundo receive → 409 `conflict`; DELETE da recebida → 409; PATCH → 409.
- `TestReceiveFutureIncomeMonthlyAdvances`: `expected_on 2026-12-05`, monthly; receive em `2026-12-10` → `expected_on 2027-01-05`, `status: expected`; segundo receive em `2027-01-06` → `expected_on 2027-02-05`; duas transações vinculadas (histórico); `GET /v1/transactions` mostra ambas.
- `TestReceiveValidationAndOverrides`: `amount_cents` override 4500 → transação 4500; amount 0 → 400; conta arquivada/outra casa → 400; entrada cancelada → receive 409; `occurred_on` default = hoje (fake clock).
- `TestCancelFutureIncome`: expected → 200 cancelled; cancelar de novo/receber cancelada → 409.

- [ ] **Step 2: Rodar e ver falhar**: `go test ./internal/httpapi -run 'TestFutureIncome|TestReceiveFutureIncome|TestReceiveValidation|TestCancelFutureIncome' -count=1`. Expected: FAIL.

- [ ] **Step 3: Implementar store e handlers**

- [ ] **Step 4: Rodar e ver passar**: `go test ./... -count=1`. Expected: PASS.

- [ ] **Step 5: Commit**: `git add apps/api && git commit -m "feat(api): future incomes with receive and cancel flows"`

---

### Task 10: Dívidas declaradas (CRUD, pagamentos, atualizações de saldo)

**Files:**
- Create: `apps/api/internal/store/debts.go`, `apps/api/internal/httpapi/debts_handlers.go`, `apps/api/internal/httpapi/debts_handlers_test.go`
- Modify: `apps/api/internal/httpapi/server.go` (rotas; `payments` e `balance-updates` com `s.idempotent`)

**Interfaces:**
- `store`:
  - `type Debt struct { ID, HouseholdID uuid.UUID; Name, Creditor, Kind string; OutstandingBalanceCents int64; InterestRateMonthlyBps *int; InstallmentAmountCents *int64; InstallmentsRemaining *int; DueDay *int; Status, Notes string; CreatedAt, UpdatedAt time.Time }`
  - `type DebtInput struct { Name, Creditor, Kind string; OutstandingBalanceCents int64; InterestRateMonthlyBps *int; InstallmentAmountCents *int64; InstallmentsRemaining *int; DueDay *int; Notes string }`
  - `type DebtUpdate struct { ... ponteiros para todos os campos editáveis (Name, Creditor, Kind, InterestRateMonthlyBps, InstallmentAmountCents, InstallmentsRemaining, DueDay, Notes) ... }`
  - `type DebtBalanceUpdate struct { ID uuid.UUID; PreviousBalanceCents, NewBalanceCents int64; Note string; CreatedAt time.Time }`
  - `func ListDebts(ctx, pool, householdID uuid.UUID, status string) ([]Debt, error)` (`""`=todas)
  - `func GetDebt(ctx, pool, householdID, id uuid.UUID) (Debt, error)`
  - `func CreateDebt(ctx, pool, householdID uuid.UUID, in DebtInput) (Debt, error)`
  - `func UpdateDebt(ctx, pool, householdID, id uuid.UUID, up DebtUpdate) (Debt, error)` — `settled` → `ErrConflict`
  - `func DeleteDebt(ctx, pool, householdID, id uuid.UUID) error` (balance updates cascade; transactions.debt_id vira NULL)
  - `func GetDebtDetail(ctx, pool, householdID, id uuid.UUID) (Debt, []DebtBalanceUpdate, []Transaction, error)` (payments = transactions com `debt_id = id`, ordenadas `occurred_on DESC, created_at DESC`)
  - `func PayDebt(ctx, pool, householdID, createdBy, debtID, bankAccountID, categoryID uuid.UUID, amount int64, occurredOn time.Time, description string) (Debt, Transaction, error)` — tx: debt `FOR UPDATE`; `settled` → `ErrConflict`; `amount <= 0 || amount > outstanding` → `ErrInvalidAmount`; insere transaction expense (categoria, `debt_id`, descrição default `Pagamento dívida: {name}` se vazia); reduz saldo; 0 → `settled`.
  - `func UpdateDebtBalance(ctx, pool, householdID, debtID uuid.UUID, newBalance int64, note string) (Debt, DebtBalanceUpdate, error)` — tx: debt `FOR UPDATE`; `settled` → `ErrConflict`; `newBalance < 0` → `ErrInvalidAmount`; insere `debt_balance_updates`; atualiza saldo e status (`0` → settled).
- Rotas (`requireHousehold`):
  - `GET /v1/debts?status=active|settled` → `{"items":[Debt...]}`
  - `POST /v1/debts` body `DebtInput` → 201; validação: name 1..80; kind ∈ loan|financing|personal|revolving|other; outstanding ≥ 0; bps ≥ 0; installment_amount > 0; installments_remaining ≥ 0; due_day 1..28; notes ≤ 500.
  - `GET /v1/debts/{id}` → 200 `{"debt": Debt, "balance_updates": [...], "payments": [Transaction...]}`; `PATCH /v1/debts/{id}` → 200 (settled → 409); `DELETE /v1/debts/{id}` → 204.
  - `POST /v1/debts/{id}/payments` body `{bank_account_id, amount_cents, occurred_on?, category_id?, description?}` → 201 `{"debt": Debt, "transaction": Transaction}`; conta inválida/arquivada → 400; `category_id` ausente → buscar categoria expense `lower(name)='dívidas'` da casa (senão 400 "informe category_id"); `category_id` deve ser expense não arquivada (400); 404 dívida; 409 settled; 400 amount inválido/> saldo.
  - `POST /v1/debts/{id}/balance-updates` body `{new_balance_cents, note?}` → 201 `{"debt": Debt, "update": DebtBalanceUpdate}`; `new_balance_cents < 0` → 400; settled → 409; note ≤ 500.

- [ ] **Step 1: Escrever os testes que falham**
- `TestDebtCRUDAndValidation`: criar com todos os campos → 201 `active`; listar `status=active`; PATCH nome/juros/parcela; validações (kind inválido, due_day 29, bps −1, installment 0, name vazio) → 400; outra casa em GET/PATCH/DELETE/pay → 404.
- `TestPayDebtPartialAndSettle`: dívida 10000; conta saldo 0; pagar 4000 sem `category_id` → 201: debt saldo 6000 `active`; transaction expense 4000, categoria "Dívidas", `debt_id`, conta saldo −4000; pagar 6000 → debt saldo 0 `settled`; pagar de novo → 409; `GET /v1/debts/{id}` mostra 2 payments e debt settled; `DELETE /v1/transactions/{paymentTx}` → 409 `conflict`.
- `TestPayDebtErrors`: valor > saldo → 400; valor 0 → 400; conta arquivada/outra casa → 400; `category_id` income → 400; categoria "Dívidas" inexistente (criar casa? arquivar? deletar a categoria antes de usar) → pagar sem category_id → 400 `validation_error`.
- `TestDebtBalanceUpdates`: dívida 10000 → update para 9000 com nota: debt 9000, `update.previous_balance_cents 10000`, `new_balance_cents 9000`; detalhe lista 1 update; update para 0 → `settled`; update em settled → 409; novo saldo negativo → 400.
- `TestDebtDeleteKeepsPaymentTransaction`: dívida paga parcialmente → DELETE dívida 204 → transação de pagamento continua existindo com `debt_id: null`.
- `TestPayDebtIdempotent`: mesma `Idempotency-Key` → replay sem segundo débito.

- [ ] **Step 2: Rodar e ver falhar**: `go test ./internal/httpapi -run 'TestDebt|TestPayDebt' -count=1`. Expected: FAIL.

- [ ] **Step 3: Implementar store e handlers**

- [ ] **Step 4: Rodar e ver passar**: `go test ./... -count=1`. Expected: PASS.

- [ ] **Step 5: Commit**: `git add apps/api && git commit -m "feat(api): declared debts with payments and balance updates"`

---

### Task 11: Movimentos unificados e dashboard

**Files:**
- Create: `apps/api/internal/store/movements.go`, `apps/api/internal/store/dashboard.go`, `apps/api/internal/httpapi/movements_handlers.go`, `apps/api/internal/httpapi/dashboard_handlers.go`, `apps/api/internal/httpapi/movements_handlers_test.go`, `apps/api/internal/httpapi/dashboard_handlers_test.go`
- Modify: `apps/api/internal/httpapi/server.go`

**Interfaces:**
- `store`:
  - `type Movement struct { EntryType string; ID uuid.UUID; Kind, Description string; AmountCents int64; OccurredOn time.Time; Category *Category; BankAccountID *uuid.UUID; BankAccountName string; CreditCardID *uuid.UUID; CreditCardName string; TransferGroupID, CardPaymentID *uuid.UUID; CreatedAt time.Time }`
  - `type MovementFilter struct { From, To *time.Time; Kind string; CategoryID, BankAccountID, CreditCardID *uuid.UUID; Search string; Limit int; Cursor string }`
  - `func ListMovements(ctx, pool, householdID uuid.UUID, f MovementFilter) ([]Movement, string, error)` — `UNION ALL` de transactions e purchases (`entry_type`, colunas comuns; `created_at` de purchases; cursor keyset sobre `(occurred_on, created_at, id)`); filtros aplicados em cada ramo; `kind` filtra purchases só quando `income` (purchases são sempre `expense`); `bank_account_id` zera purchases; `credit_card_id` zera transactions; `next_cursor` com `limit+1`.
  - `type DashboardAccount struct { ID uuid.UUID; Name, Type string; BalanceCents int64 }`
  - `type DashboardCard struct { ID uuid.UUID; Name string; LimitCents, UsedCents, AvailableCents int64; CurrentInvoice Invoice }`
  - `type MonthSummary struct { From, To time.Time; IncomeCents, ExpenseCents, NetCents int64 }`
  - `type Dashboard struct { Month string; BalanceTotalCents int64; Accounts []DashboardAccount; CardsUsedTotalCents int64; Cards []DashboardCard; DebtsActiveTotalCents int64; MonthSummary MonthSummary; RecentMovements []Movement }`
  - `func GetDashboard(ctx, pool, householdID uuid.UUID, monthFirst, monthLast, today time.Time) (Dashboard, error)` — contas ativas; cartões ativos (usados + fatura do ciclo corrente = `CardInvoices` localizada em `InvoiceClosingDate(today, closingDay)`); dívidas ativas; resumo do mês por Contract Decisions; `RecentMovements` = `ListMovements` com `Limit: 10` (sem filtros); slices nunca nil.
- Rotas (`requireHousehold`):
  - `GET /v1/movements?from&to&kind&category_id&bank_account_id&credit_card_id&search&limit&cursor` → `{"items":[Movement...],"next_cursor":string|null}`
  - `GET /v1/dashboard?month=YYYY-MM` (default mês corrente de SP; `month` inválido → 400 `validation_error`) → 200 `Dashboard`.

- [ ] **Step 1: Escrever os testes que falham**
- `TestMovementsUnionFiltersAndPagination`: conta A (inicial 0); receita 1000 (cat Salário) `2026-12-01`; despesa 500 (cat Mercado) `2026-12-02`; transferência A→B 300 `2026-12-03`; compra no cartão 900 em 3x `2026-12-04`; `GET /v1/movements` → 5 itens ordenados por data desc (compra, 2 linhas de transferência, despesa, receita) com `entry_type`, `bank_account`/`credit_card` preenchidos corretamente (`purchase.occurred_on == purchase_date`, `kind expense`); filtro `kind=income` → 2 (receita + lado destino da transferência); `credit_card_id` → só a compra; `bank_account_id` → só transações; `category_id` da categoria Mercado → só a despesa; `search` case-insensitive → casa descrição; `limit=2` → 2 páginas seguintes cobrem os 5 sem repetir; `from/to` filtra por data.
- `TestDashboard`: mês `2026-12` com `s.now` fixo em `2026-12-19`; conta A inicial 10000, conta B inicial 0; receita 5000 (Salário) em `2026-12-05`; despesa 2000 (Mercado) em `2026-12-06`; transferência A→B 1000 em `2026-12-07` (não entra no resumo); compra cartão 3000 (1x) em `2026-12-08` (entra como despesa 3000 no mês); cartão fechamento 10/venc 20 (fatura corrente = `2026-12-10`, total 3000); pagar 1000 da fatura `2027-01-10`? (a compra de 12-08 está na fatura `2026-12-10`; pagar 1000 dessa fatura) → não muda resumo do mês; dívida 5000 criada, pagar 1500 (categoria Dívidas) em `2026-12-10` → despesa do mês inclui 1500; entrada futura "Bônus" 2000 once recebida em `2026-12-11` (categoria Outros ganhos) → receita inclui 2000. Esperado: `month_summary.income_cents = 7000`, `expense_cents = 2000+3000+1500 = 6500`, `net_cents = 500`; `balance_total_cents` = saldo A + B = (10000+5000−2000−1000+?…conferir pela implementação: A: 10000+5000−2000−1000(pag fatura)−1500 = 10500; B: +1000 = 1000 → total 11500); `cards_used_total_cents = 2000` (3000−1000); `cards[0].current_invoice.closing_date = 2026-12-10` com total 3000/paid 1000/outstanding 2000; `debts_active_total_cents = 3500`; `recent_movements` ≤ 10 e primeiro item é o mais recente; `month=2026-11` → resumo zerado; `month=invalido` → 400; cartão arquivado só se used 0 etc. (não testar aqui).
- `TestDashboardComposesWithoutData`: casa nova sem dados → 200 com totais zero, slices vazias (não nil), resumo zerado, `month` default = `2026-12` (fake clock).
- `TestMovementsAndDashboardRequireHousehold`: usuário sem casa → 403.

- [ ] **Step 2: Rodar e ver falhar**: `go test ./internal/httpapi -run 'TestMovements|TestDashboard' -count=1`. Expected: FAIL.

- [ ] **Step 3: Implementar store e handlers**

`month=YYYY-MM` via `finance.ParseMonth`; `today := finance.Today(s.now())`. `GetDashboard` chama `ListBankAccounts(includeArchived=false)` (já traz saldo), `ListCreditCards(false)`, `CardInvoices` por cartão, query de dívidas ativas (`COALESCE(SUM(outstanding_balance_cents),0)`), queries de resumo do mês, e `ListMovements` com `Limit: 10`.

- [ ] **Step 4: Rodar e ver passar**: `go test ./... -count=1 -race`. Expected: PASS.

- [ ] **Step 5: Commit**: `git add apps/api && git commit -m "feat(api): unified movements feed and dashboard summary"`

---

### Task 12: Contrato OpenAPI, tipos TS e documentação da API

**Files:**
- Modify: `apps/api/openapi.yaml` (todos os paths/schemas das Tasks 2–11), `apps/web/src/lib/api-types.ts` (regerado), `README.md` (tabela de rotas da Fase 2)

**Interfaces:**
- OpenAPI 3.1: schemas `Category`, `BankAccount`, `CreditCard`, `Purchase`, `Transaction`, `InstallmentItem`, `Invoice`, `CardPayment`, `FutureIncome`, `Debt`, `DebtBalanceUpdate`, `Movement`, `Dashboard`, `DashboardAccount`, `DashboardCard`, `MonthSummary`, `TransactionInput`, `TransactionUpdate`, `TransferRequest`, `TransferResponse`, `CategoryInput`, `CategoryUpdate`, `AccountInput`, `AccountUpdate`, `CardInput`, `CardUpdate`, `PurchaseInput`, `PurchaseUpdate`, `CardPaymentInput`, `CardPaymentResponse`, `FutureIncomeInput`, `FutureIncomeUpdate`, `ReceiveFutureIncomeInput`, `ReceiveFutureIncomeResponse`, `DebtInput`, `DebtUpdate`, `DebtPaymentInput`, `DebtPaymentResponse`, `DebtBalanceUpdateInput`, `DebtBalanceUpdateResponse`, `DebtDetailResponse`, `IdempotencyKeyHeader` (parâmetro header em POSTs financeiros) — nomes e campos exatamente como nas Interfaces das tasks.
- Verificação: `cd apps/web && pnpm gen:api && pnpm typecheck && pnpm build`; `git diff --exit-code src/lib/api-types.ts` limpo após commit.

- [ ] **Step 1: Atualizar `openapi.yaml`** com todos os paths e schemas (incluindo envelopes `{"items": [...]}` e `next_cursor`, e códigos de erro por endpoint).
- [ ] **Step 2: Regerar tipos e validar**

```bash
cd apps/web && pnpm gen:api && pnpm typecheck && pnpm lint && pnpm build
```
Expected: PASS; `api-types.ts` atualizado com os novos schemas.

- [ ] **Step 3: Atualizar README** (tabela "API" ganha as rotas da Fase 2 e uma linha sobre `Idempotency-Key`).
- [ ] **Step 4: Rodar a suíte inteira e commit**

```bash
cd apps/api && TEST_DATABASE_URL='postgres://financas:financas@localhost:55432/financas?sslmode=disable' go test ./... -count=1 && go vet ./... && gofmt -l .
cd ../.. && git add apps/api/openapi.yaml apps/web/src/lib/api-types.ts README.md && git commit -m "docs(api): openapi contract and TS types for phase 2 finance core"
```

## Critério de saída da Fase 2A

- `go test ./... -race` verde (unitários de `finance` + integração de todos os endpoints), `golangci-lint` 0 issues, `gofmt` limpo.
- `openapi.yaml` cobre todas as rotas novas e `pnpm gen:api` reproduz `api-types.ts` sem diff.
- Todos os itens do Review Focus cobertos por teste.
- Próximo plano: 2B — UI (shell mobile com navegação inferior, Início, Movimentos, ＋, Mais e páginas de gestão).
