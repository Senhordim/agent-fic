"use client";

import { useState } from "react";
import Link from "next/link";
import { CalendarClock } from "lucide-react";
import type { Cashflow } from "@/lib/types";
import { formatBRL, formatDateBR, formatDateShort } from "@/lib/format";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

const WIDTH = 320;
const HEIGHT = 132;
const PAD_X = 8;
const PAD_TOP = 12;
const PAD_BOTTOM = 114;

function negativeNotice(cashflow: Cashflow): string | null {
  const first = cashflow.first_negative_date;
  if (!first) return null;
  if (cashflow.starting_balance_cents < 0 || first <= cashflow.from) {
    return "Seu saldo está negativo";
  }
  return `Seu saldo pode ficar negativo em ${formatDateBR(first)}`;
}

export function ProjectionCard({
  cashflow,
  suppressNegativeNotice = false,
}: {
  cashflow: Cashflow;
  suppressNegativeNotice?: boolean;
}) {
  const [activeEvent, setActiveEvent] = useState<number | null>(null);

  const events = cashflow.events;
  const buckets = cashflow.buckets;
  const notice = suppressNegativeNotice ? null : negativeNotice(cashflow);
  const empty = events.length === 0;

  const values = buckets.map((b) => b.balance_cents);
  const minValue = Math.min(0, cashflow.starting_balance_cents, ...values);
  const maxValue = Math.max(0, cashflow.starting_balance_cents, ...values);
  const span = maxValue - minValue || 1;
  const yMin = minValue - span * 0.08;
  const yMax = maxValue + span * 0.08;
  const ySpan = yMax - yMin || 1;

  const xFor = (index: number) =>
    buckets.length <= 1
      ? (PAD_X + (WIDTH - PAD_X)) / 2
      : PAD_X + (index / (buckets.length - 1)) * (WIDTH - PAD_X * 2);
  const yFor = (value: number) =>
    PAD_TOP + ((yMax - value) / ySpan) * (PAD_BOTTOM - PAD_TOP);

  const points = buckets.map((b, index) => ({
    ...b,
    x: xFor(index),
    y: yFor(b.balance_cents),
  }));
  const linePath = points
    .map((p, index) => `${index === 0 ? "M" : "L"}${p.x.toFixed(1)} ${p.y.toFixed(1)}`)
    .join(" ");
  const zeroY = yFor(0);

  const dateIndex = new Map(buckets.map((b, index) => [b.date, index]));
  const eventCounts = new Map<string, number>();
  for (const e of events) {
    eventCounts.set(e.date, (eventCounts.get(e.date) ?? 0) + 1);
  }
  const seenPerDate = new Map<string, number>();
  const positionedEvents = events.map((e, index) => {
    const bucketIndex = dateIndex.get(e.date) ?? 0;
    const positionInDay = seenPerDate.get(e.date) ?? 0;
    seenPerDate.set(e.date, positionInDay + 1);
    const totalInDay = eventCounts.get(e.date) ?? 1;
    const offsetX = (positionInDay - (totalInDay - 1) / 2) * 7;
    const bucket = buckets[bucketIndex];
    return {
      ...e,
      index,
      x: xFor(bucketIndex) + offsetX,
      y: yFor(bucket?.balance_cents ?? cashflow.starting_balance_cents),
    };
  });
  const active = activeEvent === null ? null : positionedEvents[activeEvent];

  const axisIndexes = buckets.length
    ? [0, Math.floor((buckets.length - 1) / 2), buckets.length - 1]
    : [];

  return (
    <section
      className="flex h-full min-w-0 flex-col gap-3 rounded-lg border bg-card p-5 shadow-card dark:shadow-none"
      data-testid="projection-card"
    >
      <div className="min-w-0">
        <div className="flex min-w-0 items-center gap-2">
          <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text">
            <CalendarClock className="size-4" aria-hidden="true" />
          </span>
          <h2 className="min-w-0 font-display text-base font-bold">Próximos {cashflow.days} dias</h2>
        </div>
        <p className="mt-0.5 pl-11 text-[11px] text-muted-foreground">
          compromissos conhecidos
        </p>
      </div>

      {notice && (
        <p
          data-testid="projection-negative-alert"
          className="rounded-md bg-destructive/10 px-3 py-2 text-xs font-medium text-destructive"
        >
          {notice}
        </p>
      )}

      {empty ? (
        <div className="flex flex-col items-start gap-3 rounded-lg border border-dashed p-4">
          <p className="text-sm text-muted-foreground">
            Cadastre salário e contas fixas para prever seu mês
          </p>
          <Link
            href="/mais/entradas-futuras"
            className={buttonVariants({ variant: "default", size: "default" })}
          >
            Cadastrar entradas futuras
          </Link>
        </div>
      ) : (
        <>
          <div className="grid grid-cols-2 gap-3">
            <div className="min-w-0 rounded-md bg-muted/60 p-3">
              <p className="text-[11px] text-muted-foreground">Saldo inicial</p>
              <p className="break-words text-xs font-semibold tabular-nums sm:text-sm">
                {formatBRL(cashflow.starting_balance_cents)}
              </p>
            </div>
            <div className="min-w-0 rounded-md bg-muted/60 p-3">
              <p className="text-[11px] text-muted-foreground">Saldo final</p>
              <p className="break-words text-xs font-semibold tabular-nums sm:text-sm">
                {formatBRL(cashflow.ending_balance_cents)}
              </p>
            </div>
          </div>

          <div className="relative min-w-0">
            <svg
              viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
              className="h-auto w-full overflow-visible"
              role="img"
              aria-label={`Gráfico de linha do saldo projetado nos próximos ${cashflow.days} dias`}
            >
              <line
                x1={PAD_X}
                x2={WIDTH - PAD_X}
                y1={zeroY}
                y2={zeroY}
                className="stroke-muted-foreground/60"
                strokeWidth="1"
                strokeDasharray="4 4"
              />
              <text
                x={PAD_X}
                y={Math.max(9, Math.min(HEIGHT - 4, zeroY - 4))}
                className="fill-muted-foreground text-[8px]"
              >
                R$ 0
              </text>

              {points.length > 1 && (
                <path
                  d={linePath}
                  fill="none"
                  strokeWidth="2.5"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  className="stroke-brand"
                />
              )}
              {points.length === 1 && (
                <circle cx={points[0].x} cy={points[0].y} r="3" className="fill-brand" />
              )}

              {positionedEvents.map((e) => {
                const isIncome = e.counts_as === "income";
                const label = `${e.description}: ${
                  isIncome ? "entrada" : "saída"
                } de ${formatBRL(e.amount_cents)} em ${formatDateBR(e.date)}`;
                return (
                  <g
                    key={`${e.date}-${e.type}-${e.index}`}
                    tabIndex={0}
                    role="img"
                    aria-label={label}
                    onMouseEnter={() => setActiveEvent(e.index)}
                    onMouseLeave={() => setActiveEvent(null)}
                    onFocus={() => setActiveEvent(e.index)}
                    onBlur={() => setActiveEvent(null)}
                    className="cursor-pointer outline-none"
                  >
                    <circle cx={e.x} cy={e.y} r="12" className="fill-transparent" />
                    {isIncome ? (
                      <circle
                        cx={e.x}
                        cy={e.y}
                        r="4.5"
                        className="fill-brand stroke-card"
                        strokeWidth="1.5"
                      />
                    ) : (
                      <rect
                        x={e.x - 4}
                        y={e.y - 4}
                        width="8"
                        height="8"
                        transform={`rotate(45 ${e.x} ${e.y})`}
                        className="fill-destructive stroke-card"
                        strokeWidth="1.5"
                      />
                    )}
                  </g>
                );
              })}
            </svg>

            {active && (
              <div
                role="tooltip"
                className="pointer-events-none absolute z-10 w-max max-w-[220px] -translate-x-1/2 -translate-y-full rounded-md border bg-popover px-2.5 py-1.5 text-[11px] text-popover-foreground shadow-card"
                style={{
                  left: `${Math.min(78, Math.max(22, (active.x / WIDTH) * 100))}%`,
                  top: `${Math.max(30, (active.y / HEIGHT) * 100)}%`,
                }}
              >
                <p className="font-semibold">{active.description}</p>
                <p className="text-muted-foreground">{formatDateBR(active.date)}</p>
                <p
                  className={cn(
                    "font-semibold tabular-nums",
                    active.counts_as === "income" ? "text-brand-text" : "text-destructive",
                  )}
                >
                  {active.counts_as === "income" ? "Entrada + " : "Saída - "}
                  {formatBRL(active.amount_cents)}
                </p>
              </div>
            )}

            {axisIndexes.length > 0 && (
              <div className="flex justify-between px-1 text-[10px] text-muted-foreground">
                {axisIndexes.map((index, i) => (
                  <span key={`${index}-${i}`}>{formatDateShort(buckets[index].date)}</span>
                ))}
              </div>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-muted-foreground">
            <span className="inline-flex items-center gap-1.5">
              <span className="size-2 rounded-full bg-brand" aria-hidden="true" /> Entrada
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span className="size-2 rotate-45 bg-destructive" aria-hidden="true" /> Saída
            </span>
            <span>Linha tracejada: R$ 0,00</span>
          </div>

          <p className="text-xs text-muted-foreground">
            Menor saldo:{" "}
            <span className="font-medium text-foreground">
              {formatBRL(cashflow.lowest_balance_cents)}
            </span>{" "}
            em {formatDateBR(cashflow.lowest_balance_date)}
          </p>

          <ul className="sr-only" aria-label="Eventos da projeção">
            {events.map((e, index) => (
              <li key={`${e.date}-${e.type}-${index}`}>
                {formatDateBR(e.date)} — {e.description} —{" "}
                {e.counts_as === "income" ? "Entrada" : "Saída"} de {formatBRL(e.amount_cents)}
              </li>
            ))}
          </ul>
        </>
      )}
    </section>
  );
}
