import { serverApi } from "@/lib/api-server";
import type { BankAccount, Category, FutureIncome } from "@/lib/types";
import { FutureIncomesView } from "@/components/future-incomes/future-incomes-view";

export const dynamic = "force-dynamic";

export default async function EntradasFuturasPage() {
  const [incomes, cats, accs] = await Promise.all([
    serverApi<{ items: FutureIncome[] }>("/v1/future-incomes"),
    serverApi<{ items: Category[] }>("/v1/categories?kind=income"),
    serverApi<{ items: BankAccount[] }>("/v1/bank-accounts"),
  ]);
  return (
    <FutureIncomesView
      items={incomes.items}
      categories={cats.items}
      accounts={accs.items}
    />
  );
}
