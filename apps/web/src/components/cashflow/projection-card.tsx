import { CalendarClock } from "lucide-react";
import type { Cashflow } from "@/lib/types";
import { formatBRL, formatDateBR, formatDateShort } from "@/lib/format";
import { cn } from "@/lib/utils";

export function ProjectionCard({ cashflow }: { cashflow: Cashflow }) {
  const events = cashflow.events.slice(0, 5);
  const buckets = cashflow.buckets;
  const maxAbs = Math.max(1, ...buckets.map((b) => Math.abs(b.balance_cents)));

  return (
    <section
      className="flex h-full flex-col gap-3 rounded-lg border bg-card p-5 shadow-card dark:shadow-none"
      data-testid="projection-card"
    >
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <span className="flex size-9 items-center justify-center rounded-full bg-brand-soft text-brand-text">
            <CalendarClock className="size-4" aria-hidden="true" />
          </span>
          <h2 className="font-display text-base font-bold">Próximos {cashflow.days} dias</h2>
        </div>
        <span className="rounded-full bg-muted px-2 py-0.5 text-[11px] text-muted-foreground">
          compromissos conhecidos
        </span>
      </div>

      <div className="grid grid-cols-2 gap-3">
        <div className="rounded-md bg-muted/60 p-3">
          <p className="text-[11px] text-muted-foreground">Saldo inicial</p>
          <p className="text-sm font-semibold tabular-nums">
            {formatBRL(cashflow.starting_balance_cents)}
          </p>
        </div>
        <div className="rounded-md bg-muted/60 p-3">
          <p className="text-[11px] text-muted-foreground">Saldo final</p>
          <p className="text-sm font-semibold tabular-nums">
            {formatBRL(cashflow.ending_balance_cents)}
          </p>
        </div>
      </div>

      {buckets.length > 0 && (
        <div className="flex h-16 items-end gap-px" aria-hidden="true">
          {buckets.map((b, i) => {
            const pct = Math.max(4, Math.round((Math.abs(b.balance_cents) / maxAbs) * 100));
            return (
              <div
                key={`${b.date}-${i}`}
                className={cn(
                  "min-w-0 flex-1 rounded-t-sm",
                  b.balance_cents < 0 ? "bg-destructive" : "bg-brand/70",
                )}
                style={{ height: `${pct}%` }}
              />
            );
          })}
        </div>
      )}

      <p className="text-xs text-muted-foreground">
        Menor saldo:{" "}
        <span className="font-medium text-foreground">
          {formatBRL(cashflow.lowest_balance_cents)}
        </span>{" "}
        em {formatDateBR(cashflow.lowest_balance_date)}
      </p>

      {cashflow.first_negative_date && (
        <p className="rounded-md bg-destructive/10 px-3 py-2 text-xs font-medium text-destructive">
          Saldo pode ficar negativo em {formatDateBR(cashflow.first_negative_date)}
        </p>
      )}

      {events.length === 0 ? (
        <p className="text-xs text-muted-foreground">
          Sem compromissos conhecidos no período.
        </p>
      ) : (
        <ul className="divide-y rounded-md border">
          {events.map((e, idx) => (
            <li
              key={`${e.date}-${e.type}-${idx}`}
              className="flex items-center justify-between gap-2 px-3 py-2"
            >
              <div className="min-w-0">
                <p className="truncate text-xs font-medium">{e.description}</p>
                <p className="text-[11px] text-muted-foreground">{formatDateShort(e.date)}</p>
              </div>
              <span
                className={cn(
                  "shrink-0 text-xs font-semibold tabular-nums",
                  e.counts_as === "income" ? "text-brand" : "text-destructive",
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
