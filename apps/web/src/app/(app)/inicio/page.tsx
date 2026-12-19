import Link from "next/link";
import {
  ChevronRight,
  CreditCard,
  Landmark,
  ReceiptText,
  TrendingUp,
} from "lucide-react";
import { appApi } from "@/lib/api-server";
import type { AlertsResponse, Cashflow, Dashboard, HealthScore } from "@/lib/types";
import { formatBRL, formatDateBR } from "@/lib/format";
import { MovementRow } from "@/components/movements/movement-row";
import { Progress } from "@/components/ui/progress";
import { HealthCard } from "@/components/health/health-card";
import { AlertItem } from "@/components/alerts/alert-item";
import { ProjectionCard } from "@/components/cashflow/projection-card";
import { InstallPrompt } from "@/components/pwa/install-prompt";
import { PageHeader } from "@/components/shell/page-header";
import { QuickActions } from "@/components/dashboard/quick-actions";
import { cn } from "@/lib/utils";

export const dynamic = "force-dynamic";

export default async function InicioPage() {
  const [d, health, cashflow, alerts] = await Promise.all([
    appApi<Dashboard>("/v1/dashboard"),
    appApi<HealthScore>("/v1/health-score"),
    appApi<Cashflow>("/v1/cashflow?days=30"),
    appApi<AlertsResponse>("/v1/alerts?unread=true"),
  ]);
  const unreadAlerts = alerts.items.slice(0, 3);
  const monthTotal = d.month_summary.income_cents + d.month_summary.expense_cents;
  const expenseShare =
    monthTotal > 0 ? Math.round((d.month_summary.expense_cents / monthTotal) * 100) : 0;

  return (
    <div className="px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <PageHeader
        eyebrow="Finanças da família"
        title="Início"
        description="Visão geral da casa: saldos, compromissos e saúde financeira em um só lugar."
      />

      <InstallPrompt />

      <div className="mt-4 grid gap-4 lg:grid-cols-12 lg:items-stretch">
        <section className="h-full rounded-xl bg-brand-gradient p-5 text-white shadow-card md:p-6 lg:col-span-4 dark:shadow-none">
          <div className="flex items-start justify-between gap-2">
            <p className="text-xs font-medium text-white/85">Saldo total</p>
            <span className="inline-flex items-center gap-1.5 rounded-full bg-ink/35 px-2.5 py-1 text-[11px] font-semibold text-amber">
              <span className="size-1.5 rounded-full bg-amber" aria-hidden="true" />
              consolidado
            </span>
          </div>
          <p
            className="mt-2 text-3xl font-bold tracking-[-0.02em] tabular-nums md:text-display"
            data-testid="balance-total"
          >
            {formatBRL(d.balance_total_cents)}
          </p>
          <p className="mt-3 text-xs text-white/80">
            {d.accounts.length === 0
              ? "Nenhuma conta bancária cadastrada"
              : `${d.accounts.length} ${d.accounts.length === 1 ? "conta ativa" : "contas ativas"} · ${formatBRL(d.cards_used_total_cents)} em aberto no cartão`}
          </p>
        </section>

        <div className="lg:col-span-4">
          <HealthCard health={health} />
        </div>

        <div className="lg:col-span-4">
          <ProjectionCard cashflow={cashflow} />
        </div>
      </div>

      <div className="mt-4 grid gap-3 sm:grid-cols-3">
        <div className="flex items-center gap-3 rounded-lg border bg-card p-3.5 shadow-card dark:shadow-none">
          <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-amber-soft text-amber-foreground">
            <CreditCard className="size-5" aria-hidden="true" />
          </span>
          <div className="min-w-0">
            <p className="text-[11px] text-muted-foreground">Faturas em aberto</p>
            <p className="truncate text-base font-bold tabular-nums">
              {formatBRL(d.cards_used_total_cents)}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-3 rounded-lg border bg-card p-3.5 shadow-card dark:shadow-none">
          <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-destructive/10 text-destructive">
            <ReceiptText className="size-5" aria-hidden="true" />
          </span>
          <div className="min-w-0">
            <p className="text-[11px] text-muted-foreground">Dívidas ativas</p>
            <p className="truncate text-base font-bold tabular-nums">
              {formatBRL(d.debts_active_total_cents)}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-3 rounded-lg border bg-card p-3.5 shadow-card dark:shadow-none">
          <span
            className={cn(
              "flex size-10 shrink-0 items-center justify-center rounded-full",
              d.month_summary.net_cents >= 0
                ? "bg-brand-soft text-brand-text"
                : "bg-destructive/10 text-destructive",
            )}
          >
            <TrendingUp className="size-5" aria-hidden="true" />
          </span>
          <div className="min-w-0">
            <p className="text-[11px] text-muted-foreground">Sobra do mês</p>
            <p
              className={cn(
                "truncate text-base font-bold tabular-nums",
                d.month_summary.net_cents >= 0 ? "text-brand-text" : "text-destructive",
              )}
            >
              {formatBRL(d.month_summary.net_cents)}
            </p>
          </div>
        </div>
      </div>

      <div className="mt-5">
        <QuickActions />
      </div>

      <div className="mt-5 grid gap-5 lg:grid-cols-12 lg:items-start">
        <div className="space-y-5 lg:col-span-8">
          {unreadAlerts.length > 0 && (
            <section className="space-y-2">
              <div className="flex items-center justify-between gap-2">
                <h2 className="font-display text-base font-bold">Alertas</h2>
                <Link
                  href="/mais/alertas"
                  className="inline-flex items-center gap-0.5 text-xs font-medium text-brand-text hover:underline"
                >
                  Ver todos <ChevronRight className="size-3" aria-hidden="true" />
                </Link>
              </div>
              <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
                {unreadAlerts.map((a) => (
                  <li key={a.id}>
                    <AlertItem alert={a} />
                  </li>
                ))}
              </ul>
            </section>
          )}

          <section className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <h2 className="font-display text-base font-bold">Últimos movimentos</h2>
              <Link
                href="/movimentos"
                className="inline-flex items-center gap-0.5 text-xs font-medium text-brand-text hover:underline"
              >
                Ver todos <ChevronRight className="size-3" aria-hidden="true" />
              </Link>
            </div>
            {d.recent_movements.length === 0 ? (
              <p className="rounded-lg border border-dashed p-5 text-sm text-muted-foreground">
                Nenhum movimento ainda. Use “Nova despesa” ou o botão ＋ para registrar.
              </p>
            ) : (
              <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
                {d.recent_movements.map((m) => (
                  <li key={`${m.entry_type}-${m.id}`}>
                    <MovementRow movement={m} />
                  </li>
                ))}
              </ul>
            )}
          </section>

          <section className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <h2 className="font-display text-base font-bold">Contas</h2>
              <Link
                href="/mais/contas"
                className="text-xs font-medium text-brand-text hover:underline"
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
                  <li key={a.id} className="flex items-center gap-3 px-4 py-3">
                    <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text">
                      <Landmark className="size-5" aria-hidden="true" />
                    </span>
                    <span className="min-w-0 flex-1 truncate text-sm font-medium">{a.name}</span>
                    <span className="text-sm font-semibold tabular-nums">
                      {formatBRL(a.balance_cents)}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </div>

        <div className="space-y-5 lg:col-span-4">
          <section className="rounded-lg border bg-card p-5 shadow-card dark:shadow-none">
            <h2 className="font-display text-base font-bold">Resumo do mês</h2>
            <div className="mt-3 h-2 w-full overflow-hidden rounded-full bg-muted" aria-hidden="true">
              <div
                className="h-full bg-destructive"
                style={{ width: `${expenseShare}%` }}
              />
            </div>
            <div className="mt-3 grid grid-cols-3 gap-2 text-center">
              <div>
                <p className="text-[11px] text-muted-foreground">Receitas</p>
                <p className="text-sm font-semibold tabular-nums text-brand">
                  {formatBRL(d.month_summary.income_cents)}
                </p>
              </div>
              <div>
                <p className="text-[11px] text-muted-foreground">Despesas</p>
                <p className="text-sm font-semibold tabular-nums text-destructive">
                  {formatBRL(d.month_summary.expense_cents)}
                </p>
              </div>
              <div>
                <p className="text-[11px] text-muted-foreground">Sobra</p>
                <p
                  className={cn(
                    "text-sm font-semibold tabular-nums",
                    d.month_summary.net_cents >= 0 ? "text-brand-text" : "text-destructive",
                  )}
                >
                  {formatBRL(d.month_summary.net_cents)}
                </p>
              </div>
            </div>
          </section>

          {d.cards.length > 0 && (
            <section className="space-y-2">
              <div className="flex items-center justify-between gap-2">
                <h2 className="font-display text-base font-bold">Cartões</h2>
                <Link
                  href="/mais/cartoes"
                  className="text-xs font-medium text-brand-text hover:underline"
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
                      className="rounded-lg border bg-card p-4 shadow-card dark:shadow-none"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <Link
                          href={`/mais/cartoes/${c.id}`}
                          className="truncate text-sm font-semibold underline-offset-2 hover:underline"
                        >
                          {c.name}
                        </Link>
                        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                          {formatBRL(c.used_cents)} de {formatBRL(c.limit_cents)}
                        </span>
                      </div>
                      <Progress value={pct} className="mt-2" />
                      <p className="mt-2 text-xs text-muted-foreground">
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
