import type { HealthScore } from "@/lib/types";

const bandLabels: Record<string, string> = {
  saudavel: "Saudável",
  atencao: "Atenção",
  critico: "Crítico",
};

const bandClasses: Record<string, string> = {
  saudavel: "bg-emerald-100 text-emerald-700",
  atencao: "bg-amber-100 text-amber-800",
  critico: "bg-red-100 text-red-700",
};

export function HealthCard({ health }: { health: HealthScore }) {
  if (health.status !== "ok" || health.score === undefined) {
    return (
      <section
        className="rounded-xl border border-dashed bg-card p-4"
        data-testid="health-score"
      >
        <h2 className="text-sm font-semibold">Saúde financeira</h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Ainda não há dados suficientes para calcular a saúde financeira.
        </p>
        {health.missing && health.missing.length > 0 && (
          <p className="mt-1 text-xs text-muted-foreground">{health.missing.join(" ")}</p>
        )}
      </section>
    );
  }

  const score = health.score;
  const band = health.band ?? "";
  const bandLabel = bandLabels[band] ?? band;
  const bandCls = bandClasses[band] ?? "bg-muted text-muted-foreground";

  return (
    <section className="space-y-3 rounded-xl border bg-card p-4" data-testid="health-score">
      <div className="flex items-start justify-between gap-2">
        <div>
          <h2 className="text-sm font-semibold">Saúde financeira</h2>
          <p className="text-xs text-muted-foreground">
            <span className="text-2xl font-semibold text-foreground tabular-nums">{score}</span>
            <span className="text-muted-foreground">/100</span>
          </p>
        </div>
        <span className={`rounded-full px-2 py-0.5 text-[11px] font-semibold ${bandCls}`}>
          {bandLabel}
        </span>
      </div>

      <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
        <div className="h-full rounded-full bg-primary" style={{ width: `${score}%` }} />
      </div>

      {health.components && (
        <ul className="space-y-2">
          {health.components.map((c) => (
            <li key={c.key} className="space-y-0.5">
              <div className="flex items-center justify-between gap-2 text-xs">
                <span className="font-medium">{c.label}</span>
                <span className="tabular-nums text-muted-foreground">
                  {c.score}/100 · peso {c.weight}
                </span>
              </div>
              <p className="text-[11px] text-muted-foreground">{c.explanation}</p>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
