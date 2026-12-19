"use client";

import { useState } from "react";
import Link from "next/link";
import { ChevronRight, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { formatBRL } from "@/lib/format";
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
        <span className="shrink-0 text-sm font-semibold tabular-nums">
          {formatBRL(debt.outstanding_balance_cents)}
        </span>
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
            <Link
              href="/mais/dividas/simulacao"
              className="inline-flex h-11 items-center justify-center rounded-md border-[1.5px] border-foreground px-4 text-sm font-semibold transition-colors hover:bg-accent"
            >
              Simular quitação
            </Link>
            <Button className="h-11" onClick={() => setFormOpen(true)}>
              <Plus className="size-4" aria-hidden="true" /> Nova dívida
            </Button>
          </>
        }
      />

      {active.length === 0 ? (
        <p className="rounded-lg border border-dashed bg-card p-5 text-sm text-muted-foreground">
          Nenhuma dívida ativa. Toque em “Nova dívida” para declarar.
        </p>
      ) : (
        <>
          <p className="text-xs text-muted-foreground">
            Total ativo:{" "}
            <span className="font-medium text-foreground">{formatBRL(activeTotal)}</span>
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
