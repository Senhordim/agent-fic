import Link from "next/link";
import {
  ChevronRight,
  CreditCard,
  Landmark,
  ReceiptText,
  Sparkles,
} from "lucide-react";
import { appApi } from "@/lib/api-server";
import type { AlertsResponse, Cashflow, Dashboard, HealthScore, MeResponse } from "@/lib/types";
import { formatBRL, formatDateBR, formatDateTimeBR, formatPercent } from "@/lib/format";
import { groupMovementsByDay } from "@/lib/movement-display";
import { MovementRow } from "@/components/movements/movement-row";
import { Progress } from "@/components/ui/progress";
import { HealthCard } from "@/components/health/health-card";
import { AlertItem } from "@/components/alerts/alert-item";
import { CriticalAlertBanner } from "@/components/alerts/critical-alert-banner";
import { ProjectionCard } from "@/components/cashflow/projection-card";
import { InstallPrompt } from "@/components/pwa/install-prompt";
import { QuickActions } from "@/components/dashboard/quick-actions";
import { cn } from "@/lib/utils";

export const dynamic = "force-dynamic";

function greetingNow(now = new Date()): string {
  const hour = Number(
    new Intl.DateTimeFormat("en-US", {
      timeZone: "America/Sao_Paulo",
      hour: "2-digit",
      hour12: false,
    }).format(now),
  );
  if (hour < 12) return "Bom dia";
  if (hour < 18) return "Boa tarde";
  return "Boa noite";
}

function firstName(name: string): string {
  return name.trim().split(/\s+/)[0] ?? name;
}

export default async function InicioPage() {
  const [d, health, cashflow, alerts, me] = await Promise.all([
    appApi<Dashboard>("/v1/dashboard"),
    appApi<HealthScore>("/v1/health-score"),
    appApi<Cashflow>("/v1/cashflow?days=30"),
    appApi<AlertsResponse>("/v1/alerts?unread=true"),
    appApi<MeResponse>("/v1/me"),
  ]);

  const unread = alerts.items;
  const criticalAlert = unread.find((a) => a.severity === "critical") ?? null;
  const otherAlerts = unread.filter((a) => a.id !== criticalAlert?.id).slice(0, 3);
  const hasNegativeAlert = unread.some((a) => a.type === "negative_cashflow");

  const income = d.month_summary.income_cents;
  const expense = d.month_summary.expense_cents;
  const net = d.month_summary.net_cents;
  const spentPct = income > 0 ? Math.round((expense / income) * 100) : null;
  const barWidth = spentPct === null ? 0 : Math.max(0, Math.min(100, spentPct));
  const negativeBalance = d.balance_total_cents < 0;

  const accountLine =
    d.accounts.length === 0
      ? "Nenhuma conta bancária cadastrada"
      : d.accounts.length === 1
        ? `Conta: ${d.accounts[0].name}`
        : `${d.accounts.length} contas ativas`;
  const heroMuted = negativeBalance ? "text-muted-foreground" : "text-white/85";
  const heroMeta = negativeBalance ? "text-muted-foreground" : "text-white/90";
  const summaryPanel = negativeBalance
    ? "rounded-lg border border-destructive/20 bg-card p-4"
    : "rounded-lg bg-ink/20 p-4";
  const summaryLabel = negativeBalance ? "text-muted-foreground" : "text-white/85";
  const summaryValue = negativeBalance ? "text-foreground" : "text-white";

  return (
    <div className="min-w-0 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <header className="mb-4 min-w-0">
        <h1 className="font-display text-2xl font-bold tracking-[-0.015em] text-foreground md:text-3xl">
          {greetingNow()}, {firstName(me.user.name)}
        </h1>
        <p className="mt-1 text-xs text-muted-foreground">
          Calculado em {formatDateTimeBR(d.computed_at)}
        </p>
      </header>

      <InstallPrompt />

      <section
        data-testid="hero-summary"
        className={cn(
          "relative min-w-0 overflow-hidden rounded-xl p-5 shadow-card md:p-6 dark:shadow-none",
          negativeBalance
            ? "border border-destructive/30 bg-destructive/10"
            : "bg-brand-gradient text-white",
        )}
      >
        {!negativeBalance && (
          <div className="pointer-events-none absolute inset-0 bg-ink/40" aria-hidden="true" />
        )}
        <div className="relative grid min-w-0 gap-5 lg:grid-cols-2 lg:items-center">
          <div className="min-w-0">
            <p className={cn("text-xs font-medium", heroMuted)}>Saldo total</p>
            <p
              className={cn(
                "mt-1 text-3xl font-bold tracking-[-0.02em] break-words tabular-nums md:text-display",
                negativeBalance ? "text-destructive" : "text-white",
              )}
              data-testid="balance-total"
            >
              {formatBRL(d.balance_total_cents)}
            </p>
            <p className={cn("mt-2 text-xs", heroMeta)}>
              Saldo consolidado das contas da casa · {accountLine}
              {d.cards_used_total_cents > 0
                ? ` · ${formatBRL(d.cards_used_total_cents)} em aberto no cartão`
                : ""}
            </p>
          </div>

          <div className={cn("min-w-0", summaryPanel)}>
            <p className={cn("text-xs font-semibold", summaryLabel)}>Resumo do mês</p>
            <dl className="mt-2 grid grid-cols-3 gap-2">
              <div className="min-w-0">
                <dt className={cn("text-[11px]", summaryLabel)}>Receitas</dt>
                <dd
                  className={cn(
                    "break-words text-sm font-bold tabular-nums leading-tight sm:text-base",
                    negativeBalance ? "text-brand-text" : summaryValue,
                  )}
                >
                  {formatBRL(income)}
                </dd>
              </div>
              <div className="min-w-0">
                <dt className={cn("text-[11px]", summaryLabel)}>Despesas</dt>
                <dd
                  className={cn(
                    "break-words text-sm font-bold tabular-nums leading-tight sm:text-base",
                    negativeBalance ? "text-destructive" : summaryValue,
                  )}
                >
                  {formatBRL(expense)}
                </dd>
              </div>
              <div className="min-w-0">
                <dt className={cn("text-[11px]", summaryLabel)}>Sobra</dt>
                <dd
                  className={cn(
                    "break-words text-sm font-bold tabular-nums leading-tight sm:text-base",
                    negativeBalance
                      ? net >= 0
                        ? "text-brand-text"
                        : "text-destructive"
                      : summaryValue,
                  )}
                >
                  {formatBRL(net)}
                </dd>
              </div>
            </dl>

            <div className="mt-3">
              <div
                className={cn(
                  "h-2 w-full overflow-hidden rounded-full",
                  negativeBalance ? "bg-muted" : "bg-white/25",
                )}
                role="progressbar"
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={barWidth}
                aria-label={
                  spentPct === null
                    ? "Sem receitas registradas neste mês"
                    : `Você gastou ${formatPercent(spentPct, 0)} do que ganhou`
                }
              >
                <div
                  className={cn(
                    "h-full rounded-full",
                    negativeBalance ? "bg-destructive" : "bg-white",
                  )}
                  style={{ width: `${barWidth}%` }}
                />
              </div>
              <p className={cn("mt-1.5 text-xs", summaryLabel)}>
                {spentPct === null
                  ? "Sem receitas registradas neste mês"
                  : `Você gastou ${formatPercent(spentPct, 0)} do que ganhou`}
              </p>
            </div>
          </div>
        </div>

        <div
          className={cn(
            "relative mt-4 flex min-w-0 flex-wrap items-center gap-x-4 gap-y-1.5 border-t pt-3 text-xs",
            negativeBalance
              ? "border-destructive/20 text-muted-foreground"
              : "border-white/25 text-white/90",
          )}
        >
          <span className="inline-flex min-w-0 items-center gap-1.5">
            <CreditCard className="size-4 shrink-0" aria-hidden="true" />
            Faturas em aberto
            <strong className={cn("font-semibold", negativeBalance ? "text-foreground" : "text-white")}>
              {formatBRL(d.cards_used_total_cents)}
            </strong>
          </span>
          <span className="inline-flex min-w-0 items-center gap-1.5">
            <ReceiptText className="size-4 shrink-0" aria-hidden="true" />
            Dívidas ativas
            <strong className={cn("font-semibold", negativeBalance ? "text-foreground" : "text-white")}>
              {formatBRL(d.debts_active_total_cents)}
            </strong>
          </span>
        </div>
      </section>

      {criticalAlert && (
        <div className="mt-4">
          <CriticalAlertBanner alert={criticalAlert} />
        </div>
      )}

      <div className="mt-5">
        <QuickActions />
      </div>

      {d.uncategorized_movements_count > 0 && (
        <div className="mt-4">
          <Link
            href="/movimentos/categorizar"
            data-testid="uncategorized-card"
            className="flex min-w-0 flex-col gap-2 rounded-lg border border-amber-soft bg-amber-soft px-4 py-3.5 text-amber-foreground transition-[filter] hover:brightness-95 sm:flex-row sm:items-center sm:justify-between"
          >
            <span className="flex min-w-0 items-start gap-2.5">
              <Sparkles className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
              <span className="break-words text-sm font-semibold">
                {d.uncategorized_movements_count}{" "}
                {d.uncategorized_movements_count === 1 ? "movimento" : "movimentos"} sem categoria
                {" — "}Categorizar com IA
              </span>
            </span>
            <span className="inline-flex shrink-0 items-center gap-1 text-xs font-semibold">
              Revisar <ChevronRight className="size-3.5" aria-hidden="true" />
            </span>
          </Link>
        </div>
      )}

      <div className="mt-5">
        <HealthCard health={health} />
      </div>

      <div className="mt-5 grid min-w-0 gap-5 xl:grid-cols-12 xl:items-start">
        <div className="min-w-0 space-y-5 xl:col-span-8">
          <div id="projecao" className="scroll-mt-4">
            <ProjectionCard cashflow={cashflow} suppressNegativeNotice={hasNegativeAlert} />
          </div>

          <section className="min-w-0 space-y-2">
            <div className="flex min-w-0 items-center justify-between gap-2">
              <h2 className="min-w-0 font-display text-base font-bold">Últimos movimentos</h2>
              <Link
                href="/movimentos"
                className="inline-flex shrink-0 items-center gap-0.5 text-xs font-medium text-brand-text hover:underline"
              >
                Ver todos <ChevronRight className="size-3" aria-hidden="true" />
              </Link>
            </div>
            {d.recent_movements.length === 0 ? (
              <p className="rounded-lg border border-dashed p-5 text-sm text-muted-foreground">
                Nenhum movimento ainda. Use o botão “Novo lançamento” para registrar.
              </p>
            ) : (
              <div className="space-y-3">
                {groupMovementsByDay(d.recent_movements).map((group) => (
                  <section key={group.date} className="min-w-0 space-y-1">
                    <h3 className="px-1 text-xs font-semibold text-muted-foreground">
                      {group.label}
                    </h3>
                    <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
                      {group.items.map((m) => (
                        <li key={`${m.entry_type}-${m.id}`} className="min-w-0">
                          <MovementRow movement={m} />
                        </li>
                      ))}
                    </ul>
                  </section>
                ))}
              </div>
            )}
          </section>

          {d.accounts.length !== 1 && (
            <section className="min-w-0 space-y-2">
              <div className="flex min-w-0 items-center justify-between gap-2">
                <h2 className="min-w-0 font-display text-base font-bold">Contas</h2>
                <Link
                  href="/mais/contas"
                  className="shrink-0 text-xs font-medium text-brand-text hover:underline"
                >
                  Gerenciar
                </Link>
              </div>
              {d.accounts.length === 0 ? (
                <p className="rounded-lg border border-dashed p-5 text-sm text-muted-foreground">
                  Nenhuma conta ainda.{" "}
                  <Link href="/mais/contas" className="font-medium text-brand-text underline">
                    Cadastre uma conta
                  </Link>
                  .
                </p>
              ) : (
                <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
                  {d.accounts.map((a) => (
                    <li key={a.id} className="flex min-w-0 items-center gap-3 px-4 py-3">
                      <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text">
                        <Landmark className="size-5" aria-hidden="true" />
                      </span>
                      <span className="min-w-0 flex-1 truncate text-sm font-medium">
                        {a.name}
                      </span>
                      <span className="shrink-0 text-sm font-semibold tabular-nums whitespace-nowrap">
                        {formatBRL(a.balance_cents)}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          )}
        </div>

        <div className="min-w-0 space-y-5 xl:col-span-4">
          {otherAlerts.length > 0 && (
            <section className="min-w-0 space-y-2">
              <div className="flex min-w-0 items-center justify-between gap-2">
                <h2 className="min-w-0 font-display text-base font-bold">Alertas</h2>
                <Link
                  href="/mais/alertas"
                  className="inline-flex shrink-0 items-center gap-0.5 text-xs font-medium text-brand-text hover:underline"
                >
                  Ver todos <ChevronRight className="size-3" aria-hidden="true" />
                </Link>
              </div>
              <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
                {otherAlerts.map((a) => (
                  <li key={a.id} className="min-w-0">
                    <AlertItem alert={a} />
                  </li>
                ))}
              </ul>
            </section>
          )}

          {d.cards.length > 0 && (
            <section className="min-w-0 space-y-2">
              <div className="flex min-w-0 items-center justify-between gap-2">
                <h2 className="min-w-0 font-display text-base font-bold">Cartões</h2>
                <Link
                  href="/mais/cartoes"
                  className="shrink-0 text-xs font-medium text-brand-text hover:underline"
                >
                  Gerenciar
                </Link>
              </div>
              <ul className="space-y-2">
                {d.cards.map((c) => {
                  const pct =
                    c.limit_cents > 0
                      ? Math.min(100, Math.round((c.used_cents / c.limit_cents) * 100))
                      : 0;
                  return (
                    <li
                      key={c.id}
                      className="min-w-0 rounded-lg border bg-card p-4 shadow-card dark:shadow-none"
                    >
                      <div className="flex min-w-0 items-center justify-between gap-2">
                        <Link
                          href={`/mais/cartoes/${c.id}`}
                          className="min-w-0 flex-1 truncate text-sm font-semibold underline-offset-2 hover:underline"
                        >
                          {c.name}
                        </Link>
                        <span className="shrink-0 text-xs text-muted-foreground tabular-nums whitespace-nowrap">
                          {formatBRL(c.used_cents)} de {formatBRL(c.limit_cents)}
                        </span>
                      </div>
                      <Progress value={pct} className="mt-2" />
                      <p className="mt-2 break-words text-xs text-muted-foreground">
                        Fecha {formatDateBR(c.current_invoice.closing_date)} · vence{" "}
                        {formatDateBR(c.current_invoice.due_date)} ·{" "}
                        {formatBRL(c.current_invoice.total_cents)}
                      </p>
                    </li>
                  );
                })}
              </ul>
            </section>
          )}
        </div>
      </div>
    </div>
  );
}
