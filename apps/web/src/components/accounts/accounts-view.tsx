"use client";

import { useState } from "react";
import { Pencil, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { formatBRL } from "@/lib/format";
import type { BankAccount } from "@/lib/types";
import { AccountFormSheet } from "@/components/accounts/account-form-sheet";

const typeLabels: Record<string, string> = {
  checking: "Conta corrente",
  savings: "Poupança",
  cash: "Dinheiro",
  other: "Outra",
};

export function AccountsView({ accounts }: { accounts: BankAccount[] }) {
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<BankAccount | null>(null);

  function openNew() {
    setEditing(null);
    setOpen(true);
  }
  function openEdit(a: BankAccount) {
    setEditing(a);
    setOpen(true);
  }

  const total = accounts.reduce((sum, a) => sum + a.balance_cents, 0);

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <div className="flex items-center justify-between gap-2">
        <h1 className="text-lg font-semibold md:text-2xl">Contas bancárias</h1>
        <Button className="h-11" onClick={openNew}>
          <Plus className="size-4" aria-hidden="true" /> Nova conta
        </Button>
      </div>

      {accounts.length === 0 ? (
        <p className="rounded-xl border border-dashed p-4 text-sm text-muted-foreground">
          Nenhuma conta cadastrada. Toque em “Nova conta” para começar.
        </p>
      ) : (
        <>
          <p className="text-xs text-muted-foreground">
            Saldo total: <span className="font-medium text-foreground">{formatBRL(total)}</span>
          </p>
          <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
            {accounts.map((a) => (
              <li key={a.id} className="flex items-center gap-3 px-4 py-3">
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{a.name}</p>
                  <p className="truncate text-xs text-muted-foreground">
                    {[typeLabels[a.type] ?? a.type, a.institution].filter(Boolean).join(" · ")}
                  </p>
                </div>
                <span className="shrink-0 text-sm font-semibold tabular-nums">
                  {formatBRL(a.balance_cents)}
                </span>
                <Button
                  variant="ghost"
                  size="icon"
                  className="size-11 shrink-0"
                  aria-label={`Editar ${a.name}`}
                  onClick={() => openEdit(a)}
                >
                  <Pencil className="size-4" aria-hidden="true" />
                </Button>
              </li>
            ))}
          </ul>
        </>
      )}

      {open && (
        <AccountFormSheet
          key={editing?.id ?? "new"}
          open={open}
          onOpenChange={setOpen}
          account={editing}
        />
      )}
    </div>
  );
}
