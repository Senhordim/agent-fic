"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { CalendarDays, ChevronLeft, ChevronRight, List, X } from "lucide-react";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Button } from "@/components/ui/button";
import { ApiError, browserApi } from "@/lib/api";
import { todayISO } from "@/lib/format";
import { dayGroupLabel } from "@/lib/movement-display";
import { Money } from "@/components/ui/money";
import { EmptyState } from "@/components/ui/empty-state";
import { ErrorState } from "@/components/ui/error-state";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";
import type { BankAccount, Category, CreditCard, Movement } from "@/lib/types";
import { MovementRow } from "@/components/movements/movement-row";
import { MovementDetailSheet } from "@/components/movements/movement-detail-sheet";
import { NativeSelect } from "@/components/quick-add/quick-add-forms";
import { PageHeader } from "@/components/shell/page-header";

type Tab = "all" | "income" | "expense";
type MovementSummary = { income_cents: number; expense_cents: number; net_cents: number };

const MONTHS_SHORT = ["jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"];

function buildQuery(p: {
  from: string;
  to: string;
  kind: string;
  categoryId: string;
  accountId: string;
  cardId: string;
  search: string;
  cursor: string | null;
}): string {
  const q = new URLSearchParams();
  if (p.from) q.set("from", p.from);
  if (p.to) q.set("to", p.to);
  if (p.kind) q.set("kind", p.kind);
  if (p.categoryId) q.set("category_id", p.categoryId);
  if (p.accountId) q.set("bank_account_id", p.accountId);
  if (p.cardId) q.set("credit_card_id", p.cardId);
  if (p.search) q.set("search", p.search);
  q.set("limit", "50");
  if (p.cursor) q.set("cursor", p.cursor);
  return q.toString();
}

function monthLabel(from: string): string {
  const [y, m] = from.split("-").map(Number);
  if (!y || !m) return "";
  return `${MONTHS_SHORT[m - 1] ?? m}/${y}`;
}

function monthBounds(year: number, month: number): { from: string; to: string } {
  const last = new Date(Date.UTC(year, month, 0)).getUTCDate();
  const mm = String(month).padStart(2, "0");
  return { from: `${year}-${mm}-01`, to: `${year}-${mm}-${String(last).padStart(2, "0")}` };
}

function shiftMonth(from: string, delta: number): { from: string; to: string } {
  const [y, m] = from.split("-").map(Number);
  const d = new Date(Date.UTC(y, (m ?? 1) - 1 + delta, 1));
  return monthBounds(d.getUTCFullYear(), d.getUTCMonth() + 1);
}

function isFullMonth(from: string, to: string): boolean {
  const [y, m] = from.split("-").map(Number);
  if (!y || !m) return false;
  const bounds = monthBounds(y, m);
  return bounds.from === from && bounds.to === to;
}

function movementKey(m: Movement): string {
  return `${m.entry_type}:${m.id}`;
}

export function isUncategorizedMovement(m: Movement): boolean {
  if (
    m.classification === "transfer" ||
    m.card_payment_id ||
    m.debt_id ||
    m.future_income_id
  ) {
    return false;
  }
  const name = m.category?.name?.trim().toLowerCase() ?? "";
  return m.category === null || name === "outros" || name === "outros ganhos";
}

export function MovementsView({
  categories,
  accounts,
  cards,
  initialFrom,
  initialTo,
}: {
  categories: Category[];
  accounts: BankAccount[];
  cards: CreditCard[];
  initialFrom: string;
  initialTo: string;
}) {
  const [tab, setTab] = useState<Tab>("all");
  const [from, setFrom] = useState(initialFrom);
  const [to, setTo] = useState(initialTo);
  const [customOpen, setCustomOpen] = useState(false);
  const [categoryId, setCategoryId] = useState("");
  const [accountId, setAccountId] = useState("");
  const [cardId, setCardId] = useState("");
  const [searchInput, setSearchInput] = useState("");
  const searchRef = useRef<HTMLInputElement>(null);
  const [search, setSearch] = useState("");
  const [data, setData] = useState<{
    key: string;
    items: Movement[];
    nextCursor: string | null;
    summary: MovementSummary;
  } | null>(null);
  const [errorState, setErrorState] = useState<{ key: string; message: string } | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [selected, setSelected] = useState<Movement | null>(null);
  const [retryNonce, setRetryNonce] = useState(0);
  const [editingKey, setEditingKey] = useState<string | null>(null);
  const [selectedIds, setSelectedIds] = useState<Set<string>>(() => new Set());
  const [bulkCategoryId, setBulkCategoryId] = useState("");
  const [bulkBusy, setBulkBusy] = useState(false);

  useEffect(() => {
    const timer = window.setTimeout(() => setSearch(searchInput.trim()), 300);
    return () => window.clearTimeout(timer);
  }, [searchInput]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "/" || event.metaKey || event.ctrlKey || event.altKey) return;
      const target = event.target as HTMLElement | null;
      if (
        target &&
        (target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA" ||
          target.tagName === "SELECT" ||
          target.isContentEditable)
      ) {
        return;
      }
      event.preventDefault();
      searchRef.current?.focus();
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);

  const queryKey = [tab, from, to, categoryId, accountId, cardId, search, retryNonce].join("|");
  const error = errorState?.key === queryKey ? errorState.message : null;
  const loading = data?.key !== queryKey && error === null;
  const items = useMemo(
    () => (data?.key === queryKey ? data.items : []),
    [data, queryKey],
  );
  const nextCursor = data?.key === queryKey ? data.nextCursor : null;
  const summary =
    data?.key === queryKey
      ? data.summary
      : { income_cents: 0, expense_cents: 0, net_cents: 0 };

  useEffect(() => {
    let alive = true;
    const key = queryKey;
    const qs = buildQuery({
      from,
      to,
      kind: tab === "all" ? "" : tab,
      categoryId,
      accountId,
      cardId,
      search,
      cursor: null,
    });
    browserApi<{ items: Movement[]; next_cursor: string | null; summary: MovementSummary }>(
      `/v1/movements?${qs}`,
    )
      .then((res) => {
        if (alive) {
          setData({
            key,
            items: res.items,
            nextCursor: res.next_cursor,
            summary: res.summary ?? { income_cents: 0, expense_cents: 0, net_cents: 0 },
          });
        }
      })
      .catch((err) => {
        if (alive) {
          setErrorState({
            key,
            message:
              err instanceof ApiError ? err.message : "Não foi possível carregar os movimentos.",
          });
        }
      });
    return () => {
      alive = false;
    };
  }, [queryKey, tab, from, to, categoryId, accountId, cardId, search, retryNonce]);

  async function loadMore() {
    if (!nextCursor || loadingMore) return;
    setLoadingMore(true);
    try {
      const qs = buildQuery({
        from,
        to,
        kind: tab === "all" ? "" : tab,
        categoryId,
        accountId,
        cardId,
        search,
        cursor: nextCursor,
      });
      const res = await browserApi<{
        items: Movement[];
        next_cursor: string | null;
        summary?: MovementSummary;
      }>(`/v1/movements?${qs}`);
      setData((prev) => {
        if (!prev || prev.key !== queryKey) return prev;
        const seen = new Set(prev.items.map((m) => movementKey(m)));
        return {
          key: prev.key,
          items: [
            ...prev.items,
            ...res.items.filter((m) => !seen.has(movementKey(m))),
          ],
          nextCursor: res.next_cursor,
          summary: prev.summary,
        };
      });
    } catch (err) {
      setErrorState({
        key: queryKey,
        message:
          err instanceof ApiError ? err.message : "Não foi possível carregar mais movimentos.",
      });
    } finally {
      setLoadingMore(false);
    }
  }

  function onDeleted(m: Movement) {
    setData((prev) =>
      prev && prev.key === queryKey
        ? {
            ...prev,
            items: prev.items.filter((it) => {
              if (m.transfer_group_id && it.transfer_group_id === m.transfer_group_id) {
                return false;
              }
              return !(it.entry_type === m.entry_type && it.id === m.id);
            }),
          }
        : prev,
    );
    setSelected(null);
  }

  function moveMonth(delta: number) {
    const bounds = shiftMonth(from, delta);
    setFrom(bounds.from);
    setTo(bounds.to);
  }

  function toggleSelected(key: string) {
    setSelectedIds((prev) => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });
  }

  async function saveCategory(m: Movement, newCategoryId: string) {
    const base =
      m.entry_type === "purchase"
        ? `/v1/purchases/${m.id}`
        : `/v1/transactions/${m.id}`;
    try {
      await browserApi(base, {
        method: "PATCH",
        body: JSON.stringify({ category_id: newCategoryId }),
      });
      setEditingKey(null);
      setRetryNonce((n) => n + 1);
    } catch {
      // toast já exibido por browserApi
    }
  }

  const selectedMovements = useMemo(
    () => items.filter((m) => selectedIds.has(movementKey(m))),
    [items, selectedIds],
  );
  const selectedKinds = useMemo(
    () => new Set(selectedMovements.map((m) => m.kind)),
    [selectedMovements],
  );
  const bulkKind = selectedKinds.size === 1 ? [...selectedKinds][0] : null;
  const bulkCategories = bulkKind ? categories.filter((c) => c.kind === bulkKind) : [];

  async function applyBulkCategory() {
    if (!bulkCategoryId || !bulkKind || selectedMovements.length === 0) return;
    setBulkBusy(true);
    let saved = 0;
    for (const m of selectedMovements) {
      const base =
        m.entry_type === "purchase" ? `/v1/purchases/${m.id}` : `/v1/transactions/${m.id}`;
      try {
        await browserApi(base, {
          method: "PATCH",
          body: JSON.stringify({ category_id: bulkCategoryId }),
        });
        saved++;
      } catch {
        // segue para os próximos; toast de erro já exibido
      }
    }
    setBulkBusy(false);
    setSelectedIds(new Set());
    setBulkCategoryId("");
    if (saved > 0) setRetryNonce((n) => n + 1);
  }

  const groups: { date: string; items: Movement[] }[] = [];
  for (const m of items) {
    const last = groups[groups.length - 1];
    if (last && last.date === m.occurred_on) last.items.push(m);
    else groups.push({ date: m.occurred_on, items: [m] });
  }

  const tabs: { value: Tab; label: string }[] = [
    { value: "all", label: "Tudo" },
    { value: "income", label: "Receitas" },
    { value: "expense", label: "Despesas" },
  ];

  const activeCategory = categories.find((c) => c.id === categoryId);
  const activeAccount = accounts.find((a) => a.id === accountId);
  const activeCard = cards.find((c) => c.id === cardId);
  const customPeriod = !isFullMonth(from, to);
  const chips: { key: string; label: string; clear: () => void }[] = [];
  if (tab !== "all") {
    chips.push({
      key: "kind",
      label: tab === "income" ? "Receitas" : "Despesas",
      clear: () => setTab("all"),
    });
  }
  if (customPeriod) {
    chips.push({
      key: "period",
      label: `Período ${from.slice(8, 10)}/${from.slice(5, 7)}–${to.slice(8, 10)}/${to.slice(5, 7)}`,
      clear: () => {
        const today = todayISO();
        const [y, m] = today.split("-").map(Number);
        const bounds = monthBounds(y, m);
        setFrom(bounds.from);
        setTo(bounds.to);
      },
    });
  }
  if (activeCategory) {
    chips.push({
      key: "category",
      label: activeCategory.name,
      clear: () => setCategoryId(""),
    });
  }
  if (activeAccount) {
    chips.push({
      key: "account",
      label: activeAccount.name,
      clear: () => setAccountId(""),
    });
  }
  if (activeCard) {
    chips.push({
      key: "card",
      label: activeCard.name,
      clear: () => setCardId(""),
    });
  }
  if (search) {
    chips.push({
      key: "search",
      label: `Busca: “${search}”`,
      clear: () => {
        setSearchInput("");
        setSearch("");
      },
    });
  }

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <PageHeader
        eyebrow="Lançamentos"
        title="Movimentos"
        description="Receitas, despesas e compras de cartão em um só lugar."
      />

      <div className="grid min-w-0 gap-4 lg:grid-cols-[340px_minmax(0,1fr)] lg:items-start">
        <div
          className="min-w-0 space-y-3 rounded-lg border bg-card p-3 shadow-card lg:sticky lg:top-4 dark:shadow-none"
          data-testid="movements-filters"
        >
          <div className="grid grid-cols-3 gap-1 rounded-lg bg-muted p-1">
            {tabs.map((t) => (
              <button
                key={t.value}
                type="button"
                aria-pressed={tab === t.value}
                onClick={() => setTab(t.value)}
                className={cn(
                  "h-11 rounded-md text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background",
                  tab === t.value ? "bg-background shadow-sm" : "text-muted-foreground",
                )}
              >
                {t.label}
              </button>
            ))}
          </div>

          <div className="space-y-1.5">
            <div className="flex items-center gap-1">
              <Button
                variant="ghost"
                size="icon"
                className="size-11 shrink-0"
                onClick={() => moveMonth(-1)}
                aria-label="Mês anterior"
              >
                <ChevronLeft className="size-4" aria-hidden="true" />
              </Button>
              <button
                type="button"
                onClick={() => setCustomOpen((v) => !v)}
                aria-expanded={customOpen}
                aria-label={`Selecionar mês (${monthLabel(from)}). Personalizado`}
                className="inline-flex h-11 min-w-0 flex-1 items-center justify-center gap-2 rounded-md border border-border bg-background px-3 text-sm font-semibold capitalize focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
              >
                <CalendarDays className="size-4 text-muted-foreground" aria-hidden="true" />
                {monthLabel(from)}
              </button>
              <Button
                variant="ghost"
                size="icon"
                className="size-11 shrink-0"
                onClick={() => moveMonth(1)}
                aria-label="Próximo mês"
              >
                <ChevronRight className="size-4" aria-hidden="true" />
              </Button>
            </div>
            {customOpen && (
              <div className="space-y-2 rounded-lg border bg-popover p-3 shadow-card">
                <p className="text-xs font-semibold">Personalizado</p>
                <div className="grid grid-cols-2 gap-2">
                  <div>
                    <Label htmlFor="mv-from" className="text-xs text-muted-foreground">
                      De
                    </Label>
                    <Input
                      id="mv-from"
                      type="date"
                      className="h-11"
                      value={from}
                      onChange={(e) => setFrom(e.target.value)}
                    />
                  </div>
                  <div>
                    <Label htmlFor="mv-to" className="text-xs text-muted-foreground">
                      Até
                    </Label>
                    <Input
                      id="mv-to"
                      type="date"
                      className="h-11"
                      value={to}
                      onChange={(e) => setTo(e.target.value)}
                    />
                  </div>
                </div>
                <Button
                  variant="secondary"
                  className="h-11 w-full"
                  onClick={() => setCustomOpen(false)}
                >
                  Aplicar período
                </Button>
              </div>
            )}
          </div>

          <div>
            <Label htmlFor="mv-search" className="sr-only">
              Buscar
            </Label>
            <Input
              ref={searchRef}
              id="mv-search"
              placeholder="Buscar descrição... (/)"
              className="h-11"
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
            />
          </div>

          <div className="grid grid-cols-3 gap-2">
            <div className="min-w-0">
              <Label htmlFor="mv-category" className="text-xs text-muted-foreground">
                Categoria
              </Label>
              <NativeSelect id="mv-category" value={categoryId} onChange={setCategoryId}>
                <option value="">Todas</option>
                {categories.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </NativeSelect>
            </div>
            <div className="min-w-0">
              <Label htmlFor="mv-account" className="text-xs text-muted-foreground">
                Conta
              </Label>
              <NativeSelect id="mv-account" value={accountId} onChange={setAccountId}>
                <option value="">Todas</option>
                {accounts.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.name}
                  </option>
                ))}
              </NativeSelect>
            </div>
            <div className="min-w-0">
              <Label htmlFor="mv-card" className="text-xs text-muted-foreground">
                Cartão
              </Label>
              <NativeSelect id="mv-card" value={cardId} onChange={setCardId}>
                <option value="">Todos</option>
                {cards.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </NativeSelect>
            </div>
          </div>
        </div>

        <div className="min-w-0 space-y-3" data-testid="movements-list">
          <div className="grid min-w-0 grid-cols-3 gap-2 rounded-lg border bg-card p-3 shadow-card dark:shadow-none">
            <div className="min-w-0">
              <p className="text-xs text-muted-foreground">Receitas</p>
              {loading ? (
                <Skeleton className="mt-1 h-5 w-24" />
              ) : (
                <Money
                  value={summary.income_cents}
                  tone="positive"
                  className="block break-words text-sm font-semibold"
                />
              )}
            </div>
            <div className="min-w-0">
              <p className="text-xs text-muted-foreground">Despesas</p>
              {loading ? (
                <Skeleton className="mt-1 h-5 w-24" />
              ) : (
                <Money
                  value={summary.expense_cents}
                  tone="negative"
                  className="block break-words text-sm font-semibold"
                />
              )}
            </div>
            <div className="min-w-0">
              <p className="text-xs text-muted-foreground">Saldo</p>
              {loading ? (
                <Skeleton className="mt-1 h-5 w-24" />
              ) : (
                <Money
                  value={summary.net_cents}
                  tone="auto"
                  className="block break-words text-sm font-semibold"
                />
              )}
            </div>
          </div>

          {chips.length > 0 && (
            <div className="flex flex-wrap gap-2" aria-label="Filtros ativos">
              {chips.map((chip) => (
                <button
                  key={chip.key}
                  type="button"
                  onClick={chip.clear}
                  aria-label={`Remover filtro ${chip.label}`}
                  className="inline-flex min-h-11 items-center gap-1 rounded-full border border-border bg-card px-3 text-xs font-medium text-foreground hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
                >
                  {chip.label}
                  <X className="size-3.5" aria-hidden="true" />
                </button>
              ))}
            </div>
          )}

          {selectedIds.size > 0 && (
            <div className="flex min-w-0 flex-wrap items-center gap-2 rounded-lg border border-brand-soft bg-card p-3 shadow-card dark:shadow-none">
              <span className="pr-1 text-xs font-semibold">
                {selectedIds.size} selecionado{selectedIds.size === 1 ? "" : "s"}
              </span>
              <select
                aria-label="Categoria para os selecionados"
                value={bulkCategoryId}
                onChange={(e) => setBulkCategoryId(e.target.value)}
                disabled={!bulkKind}
                className="h-11 min-w-0 flex-1 rounded-md border border-input bg-muted px-3 text-base outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-60 md:text-sm dark:bg-card"
              >
                <option value="">
                  {bulkKind ? "Escolher categoria" : "Selecione lançamentos do mesmo tipo"}
                </option>
                {bulkCategories.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
              <Button
                variant="outline"
                className="h-11"
                onClick={applyBulkCategory}
                disabled={!bulkKind || !bulkCategoryId || bulkBusy}
              >
                {bulkBusy ? "Aplicando..." : "Aplicar categoria"}
              </Button>
              <Button
                variant="ghost"
                className="h-11"
                onClick={() => setSelectedIds(new Set())}
              >
                Limpar
              </Button>
            </div>
          )}

          {error && <ErrorState message={error} onRetry={() => setRetryNonce((n) => n + 1)} />}

          {loading ? (
            <div className="space-y-2" aria-busy="true" aria-label="Carregando movimentos">
              <Skeleton className="h-4 w-24" />
              {[0, 1, 2, 3].map((i) => (
                <div key={i} className="flex items-center gap-3 rounded-lg border bg-card p-4">
                  <Skeleton className="size-10 rounded-full" />
                  <div className="flex-1 space-y-2">
                    <Skeleton className="h-4 w-2/3" />
                    <Skeleton className="h-3 w-1/2" />
                  </div>
                  <Skeleton className="h-4 w-20" />
                </div>
              ))}
            </div>
          ) : items.length === 0 ? (
            <EmptyState
              icon={List}
              title="Nenhum movimento encontrado"
              description="Ajuste os filtros ou registre um novo lançamento para ver seus movimentos aqui."
            />
          ) : (
            <div className="space-y-2">
              {groups.map((g) => (
                <section key={g.date}>
                  <h2 className="px-1 pb-1 text-xs font-semibold text-muted-foreground capitalize">
                    {dayGroupLabel(g.date)}
                  </h2>
                  <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
                    {g.items.map((m) => {
                      const key = movementKey(m);
                      const uncategorized = isUncategorizedMovement(m);
                      return (
                        <li key={key} className="min-w-0">
                          <MovementRow
                            movement={m}
                            onClick={() => setSelected(m)}
                            selected={selectedIds.has(key)}
                            onToggleSelect={() => toggleSelected(key)}
                            onEditCategory={
                              uncategorized && editingKey !== key
                                ? () => setEditingKey(key)
                                : undefined
                            }
                          />
                          {editingKey === key && (
                            <div className="flex min-w-0 flex-wrap items-center gap-2 border-t bg-muted/40 px-4 py-3">
                              <label
                                htmlFor={`inline-cat-${key}`}
                                className="text-xs font-medium"
                              >
                                Categoria para este movimento
                              </label>
                              <select
                                id={`inline-cat-${key}`}
                                aria-label="Categoria para este movimento"
                                defaultValue=""
                                onChange={(e) => {
                                  if (e.target.value) void saveCategory(m, e.target.value);
                                }}
                                className="h-11 min-w-0 flex-1 rounded-md border border-input bg-card px-3 text-base outline-none focus-visible:ring-2 focus-visible:ring-ring md:text-sm"
                              >
                                <option value="">Selecione uma categoria</option>
                                {categories
                                  .filter((c) => c.kind === m.kind)
                                  .map((c) => (
                                    <option key={c.id} value={c.id}>
                                      {c.name}
                                    </option>
                                  ))}
                              </select>
                              <Button
                                variant="ghost"
                                className="h-11"
                                onClick={() => setEditingKey(null)}
                              >
                                Cancelar
                              </Button>
                            </div>
                          )}
                        </li>
                      );
                    })}
                  </ul>
                </section>
              ))}
              {nextCursor && (
                <Button
                  variant="outline"
                  className="h-11 w-full"
                  onClick={loadMore}
                  disabled={loadingMore}
                >
                  {loadingMore ? "Carregando..." : "Carregar mais"}
                </Button>
              )}
            </div>
          )}
        </div>
      </div>

      <MovementDetailSheet
        movement={selected}
        onClose={() => setSelected(null)}
        onDeleted={onDeleted}
      />
    </div>
  );
}
