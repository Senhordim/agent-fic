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
import type { BankAccount } from "@/lib/types";
import {
  Field,
  FormFooter,
  NativeSelect,
} from "@/components/quick-add/quick-add-forms";

export function AccountFormSheet({
  open,
  onOpenChange,
  account,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  account: BankAccount | null;
}) {
  const router = useRouter();
  const [name, setName] = useState(account?.name ?? "");
  const [institution, setInstitution] = useState(account?.institution ?? "");
  const [type, setType] = useState<string>(account?.type ?? "checking");
  const [initial, setInitial] = useState(
    account ? centsToInput(account.initial_balance_cents) : "",
  );
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const isEdit = account !== null;

  function close() {
    setError(null);
    onOpenChange(false);
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!name.trim()) {
      setError("Informe o nome da conta.");
      return;
    }
    const cents = initial.trim() === "" ? 0 : parseBRLToCents(initial);
    if (cents === null) {
      setError("Informe um saldo inicial válido.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const body = {
        name: name.trim(),
        institution: institution.trim(),
        type,
        initial_balance_cents: cents,
      };
      if (isEdit) {
        await browserApi(`/v1/bank-accounts/${account.id}`, {
          method: "PATCH",
          body: JSON.stringify(body),
        });
      } else {
        await browserApi("/v1/bank-accounts", { method: "POST", body: JSON.stringify(body) });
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
    if (!account) return;
    setLoading(true);
    setError(null);
    try {
      await browserApi(`/v1/bank-accounts/${account.id}`, {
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
        if (!next) close();
        else onOpenChange(true);
      }}
    >
      <SheetContent
        side="bottom"
        className="mx-auto max-h-[92dvh] w-full max-w-md gap-3 overflow-y-auto rounded-t-2xl px-4 pb-6"
      >
        <SheetHeader className="gap-1 text-left">
          <SheetTitle className="text-base">{isEdit ? "Editar conta" : "Nova conta"}</SheetTitle>
          <SheetDescription className="sr-only">Dados da conta bancária</SheetDescription>
        </SheetHeader>
        <form onSubmit={onSubmit} className="space-y-3">
          <Field label="Nome" htmlFor="acc-name">
            <Input id="acc-name" maxLength={80} className="h-11" value={name} onChange={(e) => setName(e.target.value)} />
          </Field>
          <Field label="Instituição (opcional)" htmlFor="acc-institution">
            <Input id="acc-institution" maxLength={80} className="h-11" value={institution} onChange={(e) => setInstitution(e.target.value)} />
          </Field>
          <Field label="Tipo" htmlFor="acc-type">
            <NativeSelect id="acc-type" value={type} onChange={setType}>
              <option value="checking">Conta corrente</option>
              <option value="savings">Poupança</option>
              <option value="cash">Dinheiro</option>
              <option value="other">Outra</option>
            </NativeSelect>
          </Field>
          <Field label="Saldo inicial" htmlFor="acc-initial">
            <Input id="acc-initial" inputMode="decimal" placeholder="0,00" className="h-11" value={initial} onChange={(e) => setInitial(e.target.value)} />
          </Field>
          <FormFooter error={error} loading={loading} label="Salvar conta" loadingLabel="Salvando..." />
          {isEdit && (
            <Button type="button" variant="outline" className="h-11 w-full" onClick={archive} disabled={loading}>
              Arquivar conta
            </Button>
          )}
        </form>
      </SheetContent>
    </Sheet>
  );
}
