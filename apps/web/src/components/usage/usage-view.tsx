import type { LLMUsageSummary } from "@/lib/types";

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

export function UsageView({ summary }: { summary: LLMUsageSummary }) {
  return (
    <div className="space-y-4 px-4 py-5" data-testid="usage-view">
      <div className="space-y-1">
        <h1 className="text-lg font-semibold">Uso do assistente</h1>
        <p className="text-xs text-muted-foreground">
          Consumo do agente em {monthLabel(summary.month)}. Sem cobrança na v1.
        </p>
      </div>

      <dl
        className="grid grid-cols-2 gap-3 rounded-xl border bg-card p-4"
        data-testid="usage-summary"
      >
        <div>
          <dt className="text-[11px] text-muted-foreground">Chamadas</dt>
          <dd className="text-lg font-semibold tabular-nums" data-testid="usage-calls">
            {integer.format(summary.calls)}
          </dd>
        </div>
        <div>
          <dt className="text-[11px] text-muted-foreground">Custo estimado</dt>
          <dd className="text-lg font-semibold tabular-nums" data-testid="usage-cost">
            {usd.format(summary.cost_usd)}
          </dd>
        </div>
        <div>
          <dt className="text-[11px] text-muted-foreground">Tokens de entrada</dt>
          <dd className="text-sm font-semibold tabular-nums" data-testid="usage-input-tokens">
            {integer.format(summary.input_tokens)}
          </dd>
        </div>
        <div>
          <dt className="text-[11px] text-muted-foreground">Tokens de saída</dt>
          <dd className="text-sm font-semibold tabular-nums" data-testid="usage-output-tokens">
            {integer.format(summary.output_tokens)}
          </dd>
        </div>
      </dl>

      <p className="rounded-xl border border-dashed p-3 text-xs text-muted-foreground">
        O assistente aceita até 20 mensagens por hora por usuário (limite configurável por
        <code className="mx-1 rounded bg-muted px-1 py-0.5">CHAT_RATE_LIMIT_PER_HOUR</code>
        no servidor). O custo é estimado pelo uso informado pelo OpenRouter.
      </p>
    </div>
  );
}
