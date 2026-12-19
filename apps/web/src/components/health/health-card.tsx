import Link from "next/link";
import { Activity, ChevronRight } from "lucide-react";
import type { HealthScore } from "@/lib/types";

const bandLabels: Record<string, string> = {
  saudavel: "Saudável",
  atencao: "Atenção",
  critico: "Crítico",
};

const bandClasses: Record<string, string> = {
  saudavel: "bg-brand-soft text-brand-text",
  atencao: "bg-amber-soft text-amber-foreground",
  critico: "bg-destructive/10 text-destructive",
};

const barClasses: Record<string, string> = {
  saudavel: "bg-brand",
  atencao: "bg-amber",
  critico: "bg-destructive",
};

export function HealthCard({ health }: { health: HealthScore }) {
  if (health.status !== "ok" || health.score === undefined) {
    return (
      <section
        className="h-full space-y-2 rounded-lg border border-dashed bg-card p-5 shadow-card dark:shadow-none"
        data-testid="health-score"
      >
        <div className="flex items-center gap-2">
          <span className="flex size-9 items-center justify-center rounded-full bg-brand-soft text-brand-text">
            <Activity className="size-4" aria-hidden="true" />
          </span>
          <h2 className="font-display text-base font-bold">Saúde financeira</h2>
        </div>
        <p className="text-sm text-muted-foreground">
          Ainda não há dados suficientes para calcular a saúde financeira.
        </p>
        {health.missing && health.missing.length > 0 && (
          <p className="text-xs text-muted-foreground">{health.missing.join(" ")}</p>
        )}
      </section>
    );
  }

  const score = health.score;
  const band = health.band ?? "";
  const bandLabel = bandLabels[band] ?? band;
  const bandCls = bandClasses[band] ?? "bg-muted text-muted-foreground";
  const barCls = barClasses[band] ?? "bg-brand";

  return (
    <section
      className="h-full space-y-3 rounded-lg border bg-card p-5 shadow-card dark:shadow-none"
      data-testid="health-score"
    >
      <div className="flex items-start justify-between gap-2">
        <div className="flex items-center gap-2">
          <span className="flex size-9 items-center justify-center rounded-full bg-brand-soft text-brand-text">
            <Activity className="size-4" aria-hidden="true" />
          </span>
          <div>
            <h2 className="font-display text-base font-bold">Saúde financeira</h2>
            <p className="text-xs text-muted-foreground">
              <span className="text-2xl font-bold text-foreground tabular-nums">{score}</span>
              <span className="text-muted-foreground">/100</span>
            </p>
          </div>
        </div>
        <span className={`rounded-full px-2.5 py-1 text-[11px] font-semibold ${bandCls}`}>
          {bandLabel}
        </span>
      </div>

      <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
        <div className={`h-full rounded-full ${barCls}`} style={{ width: `${score}%` }} />
      </div>

      {health.components && (
        <ul className="space-y-2.5">
          {health.components.map((c) => (
            <li key={c.key} className="space-y-1">
              <div className="flex items-center justify-between gap-2 text-xs">
                <span className="font-medium">{c.label}</span>
                <span className="tabular-nums text-muted-foreground">
                  {c.score}/100 · peso {c.weight}
                </span>
              </div>
              <div className="h-1 w-full overflow-hidden rounded-full bg-muted">
                <div className="h-full rounded-full bg-brand/70" style={{ width: `${c.score}%` }} />
              </div>
              <p className="text-[11px] text-muted-foreground">{c.explanation}</p>
            </li>
          ))}
        </ul>
      )}
      <Link
        href="/mais/alertas"
        className="inline-flex items-center gap-0.5 text-xs font-medium text-brand-text hover:underline"
      >
        Ver alertas da casa <ChevronRight className="size-3" aria-hidden="true" />
      </Link>
    </section>
  );
}
