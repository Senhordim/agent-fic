import type { ReactNode } from "react";
import Link from "next/link";
import { AlertTriangle, ArrowRight, CircleAlert } from "lucide-react";
import type { ToolCallMessagePartProps } from "@assistant-ui/react";
import { Skeleton } from "@/components/ui/skeleton";
import { formatBRL, formatDateBR, formatPercent } from "@/lib/format";

type Rec = Record<string, unknown>;

function asRecord(value: unknown): Rec {
  return value && typeof value === "object" && !Array.isArray(value)
    ? (value as Rec)
    : {};
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

function num(value: unknown): number {
  return typeof value === "number" && Number.isFinite(value) ? value : 0;
}

function str(value: unknown): string {
  return typeof value === "string" ? value : "";
}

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

const severityLabels: Record<string, string> = {
  info: "Info",
  warning: "Atenção",
  critical: "Crítico",
};

const severityClasses: Record<string, string> = {
  info: "bg-muted text-muted-foreground",
  warning: "bg-amber-soft text-amber-foreground",
  critical: "bg-destructive/10 text-destructive",
};

const debtStatusLabels: Record<string, string> = {
  expected: "Prevista",
  received: "Recebida",
  cancelled: "Cancelada",
};

function ToolLoading({ testId }: { testId: string }) {
  return (
    <section
      data-testid={testId}
      className="mt-2 space-y-2 rounded-lg border bg-card shadow-card dark:shadow-none p-3"
      aria-label="Carregando dados"
    >
      <Skeleton className="h-3 w-1/3" />
      <Skeleton className="h-3 w-4/5" />
      <Skeleton className="h-3 w-2/3" />
    </section>
  );
}

function ToolError({ testId, message }: { testId: string; message: string }) {
  return (
    <section
      data-testid={testId}
      className="mt-2 flex items-start gap-2 rounded-xl border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive"
    >
      <CircleAlert className="mt-0.5 size-3.5 shrink-0" aria-hidden="true" />
      <p className="min-w-0">{message || "Não foi possível consultar estes dados."}</p>
    </section>
  );
}

function ToolFrame({
  testId,
  title,
  children,
}: {
  testId: string;
  title: string;
  children: ReactNode;
}) {
  return (
    <section
      data-testid={testId}
      className="mt-2 space-y-2 rounded-lg border bg-card shadow-card dark:shadow-none p-3 text-xs shadow-sm"
    >
      <h3 className="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">
        {title}
      </h3>
      {children}
    </section>
  );
}

function ToolState({
  props,
  testId,
  title,
  children,
}: {
  props: ToolCallMessagePartProps;
  testId: string;
  title: string;
  children: (data: Rec) => ReactNode;
}) {
  if (props.result === undefined) {
    if (props.isError) {
      return <ToolError testId={testId} message="Não foi possível consultar estes dados." />;
    }
    return <ToolLoading testId={testId} />;
  }
  if (props.isError) {
    const message = str(asRecord(props.result).error);
    return (
      <ToolError testId={testId} message={message || "Não foi possível consultar estes dados."} />
    );
  }
  const data = asRecord(props.result);
  if (typeof data.error === "string") {
    return <ToolError testId={testId} message={data.error} />;
  }
  return (
    <ToolFrame testId={testId} title={title}>
      {children(data)}
    </ToolFrame>
  );
}

function SeeMoreLink({ href, label = "Ver tudo" }: { href: string; label?: string }) {
  return (
    <Link
      href={href}
      className="inline-flex items-center gap-0.5 pt-1 text-[11px] font-medium text-brand-text"
    >
      {label}
      <ArrowRight className="size-3" aria-hidden="true" />
    </Link>
  );
}

function HealthToolCard(props: ToolCallMessagePartProps) {
  return (
    <ToolState props={props} testId="tool-health" title="Saúde financeira">
      {(d) => {
        const status = str(d.status);
        const score = typeof d.score === "number" ? d.score : null;
        const band = str(d.band);
        const components = asArray(d.components).map(asRecord);
        const missing = asArray(d.missing).filter((m): m is string => typeof m === "string");
        if (status !== "ok" || score === null) {
          return (
            <div className="space-y-1">
              <p className="text-muted-foreground">
                Ainda não há dados suficientes para calcular a saúde financeira.
              </p>
              {missing.map((m) => (
                <p key={m} className="text-[11px] text-muted-foreground">
                  {m}
                </p>
              ))}
            </div>
          );
        }
        return (
          <div className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <p>
                <span className="text-xl font-semibold tabular-nums">{score}</span>
                <span className="text-muted-foreground">/100</span>
              </p>
              <span
                className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                  bandClasses[band] ?? "bg-muted text-muted-foreground"
                }`}
              >
                {bandLabels[band] ?? band}
              </span>
            </div>
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
              <div className="h-full rounded-full bg-brand" style={{ width: `${score}%` }} />
            </div>
            {components.length > 0 && (
              <ul className="space-y-1.5">
                {components.map((c) => (
                  <li key={str(c.key)} className="space-y-0.5">
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-medium">{str(c.label)}</span>
                      <span className="tabular-nums text-muted-foreground">
                        {c.has_data === false ? "Sem dados" : `${num(c.score)}/100`}
                      </span>
                    </div>
                    <p className="text-[10px] text-muted-foreground">{str(c.explanation)}</p>
                  </li>
                ))}
              </ul>
            )}
          </div>
        );
      }}
    </ToolState>
  );
}

const strategyLabels: Record<string, string> = {
  avalanche: "Avalanche",
  snowball: "Snowball",
  custom: "Personalizada",
};

function SimulationToolCard(props: ToolCallMessagePartProps) {
  return (
    <ToolState props={props} testId="tool-simulation" title="Simulação de quitação">
      {(d) => {
        const strategies = asRecord(d.strategies);
        const keys = (["avalanche", "snowball", "custom"] as const).filter(
          (k) => strategies[k] !== undefined,
        );
        const assumptions = asArray(d.assumptions).filter(
          (a): a is string => typeof a === "string",
        );
        const alert = typeof d.alert === "string" ? d.alert : null;
        const comparison = asRecord(d.comparison);
        const extraRequested = num(d.extra_monthly_cents_requested);
        const extraUsed = num(d.extra_monthly_cents_used);
        return (
          <div className="space-y-2">
            {keys.length > 0 ? (
              <div className="overflow-x-auto">
                <table className="w-full text-left text-[11px]">
                  <thead className="text-muted-foreground">
                    <tr>
                      <th className="pb-1 font-medium">Estratégia</th>
                      <th className="pb-1 text-right font-medium">Meses</th>
                      <th className="pb-1 text-right font-medium">Juros</th>
                      <th className="pb-1 text-right font-medium">Total pago</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y">
                    {keys.map((k) => {
                      const s = asRecord(strategies[k]);
                      return (
                        <tr key={k}>
                          <td className="py-1 font-medium">{strategyLabels[k]}</td>
                          <td className="py-1 text-right tabular-nums">
                            {s.unpayable ? "Não quita" : num(s.months)}
                          </td>
                          <td className="py-1 text-right tabular-nums">
                            {formatBRL(num(s.total_interest_cents))}
                          </td>
                          <td className="py-1 text-right tabular-nums">
                            {formatBRL(num(s.total_paid_cents))}
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            ) : (
              <p className="text-muted-foreground">Nenhuma dívida ativa para simular.</p>
            )}
            <div className="space-y-0.5 text-[11px] text-muted-foreground">
              {extraRequested > 0 && (
                <p>
                  Aporte extra: solicitado {formatBRL(extraRequested)}, usado{" "}
                  {formatBRL(extraUsed)}.
                </p>
              )}
              {assumptions.map((a) => (
                <p key={a}>
                  {a === "taxa_ausente"
                    ? "Algumas dívidas não têm taxa de juros cadastrada; os juros podem estar subestimados."
                    : a}
                </p>
              ))}
              {str(comparison.best_by_total_interest) && (
                <p>
                  Melhor em juros:{" "}
                  {strategyLabels[str(comparison.best_by_total_interest)] ??
                    str(comparison.best_by_total_interest)}
                  {num(comparison.interest_saved_cents) > 0
                    ? ` · economia de ${formatBRL(num(comparison.interest_saved_cents))}`
                    : ""}
                </p>
              )}
            </div>
            {alert && (
              <p className="flex items-start gap-1.5 rounded-lg bg-amber-soft px-2 py-1.5 text-[11px] text-amber-foreground">
                <AlertTriangle className="mt-0.5 size-3 shrink-0" aria-hidden="true" />
                {alert}
              </p>
            )}
            <SeeMoreLink href="/mais/dividas/simulacao" label="Abrir simulação" />
          </div>
        );
      }}
    </ToolState>
  );
}

function CashflowToolCard(props: ToolCallMessagePartProps) {
  return (
    <ToolState props={props} testId="tool-cashflow" title="Fluxo de caixa">
      {(d) => {
        const days = num(d.days);
        const buckets = asArray(d.buckets).map(asRecord);
        const maxAbs = Math.max(
          1,
          ...buckets.map((b) => Math.abs(num(b.balance_cents))),
        );
        const firstNegative = str(d.first_negative_date);
        return (
          <div className="space-y-2">
            <div className="flex items-center justify-between gap-2 text-[11px] text-muted-foreground">
              <span>Próximos {days} dias</span>
              <span>
                Final:{" "}
                <span className="font-medium text-foreground">
                  {formatBRL(num(d.ending_balance_cents))}
                </span>
              </span>
            </div>
            {buckets.length > 0 && (
              <div className="flex h-16 items-end gap-px" aria-hidden="true">
                {buckets.map((b, i) => {
                  const bal = num(b.balance_cents);
                  const pct = Math.max(4, Math.round((Math.abs(bal) / maxAbs) * 100));
                  return (
                    <div
                      key={`${str(b.date)}-${i}`}
                      className={`min-w-0 flex-1 rounded-t-sm ${
                        bal < 0 ? "bg-destructive" : "bg-brand"
                      }`}
                      style={{ height: `${pct}%` }}
                    />
                  );
                })}
              </div>
            )}
            <p className="text-[11px] text-muted-foreground">
              Menor saldo:{" "}
              <span className="font-medium text-foreground">
                {formatBRL(num(d.lowest_balance_cents))}
              </span>{" "}
              em {formatDateBR(str(d.lowest_balance_date))}
            </p>
            {firstNegative && (
              <p className="rounded-lg bg-destructive/10 px-2 py-1.5 text-[11px] font-medium text-destructive">
                {num(d.starting_balance_cents) < 0 || firstNegative <= str(d.from)
                  ? "Seu saldo está negativo"
                  : `Seu saldo pode ficar negativo em ${formatDateBR(firstNegative)}`}
              </p>
            )}
            <SeeMoreLink href="/inicio" label="Ver projeção" />
          </div>
        );
      }}
    </ToolState>
  );
}

function SpendingToolCard(props: ToolCallMessagePartProps) {
  return (
    <ToolState props={props} testId="tool-spending" title="Gastos por categoria">
      {(d) => {
        const items = asArray(d.items).map(asRecord);
        const from = str(d.from);
        const to = str(d.to);
        return (
          <div className="space-y-2">
            <p className="text-[11px] text-muted-foreground">
              {from && to
                ? `${formatDateBR(from)} a ${formatDateBR(to)}`
                : "Período atual"}{" "}
              · Total{" "}
              <span className="font-medium text-foreground">
                {formatBRL(num(d.total_cents))}
              </span>
            </p>
            {items.length === 0 ? (
              <p className="text-muted-foreground">Nenhum gasto no período.</p>
            ) : (
              <ul className="space-y-1.5">
                {items.slice(0, 6).map((it) => {
                  const cat = asRecord(it.category);
                  const change = typeof it.change_pct === "number" ? it.change_pct : null;
                  return (
                    <li key={str(cat.id) || str(cat.name)} className="space-y-0.5">
                      <div className="flex items-center justify-between gap-2">
                        <span className="truncate font-medium">{str(cat.name)}</span>
                        <span className="shrink-0 tabular-nums">
                          {formatBRL(num(it.total_cents))}
                        </span>
                      </div>
                      <div className="flex items-center justify-between gap-2 text-[10px] text-muted-foreground">
                        <span>{formatPercent(num(it.share_pct))} do total</span>
                        <span className={change !== null && change > 0 ? "text-destructive" : ""}>
                          {change === null
                            ? "sem média anterior"
                            : `${change > 0 ? "+" : ""}${formatPercent(change)} vs média`}
                        </span>
                      </div>
                    </li>
                  );
                })}
              </ul>
            )}
            <SeeMoreLink href="/movimentos" label="Ver movimentos" />
          </div>
        );
      }}
    </ToolState>
  );
}

function ListToolCard({
  props,
  testId,
  title,
  href,
  emptyText,
  renderItem,
}: {
  props: ToolCallMessagePartProps;
  testId: string;
  title: string;
  href: string;
  emptyText: string;
  renderItem: (item: Rec, index: number) => ReactNode;
}) {
  return (
    <ToolState props={props} testId={testId} title={title}>
      {(d) => {
        const items = asArray(d.items).map(asRecord);
        const unread = typeof d.unread_count === "number" ? d.unread_count : null;
        return (
          <div className="space-y-1.5">
            {unread !== null && unread > 0 && (
              <p className="text-[11px] text-muted-foreground">{unread} não lido(s)</p>
            )}
            {items.length === 0 ? (
              <p className="text-muted-foreground">{emptyText}</p>
            ) : (
              <ul className="divide-y">
                {items.slice(0, 4).map((item, i) => (
                  <li key={str(item.id) || i} className="py-1.5 first:pt-0 last:pb-0">
                    {renderItem(item, i)}
                  </li>
                ))}
              </ul>
            )}
            <SeeMoreLink href={href} />
          </div>
        );
      }}
    </ToolState>
  );
}

function DebtsToolCard(props: ToolCallMessagePartProps) {
  return (
    <ListToolCard
      props={props}
      testId="tool-debts"
      title="Dívidas"
      href="/mais/dividas"
      emptyText="Nenhuma dívida encontrada."
      renderItem={(d) => (
        <div className="flex items-center justify-between gap-2">
          <div className="min-w-0">
            <p className="truncate font-medium">{str(d.name)}</p>
            <p className="truncate text-[10px] text-muted-foreground">
              {[str(d.creditor), str(d.status) === "settled" ? "Quitada" : "Ativa"]
                .filter(Boolean)
                .join(" · ")}
            </p>
          </div>
          <span className="shrink-0 font-semibold tabular-nums">
            {formatBRL(num(d.outstanding_balance_cents))}
          </span>
        </div>
      )}
    />
  );
}

function FutureIncomesToolCard(props: ToolCallMessagePartProps) {
  return (
    <ListToolCard
      props={props}
      testId="tool-future-incomes"
      title="Entradas futuras"
      href="/mais/entradas-futuras"
      emptyText="Nenhuma entrada futura encontrada."
      renderItem={(f) => (
        <div className="flex items-center justify-between gap-2">
          <div className="min-w-0">
            <p className="truncate font-medium">{str(f.description)}</p>
            <p className="truncate text-[10px] text-muted-foreground">
              {formatDateBR(str(f.expected_on))} ·{" "}
              {debtStatusLabels[str(f.status)] ?? str(f.status)}
            </p>
          </div>
          <span className="shrink-0 font-semibold tabular-nums">
            {formatBRL(num(f.amount_cents))}
          </span>
        </div>
      )}
    />
  );
}

function AlertsToolCard(props: ToolCallMessagePartProps) {
  return (
    <ListToolCard
      props={props}
      testId="tool-alerts"
      title="Alertas"
      href="/mais/alertas"
      emptyText="Nenhum alerta encontrado."
      renderItem={(a) => {
        const severity = str(a.severity);
        return (
          <div className="space-y-0.5">
            <div className="flex items-center justify-between gap-2">
              <p className="truncate font-medium">{str(a.title)}</p>
              <span
                className={`shrink-0 rounded-full px-1.5 py-0.5 text-[10px] font-semibold ${
                  severityClasses[severity] ?? "bg-muted text-muted-foreground"
                }`}
              >
                {severityLabels[severity] ?? severity}
              </span>
            </div>
            <p className="line-clamp-2 text-[10px] text-muted-foreground">{str(a.body)}</p>
          </div>
        );
      }}
    />
  );
}

function CardsToolCard(props: ToolCallMessagePartProps) {
  return (
    <ListToolCard
      props={props}
      testId="tool-cards"
      title="Cartões"
      href="/mais/cartoes"
      emptyText="Nenhum cartão cadastrado."
      renderItem={(c) => {
        const invoices = asArray(c.open_invoices).map(asRecord);
        return (
          <div className="space-y-0.5">
            <div className="flex items-center justify-between gap-2">
              <p className="truncate font-medium">{str(c.name)}</p>
              <span className="shrink-0 tabular-nums text-muted-foreground">
                {formatBRL(num(c.used_cents))} / {formatBRL(num(c.limit_cents))}
              </span>
            </div>
            {invoices.slice(0, 2).map((inv, i) => (
              <p key={i} className="text-[10px] text-muted-foreground">
                Fatura com vencimento {formatDateBR(str(inv.due_date))}:{" "}
                <span className="font-medium text-foreground">
                  {formatBRL(num(inv.outstanding_cents))} em aberto
                </span>
              </p>
            ))}
          </div>
        );
      }}
    />
  );
}

function PanoramaToolCard(props: ToolCallMessagePartProps) {
  return (
    <ToolState props={props} testId="tool-panorama" title="Panorama da casa">
      {(d) => {
        const summary = asRecord(d.month_summary);
        return (
          <div className="space-y-2">
            <dl className="grid grid-cols-2 gap-2">
              <div>
                <dt className="text-[10px] text-muted-foreground">Saldo em contas</dt>
                <dd className="font-semibold tabular-nums">
                  {formatBRL(num(d.balance_total_cents))}
                </dd>
              </div>
              <div>
                <dt className="text-[10px] text-muted-foreground">Dívidas ativas</dt>
                <dd className="font-semibold tabular-nums">
                  {formatBRL(num(d.debts_active_total_cents))}
                </dd>
              </div>
              <div>
                <dt className="text-[10px] text-muted-foreground">Receitas do mês</dt>
                <dd className="font-semibold tabular-nums">
                  {formatBRL(num(summary.income_cents))}
                </dd>
              </div>
              <div>
                <dt className="text-[10px] text-muted-foreground">Despesas do mês</dt>
                <dd className="font-semibold tabular-nums">
                  {formatBRL(num(summary.expense_cents))}
                </dd>
              </div>
            </dl>
            <p className="text-[11px] text-muted-foreground">
              Saldo do mês:{" "}
              <span className="font-medium text-foreground">
                {formatBRL(num(summary.net_cents))}
              </span>{" "}
              · Cartões usados: {formatBRL(num(d.cards_used_total_cents))}
            </p>
            <SeeMoreLink href="/inicio" label="Ver início" />
          </div>
        );
      }}
    </ToolState>
  );
}

function MovementsToolCard(props: ToolCallMessagePartProps) {
  return (
    <ToolState props={props} testId="tool-movements" title="Lançamentos">
      {(d) => {
        const items = asArray(d.items).map(asRecord);
        return (
          <div className="space-y-1.5">
            {items.length === 0 ? (
              <p className="text-muted-foreground">Nenhum lançamento encontrado.</p>
            ) : (
              <ul className="divide-y">
                {items.slice(0, 5).map((m, i) => (
                  <li key={str(m.id) || i} className="flex items-center justify-between gap-2 py-1">
                    <div className="min-w-0">
                      <p className="truncate font-medium">{str(m.description)}</p>
                      <p className="truncate text-[10px] text-muted-foreground">
                        {formatDateBR(str(m.occurred_on))}
                        {str(m.category) ? ` · ${str(m.category)}` : ""}
                      </p>
                    </div>
                    <span
                      className={`shrink-0 tabular-nums ${
                        str(m.kind) === "income" ? "text-brand-text" : "text-foreground"
                      }`}
                    >
                      {str(m.kind) === "income" ? "+ " : "- "}
                      {formatBRL(num(m.amount_cents))}
                    </span>
                  </li>
                ))}
              </ul>
            )}
            <SeeMoreLink href="/movimentos" />
          </div>
        );
      }}
    </ToolState>
  );
}

function CompactToolFallback(props: ToolCallMessagePartProps) {
  if (props.result === undefined) {
    return <ToolLoading testId="tool-fallback" />;
  }
  return (
    <ToolFrame testId="tool-fallback" title="Consulta">
      <p className="text-muted-foreground">Dados consultados com sucesso.</p>
    </ToolFrame>
  );
}

export const agentToolComponents = {
  saude_financeira: HealthToolCard,
  simular_estrategia_dividas: SimulationToolCard,
  fluxo_de_caixa: CashflowToolCard,
  gastos_por_categoria: SpendingToolCard,
  listar_dividas: DebtsToolCard,
  listar_entradas_futuras: FutureIncomesToolCard,
  listar_alertas: AlertsToolCard,
  listar_cartoes: CardsToolCard,
  obter_panorama: PanoramaToolCard,
  listar_lancamentos: MovementsToolCard,
};

export { CompactToolFallback };
