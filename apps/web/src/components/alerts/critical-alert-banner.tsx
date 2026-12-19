import Link from "next/link";
import { AlertTriangle, ArrowRight } from "lucide-react";
import type { Alert } from "@/lib/types";

const ACTIONS: Record<string, { href: string; label: string }> = {
  negative_cashflow: { href: "#projecao", label: "Ver projeção" },
  debt_overdue: { href: "/mais/dividas", label: "Ver dívidas" },
  income_commitment_critical: { href: "/mais/dividas", label: "Ver dívidas" },
  invoice_overdue: { href: "/mais/cartoes", label: "Ver cartões" },
  future_income_overdue: { href: "/mais/entradas-futuras", label: "Ver entradas futuras" },
  uncategorized_movements: { href: "/movimentos/categorizar", label: "Categorizar" },
};

export function CriticalAlertBanner({ alert }: { alert: Alert }) {
  const action = ACTIONS[alert.type] ?? { href: "/mais/alertas", label: "Ver alertas" };
  return (
    <section
      role="alert"
      data-testid="critical-alert-banner"
      className="flex min-w-0 flex-col gap-3 rounded-lg border border-destructive/30 bg-destructive/10 p-4 text-destructive sm:flex-row sm:items-center sm:justify-between"
    >
      <div className="flex min-w-0 items-start gap-2.5">
        <AlertTriangle className="mt-0.5 size-5 shrink-0" aria-hidden="true" />
        <div className="min-w-0 space-y-0.5">
          <p className="break-words text-sm font-bold">{alert.title}</p>
          <p className="break-words text-xs text-foreground">{alert.body}</p>
        </div>
      </div>
      <Link
        href={action.href}
        className="inline-flex h-11 shrink-0 items-center justify-center gap-1.5 rounded-md border border-destructive/40 bg-card px-4 text-sm font-semibold text-destructive transition-colors hover:bg-destructive/10"
      >
        {action.label}
        <ArrowRight className="size-4" aria-hidden="true" />
      </Link>
    </section>
  );
}
