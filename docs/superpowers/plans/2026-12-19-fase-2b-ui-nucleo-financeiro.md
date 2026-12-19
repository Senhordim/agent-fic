# Fase 2B — UI do Núcleo Financeiro (PWA mobile-first) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Entregar a UI mobile-first do núcleo financeiro consumindo a API da Fase 2A: shell com navegação inferior (Início, Movimentos, ＋, Assistente, Mais), dashboard, movimentos com filtros, registro rápido (despesa, receita, compra no cartão, transferência, entrada futura, dívida) e gestão de contas, categorias, cartões/faturas, entradas futuras, dívidas e casa.

**Architecture:** App Router com route group `(app)` protegido por layout server-side (`serverApi('/v1/me')`, redireciona 401→`/entrar`, sem casa→`/onboarding`). Mutations em client components via `browserApi` → `router.refresh()`. Páginas de lista/detalhe buscam no server (`serverApi`). Selects nativos estilizados (mobile-first), `Sheet` (shadcn/Base UI) para formulários e bottom sheets, `AlertDialog` para confirmações. Sem estado global além do contexto do FAB.

**Tech Stack:** React 19, Next.js 16 (App Router), TypeScript strict, Tailwind 4, shadcn/ui (Base UI), lucide-react, Playwright.

**Spec:** `docs/superpowers/specs/2026-12-18-financas-domesticas-design.md` (§10, §13). **Contrato:** `apps/api/openapi.yaml` + `apps/web/src/lib/api-types.ts`.

## Global Constraints

- pt-BR, BRL (`Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" })`), datas civis `YYYY-MM-DD` exibidas `dd/mm/aaaa` ou `dd de mmm` (usar helpers em `src/lib/format.ts`).
- Viewport mobile 390×844; alvos de toque ≥ 44px (`h-11`); bottom nav fixa com 5 slots (Início, Movimentos, FAB ＋, Assistente, Mais); conteúdo em `max-w-md mx-auto` com `pb-24` para não cobrir a navegação.
- Erros de API exibidos em pt-BR inline (`ApiError.message`; fallback "Não foi possível conectar. Tente novamente."); botão desabilitado durante envio; após sucesso fechar sheet + `router.refresh()`.
- Rotas em `(app)`: `/inicio`, `/movimentos`, `/agente`, `/mais`, `/mais/casa`, `/mais/contas`, `/mais/categorias`, `/mais/cartoes`, `/mais/cartoes/[id]`, `/mais/entradas-futuras`, `/mais/dividas`, `/mais/dividas/[id]`.
- Nenhuma escrita otimista; sempre recarregar dados do servidor após mutação. Nunca renderizar HTML de dados; apenas texto.
- Testes: Playwright (`./scripts/e2e.sh [arquivo]`), viewport 390×844, Chrome local via `channel: "chrome"`. Novos testes usam helpers de `e2e/helpers.ts` (`seedUser` via API + `createAccount`, etc.).
- `pnpm typecheck`, `pnpm lint`, `pnpm build` e `make ci` devem passar; `gen:api` sem diff.
- Aviso de acessibilidade: labels associados (`htmlFor`/`id`), `aria-live="polite"` em erros, botões com `aria-label` quando só ícone.

## Contract Decisions (UI)

- Shell header: `<p>Olá, {userName}</p>` + `<p>{householdName}</p>` (mantém os e2e de auth: "Olá, Ana" e "Casa Teste"). O FAB central abre o `QuickAddSheet` (menu de 6 ações); item selecionado abre o formulário no mesmo sheet com botão "Voltar".
- `/` continua redirecionando: 401→`/entrar`, sem casa→`/onboarding`, senão `/inicio`. `/inicio` passa a ser o dashboard; a página da casa (membros/convite/sair) migra para `/mais/casa`.
- Helpers em `src/lib/format.ts`: `formatBRL(cents: number): string`; `formatDateBR(iso: string): string` (`dd/mm/aaaa`); `formatDateShort(iso: string): string` (ex.: `18 dez`); `parseBRLToCents(input: string): number | null` (aceita `1.234,56`, `1234,56`, `1234.56`, `1234`; rejeita vazio/letras; retorna centavos inteiros). `src/lib/select.ts(x)` não é necessário: usar `<select>` nativo estilizado (`h-11 w-full rounded-lg border border-input bg-background px-3 text-sm`).
- Início: cards "Saldo total", "Faturas em aberto" (`cards_used_total_cents`), "Dívidas ativas" (`debts_active_total_cents`); lista de contas com saldo; resumo do mês (receitas/despesas/sobra); cartões (usado/limite + `current_invoice` fechamento/vencimento/valor); últimos movimentos (`recent_movements`, link "Ver todos" → `/movimentos`). Estados vazios com link para a tela de cadastro correspondente. Sem cards de saúde/alertas/projeção (Fase 3).
- Movimentos: cliente busca `GET /v1/movements` com filtros (padrão mês corrente: `from` = 1º dia, `to` = último dia do mês de hoje em SP); tabs Tudo/Receitas/Despesas (`kind`); selects de categoria, conta e cartão; busca por texto (submit); lista agrupada por dia; item `purchase` mostra "Cartão {credit_card_name}" e badge de parcelas não é necessário; detalhe em bottom sheet com "Excluir" (confirma com AlertDialog) para `transaction` (manual ou transferência/grupo) e `purchase`; `transaction` vinculada (`card_payment_id`/`future_income_id`/`debt_id` não nulos) não mostra Excluir. "Carregar mais" usa `next_cursor` (acumula itens).
- Quick-add: campos e chamadas — Despesa/Receita: valor, data (default hoje), descrição, categoria (filtrada por kind), conta → `POST /v1/transactions`; Compra no cartão: cartão, descrição, valor total, parcelas (1..60), data, categoria expense → `POST /v1/purchases`; Transferência: origem, destino, valor, data, descrição opcional → `POST /v1/transfers`; Entrada futura: descrição, valor, data prevista, categoria income, recorrência → `POST /v1/future-incomes`; Dívida: nome, credor, tipo, saldo devedor, juros mensal % (opcional → bps = round(pct*100)), parcela (opcional), parcelas restantes (opcional), dia vencimento (opcional), notas → `POST /v1/debts`. Filtra categorias/contas ativas (`include_archived` não setado). Se não houver conta/cartão/categoria necessária, mostra aviso com link para `/mais/...`.
- Contas: lista com saldo e total; criar/editar em sheet (nome, instituição, tipo, saldo inicial, arquivar/desarquivar). Categorias: agrupadas por tipo com bolinha de cor; criar/editar (nome, tipo imutável após criar, cor de paleta fixa de 8 opções, ícone textual opcional); arquivar; excluir (mostra erro 409 "categoria em uso").
- Cartões: lista com usado/limite e barra (`Progress` ou div); criar/editar/arquivar; detalhe mostra resumo (limite, usado, disponível), faturas em ordem com itens (parcela `${n}/${total}`, descrição, categoria, valor, data) e status (Paga / Parcial / Em aberto·fechada / Em aberto / Futura), botão "Pagar fatura" para faturas com `outstanding_cents > 0` (dialog: conta, valor default = outstanding, data default hoje) → `POST /v1/credit-cards/{id}/payments`.
- Entradas futuras: status padrão Previstas; criar/editar/arquivar? (sem arquivar; excluir) /cancelar/receber (dialog: conta, data default hoje, valor default = amount) → `POST .../receive`; mostrar badge de recorrência ("Mensal"/"Única").
- Dívidas: lista ativas (com saldo, parcela, juros) + seção quitadas; criar/editar em sheet; detalhe com saldo, dados, "Registrar pagamento" (dialog: conta, valor, data, categoria opcional default Dívidas) → `POST .../payments`, "Atualizar saldo devedor" (dialog: novo saldo, observação) → `POST .../balance-updates`, histórico mesclado (pagamentos e atualizações ordenados por data/created_at desc), excluir dívida.
- e2e: helpers em `e2e/helpers.ts` com `apiRegister(page, {email,name})` (via `page.request.post('/api/v1/auth/register')` + onboarding via API `/v1/households`), `apiCreateAccount`, `apiCategoryId(page, name, kind)`, `apiCreateCard`, etc. Cada spec usa e-mails únicos `Date.now()` + sufixo.

## Review Focus

1. Sessão expirada (cookie inválido) em qualquer rota `(app)` → redireciona para `/entrar` (não mostra erro 500) — layout `(app)` + Task 13.
2. Usuário sem casa acessando `/inicio` ou `/mais/*` → redireciona `/onboarding`; com casa acessando `/onboarding` → `/inicio` — Tasks 13.
3. Valores em centavos exibidos corretamente (`R$ 1.234,56`, negativos como `-R$ ...` ou `R$ -...`) e `parseBRLToCents` sem erro de ponto flutuante (ex.: `0,29` → 29; `1.234,56` → 123456) — Task 14/15.
4. Movimentos: filtros e "Carregar mais" não duplicam itens; excluir transferência remove as duas linhas; itens vinculados não exibem "Excluir" — Task 16.
5. Formulários: validação de valor vazio/inválido mostra erro sem chamar a API; após sucesso fecha o sheet e a lista/dashboard reflete a mudança; duplicidade de nome (conta/cartão/categoria) mostra 409 em pt-BR — Tasks 15, 17, 18, 19.
6. Pagar fatura/registrar pagamento com valor > saldo mostra erro 400 em pt-BR e não altera a tela — Tasks 18, 19.

---

### Task 13: Shell `(app)`, navegação inferior, `/mais`, `/mais/casa`, `/agente` e e2e ajustados

**Files:** Create `apps/web/src/app/(app)/layout.tsx`, `(app)/inicio/page.tsx` (placeholder), `(app)/agente/page.tsx`, `(app)/movimentos/page.tsx` (placeholder), `(app)/mais/page.tsx`, `(app)/mais/casa/page.tsx`, placeholders `(app)/mais/{contas,categorias,cartoes,entradas-futuras,dividas}/page.tsx`, `src/components/shell/app-shell.tsx`, `src/components/shell/quick-add-sheet.tsx` (stub null até Task 15), `e2e/helpers.ts`, `e2e/nav.spec.ts`; Delete `src/app/inicio/page.tsx`; Modify `e2e/auth.spec.ts` (se necessário), `e2e/household.spec.ts` (rotas de casa → `/mais/casa`).

**Interfaces:** `AppShell({ userName, householdName, children })` client com header, `<main className="flex-1 pb-24">`, nav fixa com 5 slots (links `/inicio`, `/movimentos`, `/agente`, `/mais` + botão `aria-label="Adicionar"`); estado `quickAddOpen`. `/mais` hub com links (Casa, Contas bancárias, Cartões de crédito, Entradas futuras, Dívidas, Categorias). `/mais/casa` contém o conteúdo da antiga `/inicio` (h2 nome da casa, MembersCard, InviteCard p/ owner, LogoutButton, `data-testid="my-role"`). Add shadcn `sheet` (`pnpm dlx shadcn@latest add sheet`).

- [ ] **Step 1:** e2e novo `nav.spec.ts`: `seedUser` (registro+household via API) → `/inicio` mostra "Olá, Ana" e nome da casa no header e os 5 slots da nav; clicar "Mais" → `/mais` com links; clicar "Casa" → `/mais/casa` mostra `my-role` = "Dono(a)"; clicar nav "Movimentos" → `/movimentos`; clicar "Assistente" → `/agente`. Atualizar `household.spec.ts`: após criar/aceitar casa continua indo para `/inicio`, e as asserções de casa (heading, my-role, membros, convite, remover, redirecionamento pós-remoção) passam a navegar para `/mais/casa`; `auth.spec.ts` inalterado deve continuar passando pelo header. Rodar `./scripts/e2e.sh nav` e ver falhar.
- [ ] **Step 2:** Implementar layout `(app)`, `AppShell`, páginas acima, mover household UI para `/mais/casa`; `src/app/(app)/inicio/page.tsx` placeholder ("Em breve" — Task 14 substitui) com `export const dynamic = "force-dynamic"`.
- [ ] **Step 3:** `pnpm typecheck && pnpm lint && ./scripts/e2e.sh` → verde (auth 4 + household 3 + nav 1). Commit: `feat(web): app shell with bottom nav, /mais hub and household page move`.

---

### Task 14: Início (dashboard)

**Files:** Create `apps/web/src/lib/format.ts`, `src/components/movements/movement-row.tsx`, `src/app/(app)/inicio/page.tsx` (substituir placeholder), `e2e/dashboard.spec.ts`; Modify `src/lib/types.ts` (aliases de `Dashboard`, `Movement`, etc.).

**Interfaces:**
- `format.ts`: `formatBRL(cents: number): string`; `formatDateBR(iso: string): string`; `formatDateShort(iso: string): string`; `parseBRLToCents(input: string): number | null`.
- `MovementRow({ movement })`: ícone/cor pela categoria (primeira letra ou `CategoryIcon` simples), descrição, subtítulo (categoria · conta ou "Cartão X"), valor colorido (income verde `+ R$ ...`, expense vermelho `- R$ ...`), usado em Início e Movimentos.
- `(app)/inicio/page.tsx`: server component `serverApi<Dashboard>("/v1/dashboard")`; cards de totais (Saldo total, Faturas em aberto, Dívidas ativas); seção Contas (nome + saldo; vazio → link `/mais/contas`); Resumo do mês (Receitas, Despesas, Sobra); Cartões (nome, usado/limite, barra, `current_invoice`: "Fecha dd/mm · vence dd/mm · R$ x"); Últimos movimentos (até 10 `MovementRow`, link "Ver todos" → `/movimentos`; vazio → texto).
- `e2e/dashboard.spec.ts`: seed via API (conta inicial 100000; receita 50000 Salário; despesa 12345 Mercado); `goto /inicio` → visível "R$ 1.376,55" (saldo), "12345" formatação `/123,45/`, "R$ 500,00"; texto "Mercado".

- [ ] **Step 1:** escrever `dashboard.spec.ts` e ver falhar.
- [ ] **Step 2:** implementar `format.ts`, `MovementRow`, página; rodar `./scripts/e2e.sh dashboard` → verde; `pnpm typecheck && pnpm lint`.
- [ ] **Step 3:** commit `feat(web): dashboard home with balances and month summary`.

---

### Task 15: Quick-add (＋) com os 6 formulários

**Files:** Create `apps/web/src/components/quick-add/quick-add-sheet.tsx` (substituir stub), `quick-add-forms.tsx`; Modify `src/components/shell/app-shell.tsx` (passar open/onOpenChange); `e2e/quickadd.spec.ts`; add shadcn `textarea` se necessário (não obrigatório).

**Interfaces:**
- `QuickAddSheet({ open, onOpenChange })`: Sheet bottom; menu com 6 botões (Despesa, Receita, Compra no cartão, Transferência, Entrada futura, Dívida); selecionar mostra o formulário correspondente + "Voltar"; ao abrir um formulário busca via `browserApi` as listas necessárias (categorias, contas, cartões) e mostra selects nativos; erro inline `aria-live`; sucesso → `onOpenChange(false)` + `router.refresh()`.
- `parseBRLToCents` para todos os valores; campos de data default = hoje em SP (`new Date()` local do browser; para testes usar data fixa preenchida).
- `e2e/quickadd.spec.ts`: seed user+house+account via API; abrir FAB, "Despesa", preencher valor "45,90", descrição "Padaria", categoria "Mercado", conta seed, data "2026-12-18" → salvar → sheet fecha; `goto /inicio` (ou já refresh) mostra `Padaria` e saldo `-45,90`; abrir FAB → "Receita" sem valor → erro de validação visível e sheet não fecha.

- [ ] **Step 1:** escrever e2e e ver falhar. **Step 2:** implementar; `./scripts/e2e.sh quickadd` verde; typecheck/lint. **Step 3:** commit `feat(web): quick-add sheet with transaction, purchase, transfer, future income and debt forms`.

---

### Task 16: Movimentos

**Files:** Create `apps/web/src/app/(app)/movimentos/page.tsx` (server: carrega categorias, contas, cartões + `initialMonthRange`), `src/components/movements/movements-view.tsx` (client), `src/components/movements/movement-detail-sheet.tsx`, `e2e/movements.spec.ts`.

**Interfaces:** `MovementsView` com tabs Tudo/Receitas/Despesas, filtros (`from`/`to` date inputs default mês corrente, categoria, conta, cartão, busca), fetch `browserApi<{items: Movement[], next_cursor: string|null}>("/v1/movements?...")`, agrupamento por dia (`formatDateShort` + rótulo capitalizado), `MovementRow` clicável → `MovementDetailSheet` (campos + "Excluir" para transação manual/transferência e purchase; DELETE `/v1/transactions/{id}` ou `/v1/purchases/{id}` com AlertDialog; oculto para vinculados), botão "Carregar mais" enquanto `next_cursor` (acrescenta itens).

- [ ] **Step 1:** e2e: seed conta + despesa "Mercado" 2500 (cat Mercado) + receita "Salário" 10000 + compra cartão "Notebook" 9000; `/movimentos` mostra os três; tab Despesas remove "Salário"; busca "note" mostra só "Notebook"; excluir "Mercado" (abrir sheet, Excluir, confirmar) remove o item; ver falhar.
- [ ] **Step 2:** implementar; `./scripts/e2e.sh movements` verde. **Step 3:** commit `feat(web): movements page with filters, pagination and delete`.

---

### Task 17: Mais — Contas bancárias e Categorias

**Files:** Create `apps/web/src/components/accounts/account-form-sheet.tsx`, `src/components/accounts/accounts-view.tsx`, `src/app/(app)/mais/contas/page.tsx`, `src/components/categories/categories-view.tsx`, `src/components/categories/category-form-sheet.tsx`, `src/app/(app)/mais/categorias/page.tsx`, `e2e/accounts.spec.ts`; Modify `(app)/mais/page.tsx` (links ativos).

**Interfaces:** Contas: lista com saldo, botão "Nova conta" → sheet (nome, instituição, tipo select nativo, saldo inicial via `parseBRLToCents` pode ser negativo) POST/PATCH; item "Editar" → mesmo sheet pré-preenchido + toggle "Arquivar/Desarquivar" via PATCH `{archived}`; lista inclui arquivadas em seção separada (busca `include_archived=true`). Categorias: agrupadas por kind; "Nova categoria" → sheet (nome, tipo, cor de paleta, ícone opcional); editar nome/cor/ícone; botão "Arquivar/Desarquivar"; "Excluir" → DELETE (se 409 mostra mensagem).

- [ ] **Step 1:** e2e: criar conta via UI (nome "Carteira", tipo cash, inicial "100,00") → aparece com "R$ 100,00"; editar nome → atualiza; criar categoria "Pets" expense → aparece; arquivar "Pets" → some da lista ativa; ver falhar.
- [ ] **Step 2:** implementar; `./scripts/e2e.sh accounts` verde. **Step 3:** commit `feat(web): bank accounts and categories management pages`.

---

### Task 18: Mais — Cartões de crédito (lista, detalhe, faturas, pagamento)

**Files:** Create `apps/web/src/components/cards/card-form-sheet.tsx`, `src/components/cards/create-card-button.tsx`, `src/app/(app)/mais/cartoes/page.tsx`, `src/app/(app)/mais/cartoes/[id]/page.tsx`, `src/components/cards/card-detail-view.tsx` (client, inclui dialog pagar fatura + editar/arquivar), `e2e/cards.spec.ts`.

**Interfaces:** Lista: cards com usado/limite, barra e link para detalhe; botão "Novo cartão" → sheet (nome, emissor, limite, fechamento 1..28, vencimento 1..28, conta de pagamento opcional) POST; detalhe server: card + invoices via `serverApi`; `CardDetailView` client recebe card/invoices/accounts e renderiza: resumo (limite/usado/disponível), botão "Editar" (sheet PATCH incl. arquivar), faturas (status: `paid_cents >= total_cents && total_cents > 0` → "Paga"; `paid_cents > 0` → "Parcial"; `is_closed` → "Fechada"; senão "Aberta" ou "Futura" se `closing_date > today`—simplificar: Paga / Parcial / Em aberto), itens, botão "Pagar fatura" quando `outstanding_cents > 0` → sheet/dialog com select conta, valor default `outstanding_cents/100` formatado, data default hoje → POST payment → `router.refresh()`; erro 400 (ex.: valor maior) exibido inline.

- [ ] **Step 1:** e2e: seed user+house+account(initial 100000)+card (fechamento 10/venc 20/limite 500000)+compra 300,00 1x em 2026-12-11 via API; UI: `/mais/cartoes` mostra "Cartão" e "R$ 300,00"; abrir detalhe; "Pagar fatura" com valor default "300,00" → confirmar; fatura fica Paga e "usado" 0,00; `/mais/contas` mostra saldo 700,00; criar cartão via UI "Novo" → aparece. Ver falhar.
- [ ] **Step 2:** implementar; `./scripts/e2e.sh cards` verde. **Step 3:** commit `feat(web): credit cards list, detail with invoices and invoice payment`.

---

### Task 19: Mais — Entradas futuras e Dívidas

**Files:** Create `src/app/(app)/mais/entradas-futuras/page.tsx`, `src/components/future-incomes/future-incomes-view.tsx` (+ form/receive sheets), `src/app/(app)/mais/dividas/page.tsx`, `src/app/(app)/mais/dividas/[id]/page.tsx`, `src/components/debts/debts-view.tsx`, `src/components/debts/debt-detail-view.tsx`, `e2e/future-incomes.spec.ts`, `e2e/debts.spec.ts`.

**Interfaces:** Entradas futuras: tabs Previstas/Recebidas/Canceladas/Todas (client fetch `GET /v1/future-incomes?status=`), card por item (descrição, valor, `expected_on`, categoria, recorrência), ações: "Receber" (sheet: conta, data default hoje, valor default = amount → POST receive), "Cancelar" (confirm → POST cancel), "Editar" (sheet PATCH) e "Excluir" (DELETE) para previstas; "Nova entrada" → sheet POST (descrição, valor, data prevista, categoria income, recorrência). Dívidas: lista ativas (nome, credor, saldo, parcela, juros %/mês) + seção quitadas; "Nova dívida" → sheet POST; detalhe `/mais/dividas/[id]`: resumo, botões "Registrar pagamento" (sheet: conta, valor, data, categoria opcional) e "Atualizar saldo devedor" (sheet: novo saldo, observação), histórico (pagamentos + atualizações), "Editar" e "Excluir".

- [ ] **Step 1:** e2e entradas futuras: seed conta; criar entrada "Bônus" 200,00 once data 2026-12-20 via UI; receber (data default) → aba Previstas vazia, aba Recebidas mostra "Bônus", `/inicio` saldo +200,00; ver falhar. e2e dívidas: criar dívida "Empréstimo" 1000,00 via UI; no detalhe registrar pagamento 400,00 → saldo 600,00 e transação em Movimentos; atualizar saldo para 500,00 → histórico 1 atualização; pagar 500,00 → status quitada; ver falhar.
- [ ] **Step 2:** implementar; `./scripts/e2e.sh future-incomes debts` verde. **Step 3:** commit `feat(web): future incomes and debts management pages`.

---

### Task 20: E2E do fluxo completo da Fase 2 + documentação

**Files:** Create `apps/web/e2e/phase2-flow.spec.ts`; Modify `README.md` (Fase 2 concluída, rotas de UI, roadmap).

**Steps:**
- [ ] **Step 1:** `phase2-flow.spec.ts` (viewport mobile): registrar via UI → criar casa → criar conta "Nubank" (saldo inicial 1000,00) via `/mais/contas` → registrar receita "Salário" 1000,00 via FAB → registrar compra no cartão "Notebook" 300,00 em 3x (criar cartão antes em `/mais/cartoes`) → conferir `/inicio` (saldo 2000,00; fatura em aberto 300,00; resumo do mês) → `/movimentos` mostra os três → pagar fatura no detalhe do cartão → `/mais/entradas-futuras` criar "Freela" 500,00 e receber → `/mais/dividas` criar "Empréstimo" 1000,00 e pagar 400,00 → conferir `/inicio` final.
- [ ] **Step 2:** Rodar suíte completa local: `make ci && ./scripts/e2e.sh`; corrigir o que falhar; commit `test(web): phase 2 end-to-end mobile flow`; atualizar README (status Fase 2, rotas, roadmap: Fase 3 próxima) e commitar `docs: update README for phase 2`.

## Critério de saída da Fase 2B

- `make ci` e `./scripts/e2e.sh` verdes localmente; CI e deploy verdes na `main`.
- Fluxo mobile completo: cadastro → casa → contas/categorias → lançamentos/transferências/compra parcelada → faturas e pagamento → entradas futuras → dívidas → dashboard e movimentos.
- Próximo plano: Fase 3 — inteligência determinística (score, fluxo de caixa, simulação de quitação, alertas).
