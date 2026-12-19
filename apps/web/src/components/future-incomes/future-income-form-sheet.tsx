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
import { centsToInput, parseBRLToCents, todayISO } from "@/lib/format";
import type { Category, FutureIncome } from "@/lib/types";
import { Field, FormFooter, NativeSelect } from "@/components/quick-add/quick-add-forms";

export function FutureIncomeFormSheet({
  open,
  onOpenChange,
  item,
  categories,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  item: FutureIncome | null;
  categories: Category[];
}) {
  const router = useRouter();
  const [description, setDescription] = useState(item?.description ?? "");
  const [amount, setAmount] = useState(item ? centsToInput(item.amount_cents) : "");
  const [date, setDate] = useState(item?.expected_on ?? todayISO());
  const [categoryId, setCategoryId] = useState(item?.category.id ?? categories[0]?.id ?? "");
  const [recurrence, setRecurrence] = useState<string>(item?.recurrence ?? "once");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const isEdit = item !== null;

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const cents = parseBRLToCents(amount);
    if (cents === null || cents <= 0) {
      setError("Informe um valor válido maior que zero.");
      return;
    }
    if (!description.trim()) {
      setError("Informe uma descrição.");
      return;
    }
    if (!categoryId) {
      setError("Selecione uma categoria.");
      return;
    }
    setLoading(true);
    setError(null);
    const body = {
      description: description.trim(),
      amount_cents: cents,
      expected_on: date,
      category_id: categoryId,
      recurrence,
    };
    try {
      if (isEdit) {
        await browserApi(`/v1/future-incomes/${item.id}`, {
          method: "PATCH",
          body: JSON.stringify(body),
        });
      } else {
        await browserApi("/v1/future-incomes", { method: "POST", body: JSON.stringify(body) });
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
          <SheetTitle className="text-base">
            {isEdit ? "Editar entrada futura" : "Nova entrada futura"}
          </SheetTitle>
          <SheetDescription className="sr-only">Dados da entrada futura</SheetDescription>
        </SheetHeader>
        <form onSubmit={onSubmit} className="space-y-3">
          <Field label="Descrição" htmlFor="fi-description">
            <Input id="fi-description" maxLength={120} className="h-11" value={description} onChange={(e) => setDescription(e.target.value)} />
          </Field>
          <Field label="Valor" htmlFor="fi-amount">
            <Input id="fi-amount" inputMode="decimal" placeholder="0,00" className="h-11" value={amount} onChange={(e) => setAmount(e.target.value)} />
          </Field>
          <Field label="Data prevista" htmlFor="fi-date">
            <Input id="fi-date" type="date" className="h-11" value={date} onChange={(e) => setDate(e.target.value)} />
          </Field>
          <Field label="Categoria" htmlFor="fi-category">
            <NativeSelect id="fi-category" value={categoryId} onChange={setCategoryId}>
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </NativeSelect>
          </Field>
          <Field label="Recorrência" htmlFor="fi-recurrence">
            <NativeSelect id="fi-recurrence" value={recurrence} onChange={setRecurrence}>
              <option value="once">Uma vez</option>
              <option value="monthly">Mensal</option>
            </NativeSelect>
          </Field>
          <FormFooter error={error} loading={loading} label="Salvar entrada futura" loadingLabel="Salvando..." />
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
