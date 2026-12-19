"use client";

import { useEffect, useState, type FormEvent } from "react";
import { List } from "lucide-react";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Button } from "@/components/ui/button";
import { ApiError, browserApi } from "@/lib/api";
import { dayGroupLabel } from "@/lib/movement-display";
import { cn } from "@/lib/utils";
import { EmptyState } from "@/components/ui/empty-state";
import { ErrorState } from "@/components/ui/error-state";
import { Skeleton } from "@/components/ui/skeleton";
import type { BankAccount, Category, CreditCard, Movement } from "@/lib/types";
import { MovementRow } from "@/components/movements/movement-row";
import { MovementDetailSheet } from "@/components/movements/movement-detail-sheet";
import { NativeSelect } from "@/components/quick-add/quick-add-forms";

import { PageHeader } from "@/components/shell/page-header";
type Tab = "all" | "income" | "expense";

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
  const [categoryId, setCategoryId] = useState("");
  const [accountId, setAccountId] = useState("");
  const [cardId, setCardId] = useState("");
  const [searchInput, setSearchInput] = useState("");
  const [search, setSearch] = useState("");
  const [data, setData] = useState<{
    key: string;
    items: Movement[];
    nextCursor: string | null;
  } | null>(null);
  const [errorState, setErrorState] = useState<{ key: string; message: string } | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [selected, setSelected] = useState<Movement | null>(null);
  const [retryNonce, setRetryNonce] = useState(0);

  const queryKey = [tab, from, to, categoryId, accountId, cardId, search, retryNonce].join("|");
  const error = errorState?.key === queryKey ? errorState.message : null;
  const loading = data?.key !== queryKey && error === null;
  const items = data?.key === queryKey ? data.items : [];
  const nextCursor = data?.key === queryKey ? data.nextCursor : null;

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
    browserApi<{ items: Movement[]; next_cursor: string | null }>(`/v1/movements?${qs}`)
      .then((res) => {
        if (alive) setData({ key, items: res.items, nextCursor: res.next_cursor });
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
      const res = await browserApi<{ items: Movement[]; next_cursor: string | null }>(
        `/v1/movements?${qs}`,
      );
      setData((prev) => {
        if (!prev || prev.key !== queryKey) return prev;
        const seen = new Set(prev.items.map((m) => `${m.entry_type}:${m.id}`));
        return {
          key: prev.key,
          items: [
            ...prev.items,
            ...res.items.filter((m) => !seen.has(`${m.entry_type}:${m.id}`)),
          ],
          nextCursor: res.next_cursor,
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

  function onSearchSubmit(e: FormEvent) {
    e.preventDefault();
    setSearch(searchInput.trim());
  }

  function onDeleted(m: Movement) {
    // Remove o item localmente; numa transferência, remove também a linha irmã do grupo.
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

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <PageHeader eyebrow="Lançamentos" title="Movimentos" description="Receitas, despesas e compras de cartão em um só lugar." />

      <div className="grid gap-4 lg:grid-cols-[340px_minmax(0,1fr)] lg:items-start">
        <div className="space-y-2 rounded-lg border bg-card shadow-card dark:shadow-none p-3 lg:sticky lg:top-4" data-testid="movements-filters">
        <div className="grid grid-cols-3 gap-1 rounded-lg bg-muted p-1">
          {tabs.map((t) => (
            <button
              key={t.value}
              type="button"
              aria-pressed={tab === t.value}
              onClick={() => setTab(t.value)}
              className={cn(
                "h-9 rounded-md text-sm font-medium transition-colors",
                tab === t.value ? "bg-background shadow-sm" : "text-muted-foreground",
              )}
            >
              {t.label}
            </button>
          ))}
        </div>

        <form onSubmit={onSearchSubmit} className="flex gap-2">
          <div className="flex-1">
            <Label htmlFor="mv-search" className="sr-only">
              Buscar
            </Label>
            <Input
              id="mv-search"
              placeholder="Buscar descrição..."
              className="h-10"
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
            />
          </div>
          <Button type="submit" variant="outline" className="h-11 shrink-0">
            Buscar
          </Button>
        </form>

        <div className="grid grid-cols-2 gap-2">
          <div>
            <Label htmlFor="mv-from" className="text-[11px] text-muted-foreground">
              De
            </Label>
            <Input id="mv-from" type="date" className="h-10" value={from} onChange={(e) => setFrom(e.target.value)} />
          </div>
          <div>
            <Label htmlFor="mv-to" className="text-[11px] text-muted-foreground">
              Até
            </Label>
            <Input id="mv-to" type="date" className="h-10" value={to} onChange={(e) => setTo(e.target.value)} />
          </div>
        </div>

        <div className="grid grid-cols-3 gap-2">
          <div>
            <Label htmlFor="mv-category" className="text-[11px] text-muted-foreground">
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
          <div>
            <Label htmlFor="mv-account" className="text-[11px] text-muted-foreground">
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
          <div>
            <Label htmlFor="mv-card" className="text-[11px] text-muted-foreground">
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

        <div className="space-y-3" data-testid="movements-list">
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
              <h2 className="px-1 pb-1 text-xs font-semibold capitalize text-muted-foreground">
                {dayGroupLabel(g.date)}
              </h2>
              <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
                {g.items.map((m) => (
                  <li key={`${m.entry_type}-${m.id}`}>
                    <MovementRow movement={m} onClick={() => setSelected(m)} />
                  </li>
                ))}
              </ul>
            </section>
          ))}
          {nextCursor && (
            <Button variant="outline" className="h-11 w-full" onClick={loadMore} disabled={loadingMore}>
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
