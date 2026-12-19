"use client";

import { useState } from "react";
import Link from "next/link";
import { ChevronRight, Plus, ReceiptText } from "lucide-react";
import { Button } from "@/components/ui/button";
import { formatBRL } from "@/lib/format";
import { EmptyState } from "@/components/ui/empty-state";
import { Money } from "@/components/ui/money";
import type { Debt } from "@/lib/types";
import { DebtFormSheet } from "@/components/debts/debt-form-sheet";

import { PageHeader } from "@/components/shell/page-header";
export const debtKindLabels: Record<string, string> = {
  loan: "Empréstimo",
  financing: "Financiamento",
  personal: "Pessoal",
  revolving: "Rotativo",
  other: "Outro",
};

export function formatRate(bps: number | null): string | null {
  if (bps == null) return null;
  return `${new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 2 }).format(bps / 100)}% a.m.`;
}

function DebtItem({ debt }: { debt: Debt }) {
  const rate = formatRate(debt.interest_rate_monthly_bps);
  const subtitle = [
    debt.creditor,
    debtKindLabels[debt.kind] ?? debt.kind,
    rate,
    debt.installment_amount_cents != null ? `parcela ${formatBRL(debt.installment_amount_cents)}` : null,
  ]
    .filter(Boolean)
    .join(" · ");
  return (
    <li>
      <Link
        href={`/mais/dividas/${debt.id}`}
        className="flex items-center gap-3 px-4 py-3 active:bg-muted"
      >
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-medium">{debt.name}</p>
          <p className="truncate text-xs text-muted-foreground">{subtitle}</p>
        </div>
        <Money
          value={debt.outstanding_balance_cents}
          tone="negative"
          className="shrink-0 text-sm font-semibold"
        />
        <ChevronRight className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      </Link>
    </li>
  );
}

export function DebtsView({ debts }: { debts: Debt[] }) {
  const [formOpen, setFormOpen] = useState(false);
  const active = debts.filter((d) => d.status === "active");
  const settled = debts.filter((d) => d.status === "settled");
  const activeTotal = active.reduce((sum, d) => sum + d.outstanding_balance_cents, 0);

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <PageHeader
        eyebrow="Gestão"
        title="Dívidas"
        description="Acompanhe saldos, pagamentos e planeje a quitação."
        actions={
          <>
            {active.length === 0 ? (
              <span
                tabIndex={0}
                aria-disabled="true"
                aria-describedby="simular-quitacao-hint"
                title="Cadastre uma dívida para simular a quitação"
                className="inline-flex h-11 cursor-not-allowed items-center justify-center rounded-md border-[1.5px] border-foreground px-4 text-sm font-semibold opacity-40"
              >
                Simular quitação
                <span id="simular-quitacao-hint" className="sr-only">
                  Cadastre uma dívida para simular a quitação
                </span>
              </span>
            ) : (
              <Link
                href="/mais/dividas/simulacao"
                className="inline-flex h-11 items-center justify-center rounded-md border-[1.5px] border-foreground px-4 text-sm font-semibold transition-colors hover:bg-accent"
              >
                Simular quitação
              </Link>
            )}
            <Button className="h-11" onClick={() => setFormOpen(true)}>
              <Plus className="size-4" aria-hidden="true" /> Nova dívida
            </Button>
          </>
        }
      />

      {active.length === 0 ? (
        <EmptyState
          icon={ReceiptText}
          title="Nenhuma dívida ativa"
          description="Registre uma dívida para acompanhar pagamentos e simular a quitação."
        />
      ) : (
        <>
          <p className="text-xs text-muted-foreground">
            Total ativo: <Money value={activeTotal} tone="negative" className="font-medium" />
          </p>
          <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
            {active.map((d) => (
              <DebtItem key={d.id} debt={d} />
            ))}
          </ul>
        </>
      )}

      {settled.length > 0 && (
        <section className="space-y-2">
          <h2 className="text-sm font-semibold">Quitadas</h2>
          <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none opacity-80">
            {settled.map((d) => (
              <DebtItem key={d.id} debt={d} />
            ))}
          </ul>
        </section>
      )}

      {formOpen && <DebtFormSheet open={formOpen} onOpenChange={setFormOpen} debt={null} />}
    </div>
  );
}
