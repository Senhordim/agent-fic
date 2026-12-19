"use client";

import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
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
import { centsToInput, parseBRLToCents } from "@/lib/format";
import type { BankAccount, CreditCard } from "@/lib/types";
import { Field, FormFooter, NativeSelect } from "@/components/quick-add/quick-add-forms";

export function CardFormSheet({
  open,
  onOpenChange,
  card,
  accounts,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  card: CreditCard | null;
  accounts: BankAccount[];
}) {
  const router = useRouter();
  const [name, setName] = useState(card?.name ?? "");
  const [issuer, setIssuer] = useState(card?.issuer ?? "");
  const [limit, setLimit] = useState(card ? centsToInput(card.limit_cents) : "");
  const [closingDay, setClosingDay] = useState(String(card?.closing_day ?? 10));
  const [dueDay, setDueDay] = useState(String(card?.due_day ?? 20));
  const [payAccount, setPayAccount] = useState(card?.payment_account_id ?? "");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const isEdit = card !== null;

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!name.trim()) {
      setError("Informe o nome do cartão.");
      return;
    }
    const limitCents = parseBRLToCents(limit);
    if (limitCents === null || limitCents < 0) {
      setError("Informe um limite válido.");
      return;
    }
    const closing = Number(closingDay);
    const due = Number(dueDay);
    if (!Number.isInteger(closing) || closing < 1 || closing > 28) {
      setError("Dia de fechamento deve estar entre 1 e 28.");
      return;
    }
    if (!Number.isInteger(due) || due < 1 || due > 28) {
      setError("Dia de vencimento deve estar entre 1 e 28.");
      return;
    }
    const body: Record<string, unknown> = {
      name: name.trim(),
      issuer: issuer.trim(),
      limit_cents: limitCents,
      closing_day: closing,
      due_day: due,
    };
    if (payAccount) body.payment_account_id = payAccount;
    else if (isEdit && card.payment_account_id) body.clear_payment_account = true;

    setLoading(true);
    setError(null);
    try {
      if (isEdit) {
        await browserApi(`/v1/credit-cards/${card.id}`, {
          method: "PATCH",
          body: JSON.stringify(body),
        });
      } else {
        await browserApi("/v1/credit-cards", { method: "POST", body: JSON.stringify(body) });
      }
      onOpenChange(false);
      router.refresh();
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.",
      );
      setLoading(false);
    }
  }

  async function archive() {
    if (!card) return;
    setLoading(true);
    setError(null);
    try {
      await browserApi(`/v1/credit-cards/${card.id}`, {
        method: "PATCH",
        body: JSON.stringify({ archived: true }),
      });
      onOpenChange(false);
      router.refresh();
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.",
      );
      setLoading(false);
    }
  }

  return (
    <Sheet
      open={open}
      onOpenChange={(next) => {
        if (!next) setError(null);
        onOpenChange(next);
      }}
    >
      <SheetContent
        side="bottom"
        className="mx-auto max-h-[92dvh] w-full max-w-md gap-3 overflow-y-auto rounded-t-2xl px-4 pb-6"
      >
        <SheetHeader className="gap-1 text-left">
          <SheetTitle className="text-base">{isEdit ? "Editar cartão" : "Novo cartão"}</SheetTitle>
          <SheetDescription className="sr-only">Dados do cartão de crédito</SheetDescription>
        </SheetHeader>
        <form onSubmit={onSubmit} className="space-y-3">
          <Field label="Nome" htmlFor="card-name">
            <Input id="card-name" maxLength={80} className="h-11" value={name} onChange={(e) => setName(e.target.value)} />
          </Field>
          <Field label="Emissor (opcional)" htmlFor="card-issuer">
            <Input id="card-issuer" maxLength={80} className="h-11" value={issuer} onChange={(e) => setIssuer(e.target.value)} />
          </Field>
          <Field label="Limite" htmlFor="card-limit">
            <Input id="card-limit" inputMode="decimal" placeholder="0,00" className="h-11" value={limit} onChange={(e) => setLimit(e.target.value)} />
          </Field>
          <div className="grid grid-cols-2 gap-3">
            <Field label="Dia de fechamento" htmlFor="card-closing">
              <Input id="card-closing" type="number" min={1} max={28} inputMode="numeric" className="h-11" value={closingDay} onChange={(e) => setClosingDay(e.target.value)} />
            </Field>
            <Field label="Dia de vencimento" htmlFor="card-due">
              <Input id="card-due" type="number" min={1} max={28} inputMode="numeric" className="h-11" value={dueDay} onChange={(e) => setDueDay(e.target.value)} />
            </Field>
          </div>
          <Field label="Conta de pagamento (opcional)" htmlFor="card-account">
            <NativeSelect id="card-account" value={payAccount} onChange={setPayAccount}>
              <option value="">Nenhuma</option>
              {accounts.map((a) => (
                <option key={a.id} value={a.id}>
                  {a.name}
                </option>
              ))}
            </NativeSelect>
          </Field>
          <FormFooter error={error} loading={loading} label="Salvar cartão" loadingLabel="Salvando..." />
          {isEdit && (
            <Button type="button" variant="outline" className="h-11 w-full" onClick={archive} disabled={loading}>
              Arquivar cartão
            </Button>
          )}
        </form>
      </SheetContent>
    </Sheet>
  );
}
