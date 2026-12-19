"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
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
import { formatBRL, formatDateBR } from "@/lib/format";
import { parseMovementDescription } from "@/lib/movement-display";
import type { Movement } from "@/lib/types";

export function MovementDetailSheet({
  movement,
  onClose,
  onDeleted,
}: {
  movement: Movement | null;
  onClose: () => void;
  onDeleted: (m: Movement) => void;
}) {
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  if (!movement) {
    return null;
  }

  const m = movement;
  const isPurchase = m.entry_type === "purchase";
  // Transferências são excluíveis em grupo; compras sempre; lançamentos gerados
  // por fatura, entrada futura ou dívida não podem ser excluídos diretamente.
  const canDelete =
    isPurchase ||
    m.transfer_group_id !== null ||
    (!m.card_payment_id && !m.debt_id && !m.future_income_id);
  const canReverse = Boolean(m.card_payment_id || m.debt_id || (m.future_income_id && m.kind === "income"));

  const kindLabel =
    m.transfer_group_id || m.classification === "transfer"
      ? "Transferência"
      : m.card_payment_id
        ? "Pagamento de fatura"
        : m.debt_id
          ? "Pagamento de dívida"
          : m.future_income_id
            ? "Entrada recebida"
            : m.classification === "investment"
              ? "Investimento"
              : isPurchase
                ? "Compra no cartão"
                : m.kind === "income"
                  ? "Receita"
                  : "Despesa";
  const parsed = parseMovementDescription(m.description);

  async function handleDelete() {
    setLoading(true);
    setError(null);
    try {
      if (canReverse) {
        if (m.card_payment_id) {
          await browserApi(`/v1/card-payments/${m.card_payment_id}`, { method: "DELETE" });
        } else if (m.debt_id) {
          await browserApi(`/v1/debts/${m.debt_id}/payments/${m.id}`, { method: "DELETE" });
        } else if (m.future_income_id) {
          await browserApi(`/v1/future-incomes/${m.future_income_id}/receive`, { method: "DELETE" });
        }
      } else if (m.entry_type === "purchase") {
        await browserApi(`/v1/purchases/${m.id}`, { method: "DELETE" });
      } else {
        await browserApi(`/v1/transactions/${m.id}`, { method: "DELETE" });
      }
      setConfirmOpen(false);
      onDeleted(m);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Não foi possível concluir. Tente novamente.");
      setConfirmOpen(false);
    } finally {
      setLoading(false);
    }
  }

  const rows: [string, string][] = [
    ["Tipo", kindLabel],
    ["Valor", formatBRL(m.amount_cents)],
    ["Data", formatDateBR(m.occurred_on)],
    ["Categoria", m.category?.name ?? "—"],
    ["Conta", m.bank_account_name || "—"],
    ["Cartão", m.credit_card_name || "—"],
    ...(parsed.title !== m.description || parsed.subtitle
      ? ([["Descrição original", m.description]] as [string, string][])
      : []),
  ];

  return (
    <>
      <Sheet
        open
        onOpenChange={(open) => {
          if (!open) {
            setError(null);
            onClose();
          }
        }}
      >
        <SheetContent
          side="bottom"
          className="mx-auto w-full max-w-md gap-3 rounded-t-2xl px-4 pb-6"
        >
          <SheetHeader className="gap-1 text-left">
            <SheetTitle className="pr-8 text-base">{parsed.title}</SheetTitle>
            <SheetDescription className="sr-only">Detalhe do movimento</SheetDescription>
          </SheetHeader>
          <dl className="divide-y overflow-hidden rounded-lg border">
            {rows.map(([label, value]) => (
              <div key={label} className="flex items-center justify-between gap-3 px-3 py-2.5">
                <dt className="text-xs text-muted-foreground">{label}</dt>
                <dd className="truncate text-sm font-medium">{value}</dd>
              </div>
            ))}
          </dl>
          <p aria-live="polite" className="min-h-5 text-sm text-destructive">
            {error}
          </p>
          {canDelete ? (
            <Button
              variant="destructive"
              className="h-11 w-full"
              onClick={() => setConfirmOpen(true)}
              disabled={loading}
            >
              Excluir
            </Button>
          ) : canReverse ? (
            <Button
              variant="destructive"
              className="h-11 w-full"
              onClick={() => setConfirmOpen(true)}
              disabled={loading}
            >
              {m.future_income_id ? "Estornar recebimento" : "Estornar pagamento"}
            </Button>
          ) : (
            <p className="text-xs text-muted-foreground">
              Lançamento gerado por outra ação e não pode ser excluído diretamente.
            </p>
          )}
          <AlertDialog open={confirmOpen} onOpenChange={setConfirmOpen}>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>
                  {canReverse
                    ? m.future_income_id
                      ? "Estornar recebimento?"
                      : "Estornar pagamento?"
                    : "Excluir movimento?"}
                </AlertDialogTitle>
                <AlertDialogDescription>
                  {canReverse
                    ? "O lançamento vinculado será removido e saldos, faturas, dívidas ou a previsão serão restaurados."
                    : m.transfer_group_id
                      ? "As duas linhas da transferência serão removidas e os saldos recalculados."
                      : "Essa ação não pode ser desfeita."}
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>Cancelar</AlertDialogCancel>
                <AlertDialogAction onClick={handleDelete} disabled={loading}>
                  {canReverse ? "Confirmar estorno" : "Confirmar exclusão"}
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </SheetContent>
      </Sheet>
    </>
  );
}
