import type { Cashflow } from "@/lib/types";
import { formatBRL, formatDateBR, formatDateShort } from "@/lib/format";
import { cn } from "@/lib/utils";

export function ProjectionCard({ cashflow }: { cashflow: Cashflow }) {
  const events = cashflow.events.slice(0, 5);
  return (
    <section className="space-y-3 rounded-xl border bg-card p-4" data-testid="projection-card">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-sm font-semibold">Próximos {cashflow.days} dias</h2>
        <span className="text-[11px] text-muted-foreground">compromissos conhecidos</span>
      </div>

      <div className="grid grid-cols-2 gap-2">
        <div>
          <p className="text-[11px] text-muted-foreground">Saldo inicial</p>
          <p className="text-sm font-semibold tabular-nums">
            {formatBRL(cashflow.starting_balance_cents)}
          </p>
        </div>
        <div>
          <p className="text-[11px] text-muted-foreground">Saldo final</p>
          <p className="text-sm font-semibold tabular-nums">
            {formatBRL(cashflow.ending_balance_cents)}
          </p>
        </div>
      </div>

      <p className="text-xs text-muted-foreground">
        Menor saldo: <span className="font-medium text-foreground">{formatBRL(cashflow.lowest_balance_cents)}</span>{" "}
        em {formatDateBR(cashflow.lowest_balance_date)}
      </p>

      {cashflow.first_negative_date && (
        <p className="rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-red-700 dark:bg-red-950/40 dark:text-red-300">
          Saldo pode ficar negativo em {formatDateBR(cashflow.first_negative_date)}
        </p>
      )}

      {events.length === 0 ? (
        <p className="text-xs text-muted-foreground">
          Sem compromissos conhecidos no período.
        </p>
      ) : (
        <ul className="divide-y rounded-lg border">
          {events.map((e, idx) => (
            <li key={`${e.date}-${e.type}-${idx}`} className="flex items-center justify-between gap-2 px-3 py-2">
              <div className="min-w-0">
                <p className="truncate text-xs font-medium">{e.description}</p>
                <p className="text-[11px] text-muted-foreground">{formatDateShort(e.date)}</p>
              </div>
              <span
                className={cn(
                  "shrink-0 text-xs font-semibold tabular-nums",
                  e.counts_as === "income" ? "text-emerald-600" : "text-foreground",
                )}
              >
                {e.counts_as === "income" ? "+ " : "- "}
                {formatBRL(e.amount_cents)}
              </span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
