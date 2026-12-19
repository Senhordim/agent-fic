import { serverApi } from "@/lib/api-server";
import type { BankAccount, Category, CreditCard } from "@/lib/types";
import { todayISO } from "@/lib/format";
import { MovementsView } from "@/components/movements/movements-view";

export const dynamic = "force-dynamic";

export default async function MovimentosPage() {
  const today = todayISO();
  const [y, m] = today.split("-");
  const lastDay = new Date(Date.UTC(Number(y), Number(m), 0)).getUTCDate();
  const from = `${y}-${m}-01`;
  const to = `${y}-${m}-${String(lastDay).padStart(2, "0")}`;

  const [cats, accs, cards] = await Promise.all([
    serverApi<{ items: Category[] }>("/v1/categories"),
    serverApi<{ items: BankAccount[] }>("/v1/bank-accounts"),
    serverApi<{ items: CreditCard[] }>("/v1/credit-cards"),
  ]);

  return (
    <MovementsView
      categories={cats.items}
      accounts={accs.items}
      cards={cards.items}
      initialFrom={from}
      initialTo={to}
    />
  );
}
