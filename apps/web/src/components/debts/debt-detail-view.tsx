"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ChevronLeft } from "lucide-react";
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
import { PageHeader } from "@/components/shell/page-header";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { ApiError, browserApi } from "@/lib/api";
import { centsToInput, formatBRL, formatDateBR, parseBRLToCents, todayISO } from "@/lib/format";
import type { BankAccount, DebtDetailResponse } from "@/lib/types";
import { DebtFormSheet } from "@/components/debts/debt-form-sheet";
import { debtKindLabels, formatRate } from "@/components/debts/debts-view";
import { Field, FormFooter, NativeSelect } from "@/components/quick-add/quick-add-forms";

function PayDebtSheet({
  debtId,
  accounts,
  onClose,
}: {
  debtId: string;
  accounts: BankAccount[];
  onClose: () => void;
}) {
  const router = useRouter();
  const [accountId, setAccountId] = useState(accounts[0]?.id ?? "");
  const [amount, setAmount] = useState("");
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
      await browserApi(`/v1/debts/${debtId}/payments`, {
        method: "POST",
        body: JSON.stringify({ bank_account_id: accountId, amount_cents: cents, occurred_on: date }),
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
          <SheetTitle className="text-base">Registrar pagamento</SheetTitle>
          <SheetDescription className="text-xs">
            Gera uma despesa na conta escolhida (categoria Dívidas por padrão).
          </SheetDescription>
        </SheetHeader>
        {accounts.length === 0 ? (
          <p className="rounded-lg border border-dashed p-3 text-sm text-muted-foreground">
            Cadastre uma conta bancária antes de pagar. Vá em Mais › Contas bancárias.
          </p>
        ) : (
          <form onSubmit={onSubmit} className="space-y-3">
            <Field label="Conta" htmlFor="dp-account">
              <NativeSelect id="dp-account" value={accountId} onChange={setAccountId}>
                {accounts.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.name}
                  </option>
                ))}
              </NativeSelect>
            </Field>
            <Field label="Valor" htmlFor="dp-amount">
              <Input id="dp-amount" inputMode="decimal" placeholder="0,00" className="h-11" value={amount} onChange={(e) => setAmount(e.target.value)} />
            </Field>
            <Field label="Data do pagamento" htmlFor="dp-date">
              <Input id="dp-date" type="date" className="h-11" value={date} onChange={(e) => setDate(e.target.value)} />
            </Field>
            <FormFooter error={error} loading={loading} label="Confirmar pagamento" loadingLabel="Pagando..." />
          </form>
        )}
      </SheetContent>
    </Sheet>
  );
}

function BalanceSheet({
  debtId,
  currentBalance,
  onClose,
}: {
  debtId: string;
  currentBalance: number;
  onClose: () => void;
}) {
  const router = useRouter();
  const [balance, setBalance] = useState(centsToInput(currentBalance));
  const [note, setNote] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const cents = parseBRLToCents(balance);
    if (cents === null || cents < 0) {
      setError("Informe um saldo válido (>= 0).");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await browserApi(`/v1/debts/${debtId}/balance-updates`, {
        method: "POST",
        body: JSON.stringify({ new_balance_cents: cents, note: note.trim() }),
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
          <SheetTitle className="text-base">Atualizar saldo devedor</SheetTitle>
          <SheetDescription className="text-xs">
            Informe o saldo devedor atual; o histórico fica registrado.
          </SheetDescription>
        </SheetHeader>
        <form onSubmit={onSubmit} className="space-y-3">
          <Field label="Novo saldo devedor" htmlFor="bu-balance">
            <Input id="bu-balance" inputMode="decimal" className="h-11" value={balance} onChange={(e) => setBalance(e.target.value)} />
          </Field>
          <Field label="Observação (opcional)" htmlFor="bu-note">
            <Input id="bu-note" maxLength={500} className="h-11" value={note} onChange={(e) => setNote(e.target.value)} />
          </Field>
          <FormFooter error={error} loading={loading} label="Salvar saldo" loadingLabel="Salvando..." />
        </form>
      </SheetContent>
    </Sheet>
  );
}

export function DebtDetailView({
  detail,
  accounts,
}: {
  detail: DebtDetailResponse;
  accounts: BankAccount[];
}) {
  const d = detail.debt;
  const router = useRouter();
  const [payOpen, setPayOpen] = useState(false);
  const [balanceOpen, setBalanceOpen] = useState(false);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState(false);

  const isActive = d.status === "active";

  type HistoryItem = { key: string; date: string; title: string; detail: string; amount: string };
  const history: HistoryItem[] = [];
  for (const p of detail.payments) {
    history.push({
      key: `p-${p.id}`,
      date: p.occurred_on,
      title: p.description,
      detail: p.bank_account_name,
      amount: `- ${formatBRL(p.amount_cents)}`,
    });
  }
  for (const u of detail.balance_updates) {
    history.push({
      key: `u-${u.id}`,
      date: u.created_at.slice(0, 10),
      title: "Saldo atualizado",
      detail: u.note || `antes ${formatBRL(u.previous_balance_cents)}`,
      amount: formatBRL(u.new_balance_cents),
    });
  }
  history.sort((a, b) => (a.date < b.date ? 1 : a.date > b.date ? -1 : 0));

  async function handleDelete() {
    setDeleting(true);
    setDeleteError(null);
    try {
      await browserApi(`/v1/debts/${d.id}`, { method: "DELETE" });
      router.push("/mais/dividas");
      router.refresh();
    } catch (err) {
      setDeleteError(
        err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.",
      );
      setDeleteOpen(false);
      setDeleting(false);
    }
  }

  const info: [string, string][] = [
    ["Credor", d.creditor || "—"],
    ["Tipo", debtKindLabels[d.kind] ?? d.kind],
    ["Juros", formatRate(d.interest_rate_monthly_bps) ?? "—"],
    ["Parcela", d.installment_amount_cents != null ? formatBRL(d.installment_amount_cents) : "—"],
    ["Parcelas restantes", d.installments_remaining != null ? String(d.installments_remaining) : "—"],
    ["Dia de vencimento", d.due_day != null ? `dia ${d.due_day}` : "—"],
  ];

  return (
    <div className="space-y-5 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <Link
        href="/mais/dividas"
        className="inline-flex items-center gap-0.5 text-xs font-medium text-muted-foreground hover:text-brand-text"
      >
        <ChevronLeft className="size-3.5" aria-hidden="true" /> Dívidas
      </Link>
      <PageHeader
        eyebrow="Dívida"
        title={d.name}
        actions={
          <span
            aria-label={`Status da dívida: ${isActive ? "Ativa" : "Quitada"}`}
            className={
              isActive
                ? "rounded-full bg-amber-soft px-2.5 py-1 text-[11px] font-semibold text-amber-foreground"
                : "rounded-full bg-brand-soft px-2.5 py-1 text-[11px] font-semibold text-brand-text"
            }
          >
            {isActive ? "Ativa" : "Quitada"}
          </span>
        }
      />

      <section className="rounded-lg border bg-card p-5 shadow-card dark:shadow-none">
        <p className="text-xs font-medium text-muted-foreground">Saldo devedor</p>
        <p
          className="mt-1 text-3xl font-bold tracking-[-0.02em] tabular-nums"
          data-testid="debt-balance"
        >
          {formatBRL(d.outstanding_balance_cents)}
        </p>
      </section>

      <dl className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
        {info.map(([label, value]) => (
          <div key={label} className="flex items-center justify-between gap-3 px-4 py-2.5">
            <dt className="text-xs text-muted-foreground">{label}</dt>
            <dd className="truncate text-sm font-medium">{value}</dd>
          </div>
        ))}
        {d.notes && (
          <div className="px-4 py-2.5">
            <dt className="text-xs text-muted-foreground">Observações</dt>
            <dd className="mt-1 whitespace-pre-line text-sm">{d.notes}</dd>
          </div>
        )}
      </dl>

      {deleteError && (
        <p aria-live="polite" className="text-sm text-destructive">
          {deleteError}
        </p>
      )}

      {isActive && (
        <div className="grid gap-2">
          <Link
            href="/mais/dividas/simulacao"
            className="text-xs text-muted-foreground underline underline-offset-2"
          >
            Simular quitação
          </Link>
          <Button className="h-11 w-full" onClick={() => setPayOpen(true)}>
            Registrar pagamento
          </Button>
          <Button variant="outline" className="h-11 w-full" onClick={() => setBalanceOpen(true)}>
            Atualizar saldo devedor
          </Button>
          <div className="grid grid-cols-2 gap-2">
            <Button variant="outline" className="h-11" onClick={() => setEditOpen(true)}>
              Editar
            </Button>
            <Button variant="destructive" className="h-11" onClick={() => setDeleteOpen(true)}>
              Excluir
            </Button>
          </div>
        </div>
      )}

      <section className="space-y-2">
        <h2 className="text-sm font-semibold">Histórico</h2>
        {history.length === 0 ? (
          <p className="rounded-lg border border-dashed bg-card p-5 text-sm text-muted-foreground">
            Nenhum pagamento ou atualização ainda.
          </p>
        ) : (
          <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
            {history.map((h) => (
              <li key={h.key} className="px-4 py-3">
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <p className="truncate text-sm font-medium">{h.title}</p>
                    <p className="truncate text-xs text-muted-foreground">
                      {formatDateBR(h.date)} · {h.detail}
                    </p>
                  </div>
                  <span className="shrink-0 text-sm font-medium tabular-nums">{h.amount}</span>
                </div>
              </li>
            ))}
          </ul>
        )}
      </section>

      {payOpen && <PayDebtSheet debtId={d.id} accounts={accounts} onClose={() => setPayOpen(false)} />}
      {balanceOpen && (
        <BalanceSheet debtId={d.id} currentBalance={d.outstanding_balance_cents} onClose={() => setBalanceOpen(false)} />
      )}
      {editOpen && <DebtFormSheet open={editOpen} onOpenChange={setEditOpen} debt={d} />}

      <AlertDialog open={deleteOpen} onOpenChange={setDeleteOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Excluir dívida?</AlertDialogTitle>
            <AlertDialogDescription>
              A dívida e seu histórico de saldo serão removidos. Os pagamentos já lançados
              continuam aparecendo como despesas.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction onClick={handleDelete} disabled={deleting}>
              Confirmar exclusão
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
