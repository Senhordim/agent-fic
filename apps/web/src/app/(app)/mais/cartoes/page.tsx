import Link from "next/link";
import { CreditCard as CreditCardIcon } from "lucide-react";
import { appApi } from "@/lib/api-server";
import type { BankAccount, CreditCard } from "@/lib/types";
import { EmptyState } from "@/components/ui/empty-state";
import { Money } from "@/components/ui/money";
import { CreateCardButton } from "@/components/cards/create-card-button";
import { PageHeader } from "@/components/shell/page-header";

export const dynamic = "force-dynamic";

export default async function CartoesPage() {
  const [cards, accounts] = await Promise.all([
    appApi<{ items: CreditCard[] }>("/v1/credit-cards"),
    appApi<{ items: BankAccount[] }>("/v1/bank-accounts"),
  ]);

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <PageHeader
        eyebrow="Gestão"
        title="Cartões de crédito"
        description="Limites, faturas e compras dos cartões da casa."
        actions={<CreateCardButton accounts={accounts.items} />}
      />

      {cards.items.length === 0 ? (
        <EmptyState
          icon={CreditCardIcon}
          title="Nenhum cartão cadastrado"
          description="Cadastre um cartão para acompanhar limites, faturas e compras."
        />
      ) : (
        <ul className="space-y-2">
          {cards.items.map((c) => {
            const pct =
              c.limit_cents > 0 ? Math.min(100, Math.round((c.used_cents / c.limit_cents) * 100)) : 0;
            return (
              <li key={c.id}>
                <Link
                  href={`/mais/cartoes/${c.id}`}
                  className="block space-y-2.5 rounded-lg border bg-card p-4 shadow-card transition-colors hover:bg-accent/50 active:bg-muted dark:shadow-none"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-sm font-semibold">{c.name}</span>
                    <span className="text-xs text-muted-foreground">
                      <Money value={c.used_cents} tone="inherit" /> de{" "}
                      <Money value={c.limit_cents} tone="inherit" />
                    </span>
                  </div>
                  <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
                    <div
                      className={pct >= 80 ? "h-full rounded-full bg-destructive" : "h-full rounded-full bg-brand"}
                      style={{ width: `${pct}%` }}
                    />
                  </div>
                  <p className="text-xs text-muted-foreground">
                    Fecha dia {c.closing_day} · vence dia {c.due_day}
                    {c.issuer ? ` · ${c.issuer}` : ""}
                  </p>
                </Link>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
