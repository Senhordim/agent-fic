"use client";

import { useState } from "react";
import { Landmark, Pencil, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Money } from "@/components/ui/money";
import { EmptyState } from "@/components/ui/empty-state";
import type { BankAccount } from "@/lib/types";
import { AccountFormSheet } from "@/components/accounts/account-form-sheet";

import { PageHeader } from "@/components/shell/page-header";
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
      <PageHeader
        eyebrow="Gestão"
        title="Contas bancárias"
        description="Saldos consolidados das contas da casa."
        actions={
          <Button className="h-11" onClick={openNew}>
            <Plus className="size-4" aria-hidden="true" /> Nova conta
          </Button>
        }
      />

      {accounts.length === 0 ? (
        <EmptyState
          icon={Landmark}
          title="Nenhuma conta cadastrada"
          description="Cadastre sua primeira conta para acompanhar saldos e lançamentos."
          action={
            <Button variant="outline" className="h-11" onClick={openNew}>
              <Plus className="size-4" aria-hidden="true" /> Nova conta
            </Button>
          }
        />
      ) : (
        <>
          <p className="text-xs text-muted-foreground">
            Saldo total: <Money value={total} tone="auto" className="font-medium" />
          </p>
          <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
            {accounts.map((a) => (
              <li key={a.id} className="flex items-center gap-3 px-4 py-3 transition-colors hover:bg-accent/50">
                <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text" aria-hidden="true">
                  <Landmark className="size-5" />
                </span>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{a.name}</p>
                  <p className="truncate text-xs text-muted-foreground">
                    {[typeLabels[a.type] ?? a.type, a.institution].filter(Boolean).join(" · ")}
                  </p>
                </div>
                <Money value={a.balance_cents} tone="auto" className="shrink-0 text-sm font-semibold" />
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
