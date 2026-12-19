import Link from "next/link";
import { ChevronRight } from "lucide-react";
import { appApi } from "@/lib/api-server";
import type { AlertsResponse, Cashflow, Dashboard, HealthScore } from "@/lib/types";
import { formatBRL, formatDateBR } from "@/lib/format";
import { MovementRow } from "@/components/movements/movement-row";
import { Progress } from "@/components/ui/progress";
import { HealthCard } from "@/components/health/health-card";
import { AlertItem } from "@/components/alerts/alert-item";
import { ProjectionCard } from "@/components/cashflow/projection-card";
import { InstallPrompt } from "@/components/pwa/install-prompt";

export const dynamic = "force-dynamic";

export default async function InicioPage() {
  const [d, health, cashflow, alerts] = await Promise.all([
    appApi<Dashboard>("/v1/dashboard"),
    appApi<HealthScore>("/v1/health-score"),
    appApi<Cashflow>("/v1/cashflow?days=30"),
    appApi<AlertsResponse>("/v1/alerts?unread=true"),
  ]);
  const unreadAlerts = alerts.items.slice(0, 3);

  return (
    <div className="px-4 py-5 md:px-6 md:py-8">
      <p className="text-eyebrow mb-1">Finanças da família</p>
      <h1 className="mb-4 text-2xl font-bold tracking-[-0.015em] md:text-3xl">Início</h1>

      <InstallPrompt />

      <div className="mt-4 grid gap-5 md:grid-cols-2 md:items-start lg:grid-cols-12 lg:gap-6">
        <div className="space-y-5 lg:col-span-5">
        <HealthCard health={health} />

      {unreadAlerts.length > 0 && (
        <section className="space-y-2">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-semibold">Alertas</h2>
            <Link href="/mais/alertas" className="text-xs text-muted-foreground underline underline-offset-2">
              Ver todos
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

      <section className="grid gap-3">
        <div className="rounded-xl bg-brand-gradient p-5 text-white shadow-card dark:shadow-none">
          <p className="text-xs font-medium text-white/85">Saldo total</p>
          <p className="mt-1 text-3xl font-bold tracking-[-0.02em] tabular-nums md:text-display" data-testid="balance-total">
            {formatBRL(d.balance_total_cents)}
          </p>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <div className="rounded-xl border border-warning/25 bg-warning/5 p-3">
            <p className="text-xs text-muted-foreground">Faturas em aberto</p>
            <p className="text-base font-semibold tabular-nums text-warning">
              {formatBRL(d.cards_used_total_cents)}
            </p>
          </div>
          <div className="rounded-xl border border-destructive/25 bg-destructive/5 p-3">
            <p className="text-xs text-muted-foreground">Dívidas ativas</p>
            <p className="text-base font-semibold tabular-nums text-destructive">
              {formatBRL(d.debts_active_total_cents)}
            </p>
          </div>
        </div>
      </section>

      <section className="space-y-2">
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold">Contas</h2>
          <Link href="/mais/contas" className="text-xs text-muted-foreground underline underline-offset-2">
            Gerenciar
          </Link>
        </div>
        {d.accounts.length === 0 ? (
          <p className="rounded-xl border border-dashed p-4 text-sm text-muted-foreground">
            Nenhuma conta ainda.{" "}
            <Link href="/mais/contas" className="underline">
              Cadastre uma conta
            </Link>
            .
          </p>
        ) : (
          <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
            {d.accounts.map((a) => (
              <li key={a.id} className="flex items-center justify-between px-4 py-3">
                <span className="text-sm">{a.name}</span>
                <span className="text-sm font-medium tabular-nums">{formatBRL(a.balance_cents)}</span>
              </li>
            ))}
          </ul>
        )}
      </section>
        </div>

        <div className="space-y-5 lg:col-span-4">
      <ProjectionCard cashflow={cashflow} />

      <section className="rounded-lg border bg-card shadow-card dark:shadow-none p-4">
        <h2 className="text-sm font-semibold">Resumo do mês</h2>
        <div className="mt-3 grid grid-cols-3 gap-2 text-center">
          <div>
            <p className="text-[11px] text-muted-foreground">Receitas</p>
            <p className="text-sm font-semibold tabular-nums text-brand">
              {formatBRL(d.month_summary.income_cents)}
            </p>
          </div>
          <div>
            <p className="text-[11px] text-muted-foreground">Despesas</p>
            <p className="text-sm font-semibold tabular-nums">
              {formatBRL(d.month_summary.expense_cents)}
            </p>
          </div>
          <div>
            <p className="text-[11px] text-muted-foreground">Sobra</p>
            <p className="text-sm font-semibold tabular-nums">
              {formatBRL(d.month_summary.net_cents)}
            </p>
          </div>
        </div>
      </section>
        </div>

        <div className="space-y-5 md:col-span-2 lg:col-span-3">
      {d.cards.length > 0 && (
        <section className="space-y-2">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-semibold">Cartões</h2>
            <Link href="/mais/cartoes" className="text-xs text-muted-foreground underline underline-offset-2">
              Gerenciar
            </Link>
          </div>
          <ul className="space-y-2">
            {d.cards.map((c) => {
              const pct =
                c.limit_cents > 0 ? Math.min(100, Math.round((c.used_cents / c.limit_cents) * 100)) : 0;
              return (
                <li key={c.id} className="rounded-lg border bg-card shadow-card dark:shadow-none p-4">
                  <div className="flex items-center justify-between gap-2">
                    <Link
                      href={`/mais/cartoes/${c.id}`}
                      className="truncate text-sm font-medium underline-offset-2 hover:underline"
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
                    {formatDateBR(c.current_invoice.due_date)} · {formatBRL(c.current_invoice.total_cents)}
                  </p>
                </li>
              );
            })}
          </ul>
        </section>
      )}

      <section className="space-y-2">
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold">Últimos movimentos</h2>
          <Link href="/movimentos" className="flex items-center gap-0.5 text-xs text-muted-foreground">
            Ver todos <ChevronRight className="size-3" aria-hidden="true" />
          </Link>
        </div>
        {d.recent_movements.length === 0 ? (
          <p className="rounded-xl border border-dashed p-4 text-sm text-muted-foreground">
            Nenhum movimento ainda. Toque no ＋ para registrar.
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
        </div>
      </div>
    </div>
  );
}
