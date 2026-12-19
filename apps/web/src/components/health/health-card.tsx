import Link from "next/link";
import { Activity, ChevronDown, ChevronRight, Info, MinusCircle } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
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
        className="min-w-0 space-y-2 rounded-lg border border-dashed bg-card p-5 shadow-card dark:shadow-none"
        data-testid="health-score"
      >
        <div className="flex min-w-0 items-center gap-2">
          <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text">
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
        <div className="flex flex-wrap gap-x-4 gap-y-1 pt-1">
          <Link href="/mais/dividas" className="text-xs font-semibold text-brand-text hover:underline">
            Cadastre suas dívidas para calcular
          </Link>
          <Link href="/movimentos" className="text-xs font-semibold text-brand-text hover:underline">
            Registre despesas
          </Link>
        </div>
      </section>
    );
  }

  const score = health.score;
  const band = health.band ?? "";
  const bandLabel = bandLabels[band] ?? band;
  const bandCls = bandClasses[band] ?? "bg-muted text-muted-foreground";
  const barCls = barClasses[band] ?? "bg-brand";
  const components = health.components ?? [];
  const validComponents = components.filter((c) => c.has_data !== false);
  const noDataCount = components.length - validComponents.length;
  const lowest = validComponents.reduce<(typeof validComponents)[number] | undefined>(
    (min, c) => (!min || c.score < min.score ? c : min),
    undefined,
  );

  return (
    <section
      id="saude"
      className="min-w-0 scroll-mt-4 space-y-3 rounded-lg border bg-card p-5 shadow-card dark:shadow-none"
      data-testid="health-score"
    >
      <div className="flex min-w-0 flex-wrap items-start justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2">
          <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text">
            <Activity className="size-4" aria-hidden="true" />
          </span>
          <div className="min-w-0">
            <h2 className="font-display text-base font-bold">Saúde financeira</h2>
            <p className="text-xs text-muted-foreground">
              <span className="text-2xl font-bold text-foreground tabular-nums">{score}</span>
              <span className="text-muted-foreground">/100</span>
            </p>
          </div>
        </div>
        <span
          aria-label={`Faixa de saúde: ${bandLabel}`}
          className={`shrink-0 rounded-full px-2.5 py-1 text-xs font-semibold whitespace-nowrap ${bandCls}`}
        >
          {bandLabel}
        </span>
      </div>

      <div className="h-2 w-full overflow-hidden rounded-full bg-muted" aria-hidden="true">
        <div className={`h-full rounded-full ${barCls}`} style={{ width: `${score}%` }} />
      </div>

      {lowest && (
        <p className="text-sm text-foreground">
          O que mais pesa:{" "}
          <span className="font-semibold">{lowest.label}</span>{" "}
          <span className="text-muted-foreground">({lowest.score}/100)</span>
        </p>
      )}

      {components.length > 0 && (
        <details className="group min-w-0">
          <summary className="flex w-fit cursor-pointer list-none items-center gap-1 rounded-md py-1 text-xs font-semibold text-brand-text hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 [&::-webkit-details-marker]:hidden">
            <span>
              {noDataCount > 0 ? `Ver detalhes (${noDataCount} sem dados)` : "Ver detalhes"}
            </span>
            <ChevronDown
              className="size-4 transition-transform group-open:rotate-180"
              aria-hidden="true"
            />
          </summary>
          <ul className="mt-2 space-y-3">
            {components.map((c) => {
              const hasData = c.has_data !== false;
              const cta =
                c.key === "comprometimento_renda" || c.key === "peso_dividas"
                  ? { href: "/mais/dividas", label: "Cadastre suas dívidas para calcular" }
                  : { href: "/movimentos", label: "Registre despesas para calcular" };
              return (
                <li key={c.key} className="space-y-1">
                  <div className="flex min-w-0 items-start justify-between gap-2 text-xs">
                    <span className="inline-flex min-w-0 items-center gap-1.5">
                      <span
                        title={c.explanation}
                        aria-label={c.explanation}
                        className="inline-flex shrink-0 text-muted-foreground"
                      >
                        <Info className="size-3.5" aria-hidden="true" />
                      </span>
                      <span className="min-w-0 break-words font-medium">{c.label}</span>
                    </span>
                    <span
                      aria-label={hasData ? undefined : "Componente sem dados"}
                      className="shrink-0 tabular-nums text-muted-foreground whitespace-nowrap"
                    >
                      {hasData ? `${c.score}/100` : "Sem dados"}
                    </span>
                  </div>
                  {hasData ? (
                    <>
                      <div className="h-1 w-full overflow-hidden rounded-full bg-muted">
                        <div
                          className="h-full rounded-full bg-brand/70"
                          style={{ width: `${c.score}%` }}
                        />
                      </div>
                      <p className="text-xs text-muted-foreground">{c.explanation}</p>
                    </>
                  ) : (
                    <div className="space-y-1 rounded-md border border-dashed px-2.5 py-2">
                      <p className="flex items-start gap-1.5 text-xs text-muted-foreground">
                        <MinusCircle className="mt-0.5 size-3 shrink-0" aria-hidden="true" />
                        {c.explanation}
                      </p>
                      <Link
                        href={cta.href}
                        className="inline-flex text-xs font-semibold text-brand-text hover:underline"
                      >
                        {cta.label}
                      </Link>
                    </div>
                  )}
                </li>
              );
            })}
          </ul>
        </details>
      )}

      <div className="flex flex-wrap items-center gap-3">
        <Link
          href="/agente"
          className={buttonVariants({ variant: "secondary", size: "default", className: "min-h-11" })}
        >
          Como melhorar
        </Link>
        <Link
          href="/mais/alertas"
          className="inline-flex items-center gap-0.5 text-xs font-medium text-brand-text hover:underline"
        >
          Ver alertas da casa <ChevronRight className="size-3" aria-hidden="true" />
        </Link>
      </div>
    </section>
  );
}
