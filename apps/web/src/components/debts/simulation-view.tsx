"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { ChevronLeft } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ApiError, browserApi } from "@/lib/api";
import { formatBRL, parseBRLToCents } from "@/lib/format";
import type { SimStrategyResult, SimulateResponse } from "@/lib/types";

const labels: Record<string, string> = {
  avalanche: "Avalanche",
  snowball: "Snowball",
  custom: "Ordem personalizada",
};

function StrategyCard({
  keyName,
  result,
  nameOf,
}: {
  keyName: string;
  result: SimStrategyResult;
  nameOf: (id: string) => string;
}) {
  return (
    <article
      data-testid={`strategy-${keyName}`}
      className="space-y-2 rounded-lg border bg-card shadow-card dark:shadow-none p-4"
    >
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-sm font-semibold">{labels[keyName] ?? keyName}</h2>
        {!result.unpayable && (
          <span className="text-xs text-muted-foreground">
            {result.months} {result.months === 1 ? "mês" : "meses"}
          </span>
        )}
      </div>
      {result.unpayable && (
        <p className="text-xs font-medium text-destructive">
          Não quita em 600 meses com esses pagamentos.
        </p>
      )}
      <dl className="grid grid-cols-2 gap-2 text-xs">
        <div>
          <dt className="text-muted-foreground">Juros totais</dt>
          <dd className="font-medium tabular-nums">{formatBRL(result.total_interest_cents)}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Total pago</dt>
          <dd className="font-medium tabular-nums">{formatBRL(result.total_paid_cents)}</dd>
        </div>
      </dl>
      <p className="text-xs text-muted-foreground">
        Ordem:{" "}
        <span className="font-medium text-foreground">
          {result.order.length > 0 ? result.order.map(nameOf).join(" → ") : "—"}
        </span>
      </p>
    </article>
  );
}

export function SimulationView({ debts }: { debts: { id: string; name: string }[] }) {
  const [extra, setExtra] = useState("0,00");
  const [result, setResult] = useState<SimulateResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const nameOf = (id: string) => debts.find((d) => d.id === id)?.name ?? id;

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const cents = extra.trim() === "" ? 0 : parseBRLToCents(extra);
    if (cents === null || cents < 0) {
      setError("Informe um aporte mensal válido.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const res = await browserApi<SimulateResponse>("/v1/debt-strategies/simulate", {
        method: "POST",
        body: JSON.stringify({ strategy: "avalanche", extra_monthly_cents: cents }),
      });
      setResult(res);
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.",
      );
    } finally {
      setLoading(false);
    }
  }

  const strategyKeys = result
    ? (["avalanche", "snowball", "custom"] as const).filter(
        (k) => result.strategies[k] !== undefined,
      )
    : [];

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <div className="space-y-1">
        <Link
          href="/mais/dividas"
          className="inline-flex items-center gap-0.5 text-xs text-muted-foreground"
        >
          <ChevronLeft className="size-3.5" aria-hidden="true" /> Dívidas
        </Link>
        <h1 className="text-lg font-semibold md:text-2xl">Simular quitação</h1>
        <p className="text-xs text-muted-foreground">
          Compare estratégias mês a mês e veja quantos meses e quanto de juros cada uma custa.
        </p>
      </div>

      {debts.length === 0 ? (
        <p className="rounded-xl border border-dashed p-4 text-sm text-muted-foreground">
          Nenhuma dívida ativa para simular. Cadastre uma dívida em “Dívidas”.
        </p>
      ) : (
        <>
          <form onSubmit={onSubmit} className="space-y-3 rounded-lg border bg-card shadow-card dark:shadow-none p-4">
            <div className="space-y-1.5">
              <Label htmlFor="sim-extra">Aporte extra mensal</Label>
              <Input
                id="sim-extra"
                inputMode="decimal"
                placeholder="0,00"
                className="h-11"
                value={extra}
                onChange={(e) => setExtra(e.target.value)}
              />
              <p className="text-[11px] text-muted-foreground">
                Valor adicional que você consegue pagar por mês além das parcelas mínimas.
              </p>
            </div>
            <p aria-live="polite" className="min-h-5 text-sm text-destructive">
              {error}
            </p>
            <Button type="submit" className="h-11 w-full" disabled={loading}>
              {loading ? "Simulando..." : "Simular"}
            </Button>
          </form>

          {result && (
            <div className="space-y-3">
              {result.alert && (
                <p className="rounded-lg bg-amber-soft px-3 py-2 text-xs font-medium text-amber-foreground">
                  {result.alert}
                </p>
              )}
              {result.assumptions.includes("taxa_ausente") && (
                <p className="rounded-lg bg-muted px-3 py-2 text-xs text-muted-foreground">
                  Há dívidas sem taxa de juros informada; elas foram tratadas como 0% ao mês.
                </p>
              )}
              <p
                data-testid="best-option"
                className="rounded-lg bg-muted px-3 py-2 text-sm"
              >
                Melhor opção:{" "}
                <span className="font-semibold">
                  {labels[result.comparison.best_by_total_interest] ?? result.comparison.best_by_total_interest}
                </span>
                {result.comparison.interest_saved_cents > 0 && (
                  <> — economiza {formatBRL(result.comparison.interest_saved_cents)} em juros</>
                )}
              </p>

              {strategyKeys.map((k) => {
                const strat = result.strategies[k];
                if (!strat) return null;
                return <StrategyCard key={k} keyName={k} result={strat} nameOf={nameOf} />;
              })}
            </div>
          )}
        </>
      )}
    </div>
  );
}
