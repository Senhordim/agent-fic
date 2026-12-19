"use client";

import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { ApiError, browserApi } from "@/lib/api";
import { centsToInput, parseBRLToCents } from "@/lib/format";
import type { Debt } from "@/lib/types";
import { Field, FormFooter, NativeSelect } from "@/components/quick-add/quick-add-forms";

export function DebtFormSheet({
  open,
  onOpenChange,
  debt,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  debt: Debt | null;
}) {
  const router = useRouter();
  const [name, setName] = useState(debt?.name ?? "");
  const [creditor, setCreditor] = useState(debt?.creditor ?? "");
  const [kind, setKind] = useState<string>(debt?.kind ?? "loan");
  const [balance, setBalance] = useState(
    debt ? centsToInput(debt.outstanding_balance_cents) : "",
  );
  const [rate, setRate] = useState(
    debt?.interest_rate_monthly_bps != null
      ? String(debt.interest_rate_monthly_bps / 100).replace(".", ",")
      : "",
  );
  const [installment, setInstallment] = useState(
    debt?.installment_amount_cents != null ? centsToInput(debt.installment_amount_cents) : "",
  );
  const [remaining, setRemaining] = useState(
    debt?.installments_remaining != null ? String(debt.installments_remaining) : "",
  );
  const [dueDay, setDueDay] = useState(debt?.due_day != null ? String(debt.due_day) : "");
  const [notes, setNotes] = useState(debt?.notes ?? "");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const isEdit = debt !== null;

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!name.trim()) {
      setError("Informe um nome para a dívida.");
      return;
    }
    const body: Record<string, unknown> = {
      name: name.trim(),
      creditor: creditor.trim(),
      kind,
      notes: notes.trim(),
    };
    if (!isEdit) {
      const cents = parseBRLToCents(balance);
      if (cents === null || cents < 0) {
        setError("Informe um saldo devedor válido.");
        return;
      }
      body.outstanding_balance_cents = cents;
    }
    if (rate.trim() !== "") {
      const v = Number(rate.replace(",", "."));
      if (!Number.isFinite(v) || v < 0) {
        setError("Informe uma taxa de juros mensal válida (%).");
        return;
      }
      body.interest_rate_monthly_bps = Math.round(v * 100);
    } else if (isEdit) {
      body.interest_rate_monthly_bps = null;
    }
    if (installment.trim() !== "") {
      const c = parseBRLToCents(installment);
      if (c === null || c <= 0) {
        setError("Informe um valor de parcela válido.");
        return;
      }
      body.installment_amount_cents = c;
    } else if (isEdit) {
      body.installment_amount_cents = null;
    }
    if (remaining.trim() !== "") {
      const n = Number(remaining);
      if (!Number.isInteger(n) || n < 0) {
        setError("Informe um número de parcelas restantes válido.");
        return;
      }
      body.installments_remaining = n;
    } else if (isEdit) {
      body.installments_remaining = null;
    }
    if (dueDay.trim() !== "") {
      const d = Number(dueDay);
      if (!Number.isInteger(d) || d < 1 || d > 28) {
        setError("Dia de vencimento deve estar entre 1 e 28.");
        return;
      }
      body.due_day = d;
    } else if (isEdit) {
      body.due_day = null;
    }
    setLoading(true);
    setError(null);
    try {
      if (isEdit) {
        await browserApi(`/v1/debts/${debt.id}`, { method: "PATCH", body: JSON.stringify(body) });
      } else {
        await browserApi("/v1/debts", { method: "POST", body: JSON.stringify(body) });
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
          <SheetTitle className="text-base">{isEdit ? "Editar dívida" : "Nova dívida"}</SheetTitle>
          <SheetDescription className="sr-only">Dados da dívida</SheetDescription>
        </SheetHeader>
        <form onSubmit={onSubmit} className="space-y-3">
          <Field label="Nome" htmlFor="debt-name">
            <Input id="debt-name" maxLength={80} className="h-11" value={name} onChange={(e) => setName(e.target.value)} />
          </Field>
          <Field label="Credor (opcional)" htmlFor="debt-creditor">
            <Input id="debt-creditor" maxLength={80} className="h-11" value={creditor} onChange={(e) => setCreditor(e.target.value)} />
          </Field>
          <Field label="Tipo" htmlFor="debt-kind">
            <NativeSelect id="debt-kind" value={kind} onChange={setKind}>
              <option value="loan">Empréstimo</option>
              <option value="financing">Financiamento</option>
              <option value="personal">Pessoal</option>
              <option value="revolving">Rotativo</option>
              <option value="other">Outro</option>
            </NativeSelect>
          </Field>
          {!isEdit && (
            <Field label="Saldo devedor" htmlFor="debt-balance">
              <Input id="debt-balance" inputMode="decimal" placeholder="0,00" className="h-11" value={balance} onChange={(e) => setBalance(e.target.value)} />
            </Field>
          )}
          <div className="grid grid-cols-2 gap-3">
            <Field label="Juros % ao mês (opcional)" htmlFor="debt-rate">
              <Input id="debt-rate" inputMode="decimal" placeholder="ex.: 2,5" className="h-11" value={rate} onChange={(e) => setRate(e.target.value)} />
            </Field>
            <Field label="Parcela (opcional)" htmlFor="debt-installment">
              <Input id="debt-installment" inputMode="decimal" placeholder="0,00" className="h-11" value={installment} onChange={(e) => setInstallment(e.target.value)} />
            </Field>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <Field label="Parcelas restantes (opcional)" htmlFor="debt-remaining">
              <Input id="debt-remaining" type="number" min={0} inputMode="numeric" className="h-11" value={remaining} onChange={(e) => setRemaining(e.target.value)} />
            </Field>
            <Field label="Dia vencimento (opcional)" htmlFor="debt-due-day">
              <Input id="debt-due-day" type="number" min={1} max={28} inputMode="numeric" className="h-11" value={dueDay} onChange={(e) => setDueDay(e.target.value)} />
            </Field>
          </div>
          <Field label="Observações (opcional)" htmlFor="debt-notes">
            <Textarea id="debt-notes" maxLength={500} value={notes} onChange={(e) => setNotes(e.target.value)} />
          </Field>
          <FormFooter error={error} loading={loading} label="Salvar dívida" loadingLabel="Salvando..." />
          {isEdit && (
            <Button type="button" variant="outline" className="h-11 w-full" onClick={() => onOpenChange(false)}>
              Cancelar edição
            </Button>
          )}
        </form>
      </SheetContent>
    </Sheet>
  );
}
