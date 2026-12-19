import type { LLMUsageSummary } from "@/lib/types";
import { formatDateBR } from "@/lib/format";
import { PageHeader } from "@/components/shell/page-header";

const usd = new Intl.NumberFormat("pt-BR", {
  style: "currency",
  currency: "USD",
  minimumFractionDigits: 4,
  maximumFractionDigits: 4,
});

const integer = new Intl.NumberFormat("pt-BR");

function monthLabel(month: string): string {
  const d = new Date(`${month}-02T12:00:00Z`);
  if (Number.isNaN(d.getTime())) return month;
  return new Intl.DateTimeFormat("pt-BR", {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(d);
}

export function UsageView({
  summary,
  rateLimit,
  isOwner,
}: {
  summary: LLMUsageSummary;
  rateLimit: { used: number; limit: number };
  isOwner: boolean;
}) {
  const limit = Math.max(1, rateLimit.limit);
  const pct = Math.min(100, Math.round((rateLimit.used / limit) * 100));
  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8" data-testid="usage-view">
      <PageHeader
        eyebrow="Assistente"
        title="Uso do assistente"
        description={`Seu uso do agente em ${monthLabel(summary.month)}. Sem cobrança na v1.`}
      />

      <section
        className="space-y-3 rounded-lg border bg-card p-4 shadow-card dark:shadow-none"
        aria-labelledby="usage-hour-title"
      >
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 id="usage-hour-title" className="text-sm font-semibold">
            Mensagens nesta hora
          </h2>
          <span className="text-xs text-muted-foreground">janela de 60 minutos</span>
        </div>
        <p className="text-lg font-semibold tabular-nums" data-testid="usage-rate-limit">
          {rateLimit.used} de {limit} mensagens nesta hora
        </p>
        <div
          className="h-2 w-full overflow-hidden rounded-full bg-muted"
          role="progressbar"
          aria-label="Mensagens usadas nesta hora"
          aria-valuemin={0}
          aria-valuemax={limit}
          aria-valuenow={rateLimit.used}
        >
          <div className="h-full rounded-full bg-brand" style={{ width: `${pct}%` }} />
        </div>
        <p className="text-xs text-muted-foreground">
          O limite é renovado a cada hora. Em breve mais capacidade para a família toda.
        </p>
      </section>

      <h2 className="text-sm font-semibold">Mês de {monthLabel(summary.month)}</h2>
      <dl
        className="grid grid-cols-2 gap-3 rounded-lg border bg-card p-4 shadow-card dark:shadow-none"
        data-testid="usage-summary"
      >
        <div>
          <dt className="text-xs text-muted-foreground">Mensagens no mês</dt>
          <dd className="text-lg font-semibold tabular-nums" data-testid="usage-calls">
            {integer.format(summary.calls)}
          </dd>
        </div>
        <div>
          <dt className="text-xs text-muted-foreground">Mensagens hoje</dt>
          <dd className="text-lg font-semibold tabular-nums" data-testid="usage-today-calls">
            {integer.format(summary.today.calls)}
          </dd>
        </div>
        <div className="col-span-2 text-xs text-muted-foreground">
          Hoje: {formatDateBR(summary.today.date)}
        </div>
      </dl>

      {isOwner && (
        <details className="rounded-lg border bg-card p-4 shadow-card dark:shadow-none" data-testid="usage-admin">
          <summary className="cursor-pointer text-sm font-semibold text-brand-text">
            Detalhes técnicos (admin)
          </summary>
          <div className="mt-3 space-y-4">
            <p className="text-xs text-muted-foreground">
              Provedor: OpenRouter · variáveis: <code>OPENROUTER_API_KEY</code>,{" "}
              <code>OPENROUTER_MODEL</code>, <code>OPENROUTER_MODEL_FALLBACKS</code>,{" "}
              <code>CHAT_RATE_LIMIT_PER_HOUR</code>. Os valores das chaves nunca são exibidos.
            </p>
            <section className="space-y-2" data-testid="usage-today">
              <h3 className="text-sm font-semibold">Hoje</h3>
              <dl className="grid grid-cols-2 gap-3">
                <div>
                  <dt className="text-xs text-muted-foreground">Chamadas hoje</dt>
                  <dd className="text-sm font-semibold tabular-nums" data-testid="usage-today-calls-detail">
                    {integer.format(summary.today.calls)}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Custo hoje</dt>
                  <dd className="text-sm font-semibold tabular-nums" data-testid="usage-today-cost">
                    {usd.format(summary.today.cost_usd)}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Tokens de entrada hoje</dt>
                  <dd className="text-sm font-semibold tabular-nums" data-testid="usage-today-input-tokens">
                    {integer.format(summary.today.input_tokens)}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs text-muted-foreground">Tokens de saída hoje</dt>
                  <dd className="text-sm font-semibold tabular-nums" data-testid="usage-today-output-tokens">
                    {integer.format(summary.today.output_tokens)}
                  </dd>
                </div>
              </dl>
            </section>
            <dl className="grid grid-cols-2 gap-3" data-testid="usage-summary-detail">
              <div>
                <dt className="text-xs text-muted-foreground">Custo estimado no mês</dt>
                <dd className="text-sm font-semibold tabular-nums" data-testid="usage-cost">
                  {usd.format(summary.cost_usd)}
                </dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Tokens de entrada no mês</dt>
                <dd className="text-sm font-semibold tabular-nums" data-testid="usage-input-tokens">
                  {integer.format(summary.input_tokens)}
                </dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">Tokens de saída no mês</dt>
                <dd className="text-sm font-semibold tabular-nums" data-testid="usage-output-tokens">
                  {integer.format(summary.output_tokens)}
                </dd>
              </div>
            </dl>
          </div>
        </details>
      )}
    </div>
  );
}
