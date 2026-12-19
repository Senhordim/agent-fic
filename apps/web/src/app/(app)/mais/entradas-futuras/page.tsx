import { appApi } from "@/lib/api-server";
import type { BankAccount, Category, FutureIncome } from "@/lib/types";
import { FutureIncomesView } from "@/components/future-incomes/future-incomes-view";

export const dynamic = "force-dynamic";

export default async function EntradasFuturasPage() {
  const [incomes, cats, accs] = await Promise.all([
    appApi<{ items: FutureIncome[] }>("/v1/future-incomes"),
    appApi<{ items: Category[] }>("/v1/categories?kind=income"),
    appApi<{ items: BankAccount[] }>("/v1/bank-accounts"),
  ]);
  return (
    <FutureIncomesView
      items={incomes.items}
      categories={cats.items}
      accounts={accs.items}
    />
  );
}
