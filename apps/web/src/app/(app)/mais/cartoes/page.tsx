import Link from "next/link";
import { appApi } from "@/lib/api-server";
import type { BankAccount, CreditCard } from "@/lib/types";
import { formatBRL } from "@/lib/format";
import { CreateCardButton } from "@/components/cards/create-card-button";

export const dynamic = "force-dynamic";

export default async function CartoesPage() {
  const [cards, accounts] = await Promise.all([
    appApi<{ items: CreditCard[] }>("/v1/credit-cards"),
    appApi<{ items: BankAccount[] }>("/v1/bank-accounts"),
  ]);

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <div className="flex items-center justify-between gap-2">
        <h1 className="text-lg font-semibold md:text-2xl">Cartões de crédito</h1>
        <CreateCardButton accounts={accounts.items} />
      </div>

      {cards.items.length === 0 ? (
        <p className="rounded-xl border border-dashed p-4 text-sm text-muted-foreground">
          Nenhum cartão cadastrado. Toque em “Novo cartão” para começar.
        </p>
      ) : (
        <ul className="space-y-2">
          {cards.items.map((c) => {
            const pct =
              c.limit_cents > 0 ? Math.min(100, Math.round((c.used_cents / c.limit_cents) * 100)) : 0;
            return (
              <li key={c.id}>
                <Link
                  href={`/mais/cartoes/${c.id}`}
                  className="block space-y-2 rounded-lg border bg-card shadow-card dark:shadow-none p-4 active:bg-muted"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-sm font-medium">{c.name}</span>
                    <span className="text-xs text-muted-foreground tabular-nums">
                      {formatBRL(c.used_cents)} de {formatBRL(c.limit_cents)}
                    </span>
                  </div>
                  <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
                    <div className="h-full rounded-full bg-primary" style={{ width: `${pct}%` }} />
                  </div>
                </Link>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
