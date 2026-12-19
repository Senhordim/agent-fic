"use client";

import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { CalendarClock, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { ApiError, browserApi } from "@/lib/api";
import { centsToInput, formatDateBR, parseBRLToCents, todayISO } from "@/lib/format";
import type { BankAccount, Category, FutureIncome } from "@/lib/types";
import { FutureIncomeFormSheet } from "@/components/future-incomes/future-income-form-sheet";
import { Field, FormFooter, NativeSelect } from "@/components/quick-add/quick-add-forms";

import { PageHeader } from "@/components/shell/page-header";
import { EmptyState } from "@/components/ui/empty-state";
import { Money } from "@/components/ui/money";
type Tab = "expected" | "received" | "cancelled" | "all";

const tabs: { value: Tab; label: string }[] = [
  { value: "expected", label: "Previstas" },
  { value: "received", label: "Recebidas" },
  { value: "cancelled", label: "Canceladas" },
  { value: "all", label: "Todas" },
];

function ReceiveSheet({
  item,
  accounts,
  onClose,
}: {
  item: FutureIncome;
  accounts: BankAccount[];
  onClose: () => void;
}) {
  const router = useRouter();
  const [accountId, setAccountId] = useState(accounts[0]?.id ?? "");
  const [amount, setAmount] = useState(centsToInput(item.amount_cents));
  const [date, setDate] = useState(todayISO());
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const cents = parseBRLToCents(amount);
    if (cents === null || cents <= 0) {
      setError("Informe um valor válido maior que zero.");
      return;
    }
    if (!accountId) {
      setError("Selecione uma conta.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await browserApi(`/v1/future-incomes/${item.id}/receive`, {
        method: "POST",
        body: JSON.stringify({ bank_account_id: accountId, occurred_on: date, amount_cents: cents }),
      });
      onClose();
      router.refresh();
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.",
      );
      setLoading(false);
    }
  }

  return (
    <Sheet open onOpenChange={(o) => !o && onClose()}>
      <SheetContent
        side="bottom"
        className="mx-auto max-h-[92dvh] w-full max-w-md gap-3 overflow-y-auto rounded-t-2xl px-4 pb-6"
      >
        <SheetHeader className="gap-1 text-left">
          <SheetTitle className="text-base">Receber “{item.description}”</SheetTitle>
          <SheetDescription className="text-xs">
            Prevista para {formatDateBR(item.expected_on)}
          </SheetDescription>
        </SheetHeader>
        {accounts.length === 0 ? (
          <p className="rounded-lg border border-dashed p-3 text-sm text-muted-foreground">
            Cadastre uma conta bancária antes de receber. Vá em Mais › Contas bancárias.
          </p>
        ) : (
          <form onSubmit={onSubmit} className="space-y-3">
            <Field label="Conta" htmlFor="rec-account">
              <NativeSelect id="rec-account" value={accountId} onChange={setAccountId}>
                {accounts.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.name}
                  </option>
                ))}
              </NativeSelect>
            </Field>
            <Field label="Valor" htmlFor="rec-amount">
              <Input id="rec-amount" inputMode="decimal" className="h-11" value={amount} onChange={(e) => setAmount(e.target.value)} />
            </Field>
            <Field label="Data do recebimento" htmlFor="rec-date">
              <Input id="rec-date" type="date" className="h-11" value={date} onChange={(e) => setDate(e.target.value)} />
            </Field>
            <FormFooter error={error} loading={loading} label="Confirmar recebimento" loadingLabel="Recebendo..." />
          </form>
        )}
      </SheetContent>
    </Sheet>
  );
}

export function FutureIncomesView({
  items,
  categories,
  accounts,
}: {
  items: FutureIncome[];
  categories: Category[];
  accounts: BankAccount[];
}) {
  const router = useRouter();
  const [tab, setTab] = useState<Tab>("expected");
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<FutureIncome | null>(null);
  const [receiving, setReceiving] = useState<FutureIncome | null>(null);
  const [cancelling, setCancelling] = useState<FutureIncome | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [actionLoading, setActionLoading] = useState(false);

  const filtered = tab === "all" ? items : items.filter((i) => i.status === tab);

  function openNew() {
    setEditing(null);
    setFormOpen(true);
  }
  function openEdit(i: FutureIncome) {
    setEditing(i);
    setFormOpen(true);
  }

  async function confirmCancel() {
    if (!cancelling) return;
    setActionLoading(true);
    setActionError(null);
    try {
      await browserApi(`/v1/future-incomes/${cancelling.id}/cancel`, { method: "POST" });
      setCancelling(null);
      router.refresh();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.",
      );
      setCancelling(null);
    } finally {
      setActionLoading(false);
    }
  }

  const statusBadge: Record<string, { label: string; cls: string }> = {
    expected: { label: "Prevista", cls: "bg-accent text-accent-foreground" },
    received: { label: "Recebida", cls: "bg-brand-soft text-brand-text" },
    cancelled: { label: "Cancelada", cls: "bg-muted text-muted-foreground" },
  };

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <PageHeader
        eyebrow="Planejamento"
        title="Entradas futuras"
        description="Receitas previstas para os próximos dias e meses."
        actions={
          <Button className="h-11" onClick={openNew}>
            <Plus className="size-4" aria-hidden="true" /> Nova entrada futura
          </Button>
        }
      />

      <div className="grid grid-cols-4 gap-1 rounded-lg bg-muted p-1">
        {tabs.map((t) => (
          <button
            key={t.value}
            type="button"
            aria-pressed={tab === t.value}
            onClick={() => setTab(t.value)}
            className={
              tab === t.value
                ? "h-9 rounded-md bg-background text-xs font-medium shadow-sm"
                : "h-9 rounded-md text-xs font-medium text-muted-foreground"
            }
          >
            {t.label}
          </button>
        ))}
      </div>

      {actionError && (
        <p aria-live="polite" className="text-sm text-destructive">
          {actionError}
        </p>
      )}

      {filtered.length === 0 ? (
        <EmptyState
          icon={CalendarClock}
          title="Nenhuma entrada futura por aqui."
          description="Cadastre receitas previstas para planejar os próximos meses."
        />
      ) : (
        <ul className="space-y-2">
          {filtered.map((i) => {
            const badge = statusBadge[i.status] ?? statusBadge.expected;
            return (
              <li key={i.id} className="space-y-3 rounded-lg border bg-card shadow-card dark:shadow-none p-4">
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <p className="truncate text-sm font-medium">{i.description}</p>
                    <p className="text-xs text-muted-foreground">
                      {formatDateBR(i.expected_on)} · {i.category.name} ·{" "}
                      {i.recurrence === "monthly" ? "Mensal" : "Única"}
                    </p>
                  </div>
                  <div className="shrink-0 text-right">
                    <Money value={i.amount_cents} tone="positive" className="text-sm font-semibold" />
                    <span
                      aria-label={`Status: ${badge.label}`}
                      className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${badge.cls}`}
                    >
                      {badge.label}
                    </span>
                  </div>
                </div>
                {i.status === "expected" && (
                  <div className="grid grid-cols-3 gap-2">
                    <Button className="h-11" onClick={() => setReceiving(i)}>
                      Receber
                    </Button>
                    <Button variant="outline" className="h-11" onClick={() => openEdit(i)}>
                      Editar
                    </Button>
                    <Button variant="outline" className="h-11" onClick={() => setCancelling(i)}>
                      Cancelar
                    </Button>
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      )}

      {formOpen && (
        <FutureIncomeFormSheet
          key={editing?.id ?? "new"}
          open={formOpen}
          onOpenChange={setFormOpen}
          item={editing}
          categories={categories}
        />
      )}
      {receiving && (
        <ReceiveSheet
          key={receiving.id}
          item={receiving}
          accounts={accounts}
          onClose={() => setReceiving(null)}
        />
      )}
      <AlertDialog open={cancelling !== null} onOpenChange={(o) => !o && setCancelling(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Cancelar entrada futura?</AlertDialogTitle>
            <AlertDialogDescription>
              “{cancelling?.description}” deixa de ser prevista e não gera lançamento.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Voltar</AlertDialogCancel>
            <AlertDialogAction onClick={confirmCancel} disabled={actionLoading}>
              Confirmar cancelamento
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
