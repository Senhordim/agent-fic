"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ChevronLeft } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { ApiError, browserApi } from "@/lib/api";
import { centsToInput, formatBRL, formatDateBR, parseBRLToCents, todayISO } from "@/lib/format";
import { cn } from "@/lib/utils";
import { PageHeader } from "@/components/shell/page-header";
import type { BankAccount, CreditCard, Invoice } from "@/lib/types";
import { CardFormSheet } from "@/components/cards/card-form-sheet";
import { Field, FormFooter, NativeSelect } from "@/components/quick-add/quick-add-forms";

function invoiceStatus(inv: Invoice): { label: string; cls: string } {
  if (inv.total_cents > 0 && inv.paid_cents >= inv.total_cents) {
    return { label: "Paga", cls: "bg-brand-soft text-brand-text" };
  }
  if (inv.paid_cents > 0) return { label: "Parcial", cls: "bg-amber-soft text-amber-foreground" };
  if (inv.is_closed) return { label: "Fechada", cls: "bg-orange-100 text-orange-800" };
  return { label: "Em aberto", cls: "bg-accent text-accent-foreground" };
}

function PayInvoiceSheet({
  invoice,
  cardId,
  accounts,
  onClose,
}: {
  invoice: Invoice | null;
  cardId: string;
  accounts: BankAccount[];
  onClose: () => void;
}) {
  const router = useRouter();
  const [accountId, setAccountId] = useState(accounts[0]?.id ?? "");
  const [amount, setAmount] = useState(invoice ? centsToInput(invoice.outstanding_cents) : "");
  const [paidOn, setPaidOn] = useState(todayISO());
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  if (!invoice) return null;
  const inv = invoice;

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
      await browserApi(`/v1/credit-cards/${cardId}/payments`, {
        method: "POST",
        body: JSON.stringify({
          closing_date: inv.closing_date,
          bank_account_id: accountId,
          amount_cents: cents,
          paid_on: paidOn,
        }),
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
          <SheetTitle className="text-base">Pagar fatura</SheetTitle>
          <SheetDescription className="text-xs">
            Fatura fecha {formatDateBR(inv.closing_date)} · vence {formatDateBR(inv.due_date)} · em
            aberto {formatBRL(inv.outstanding_cents)}
          </SheetDescription>
        </SheetHeader>
        {accounts.length === 0 ? (
          <p className="rounded-lg border border-dashed p-3 text-sm text-muted-foreground">
            Cadastre uma conta bancária antes de pagar faturas.{" "}
            <Link href="/mais/contas" className="underline">
              Contas bancárias
            </Link>
            .
          </p>
        ) : (
          <form onSubmit={onSubmit} className="space-y-3">
            <Field label="Conta" htmlFor="pay-account">
              <NativeSelect id="pay-account" value={accountId} onChange={setAccountId}>
                {accounts.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.name}
                  </option>
                ))}
              </NativeSelect>
            </Field>
            <Field label="Valor" htmlFor="pay-amount">
              <Input id="pay-amount" inputMode="decimal" placeholder="0,00" className="h-11" value={amount} onChange={(e) => setAmount(e.target.value)} />
            </Field>
            <Field label="Data do pagamento" htmlFor="pay-date">
              <Input id="pay-date" type="date" className="h-11" value={paidOn} onChange={(e) => setPaidOn(e.target.value)} />
            </Field>
            <FormFooter error={error} loading={loading} label="Confirmar pagamento" loadingLabel="Pagando..." />
          </form>
        )}
      </SheetContent>
    </Sheet>
  );
}

export function CardDetailView({
  card,
  invoices,
  accounts,
}: {
  card: CreditCard;
  invoices: Invoice[];
  accounts: BankAccount[];
}) {
  const [editOpen, setEditOpen] = useState(false);
  const [paying, setPaying] = useState<Invoice | null>(null);
  const pct =
    card.limit_cents > 0 ? Math.min(100, Math.round((card.used_cents / card.limit_cents) * 100)) : 0;

  return (
    <div className="space-y-5 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <Link
        href="/mais/cartoes"
        className="inline-flex items-center gap-0.5 text-xs font-medium text-muted-foreground hover:text-brand-text"
      >
        <ChevronLeft className="size-3.5" aria-hidden="true" /> Cartões
      </Link>
      <PageHeader
        eyebrow="Cartão de crédito"
        title={card.name}
        description={`Fecha dia ${card.closing_day} · vence dia ${card.due_day}${card.issuer ? ` · ${card.issuer}` : ""}`}
        actions={
          <Button variant="outline" className="h-11" onClick={() => setEditOpen(true)}>
            Editar
          </Button>
        }
      />

      <section className="rounded-lg border bg-card shadow-card dark:shadow-none p-4">
        <div className="grid grid-cols-3 gap-2 text-center">
          <div>
            <p className="text-[11px] text-muted-foreground">Limite</p>
            <p className="text-sm font-semibold tabular-nums">{formatBRL(card.limit_cents)}</p>
          </div>
          <div>
            <p className="text-[11px] text-muted-foreground">Usado</p>
            <p className="text-sm font-semibold tabular-nums">{formatBRL(card.used_cents)}</p>
          </div>
          <div>
            <p className="text-[11px] text-muted-foreground">Disponível</p>
            <p className="text-sm font-semibold tabular-nums">{formatBRL(card.available_cents)}</p>
          </div>
        </div>
        <div className="mt-3 h-2 w-full overflow-hidden rounded-full bg-muted">
          <div className={pct >= 80 ? "h-full rounded-full bg-destructive" : "h-full rounded-full bg-brand"} style={{ width: `${pct}%` }} />
        </div>
      </section>

      <section className="space-y-3">
        <h2 className="font-display text-base font-bold">Faturas</h2>
        {invoices.length === 0 ? (
          <p className="rounded-lg border border-dashed bg-card p-5 text-sm text-muted-foreground">
            Nenhuma fatura ainda. Registre uma compra no cartão pelo botão ＋.
          </p>
        ) : (
          invoices.map((inv) => {
            const st = invoiceStatus(inv);
            return (
              <article key={inv.closing_date} className="space-y-2 rounded-lg border bg-card shadow-card dark:shadow-none p-4">
                <div className="flex items-center justify-between gap-2">
                  <div>
                    <p className="text-sm font-medium">Fecha {formatDateBR(inv.closing_date)}</p>
                    <p className="text-xs text-muted-foreground">Vence {formatDateBR(inv.due_date)}</p>
                  </div>
                  <span
                    aria-label={`Status da fatura: ${st.label}`}
                    className={cn("rounded-full px-2 py-0.5 text-[11px] font-semibold", st.cls)}
                  >
                    {st.label}
                  </span>
                </div>

                {inv.items.length > 0 && (
                  <ul className="divide-y rounded-lg border">
                    {inv.items.map((it) => (
                      <li key={`${it.purchase_id}-${it.installment_number}`} className="flex items-center justify-between gap-2 px-3 py-2">
                        <div className="min-w-0">
                          <p className="truncate text-sm">{it.description}</p>
                          <p className="truncate text-xs text-muted-foreground">
                            {it.installment_number}/{it.installments_count} · {it.category.name} ·{" "}
                            {formatDateBR(it.purchase_date)}
                          </p>
                        </div>
                        <span className="shrink-0 text-sm font-medium tabular-nums">
                          {formatBRL(it.amount_cents)}
                        </span>
                      </li>
                    ))}
                  </ul>
                )}

                <div className="flex items-center justify-between text-xs text-muted-foreground">
                  <span>
                    Total {formatBRL(inv.total_cents)} · Pago {formatBRL(inv.paid_cents)}
                  </span>
                  <span>Em aberto {formatBRL(inv.outstanding_cents)}</span>
                </div>

                {inv.outstanding_cents > 0 && (
                  <Button className="h-11 w-full" onClick={() => setPaying(inv)}>
                    Pagar fatura
                  </Button>
                )}
              </article>
            );
          })
        )}
      </section>

      {editOpen && (
        <CardFormSheet open={editOpen} onOpenChange={setEditOpen} card={card} accounts={accounts} />
      )}
      {paying && (
        <PayInvoiceSheet
          key={paying.closing_date}
          invoice={paying}
          cardId={card.id}
          accounts={accounts}
          onClose={() => setPaying(null)}
        />
      )}
    </div>
  );
}
