import { serverApi } from "@/lib/api-server";
import type { BankAccount } from "@/lib/types";
import { AccountsView } from "@/components/accounts/accounts-view";

export const dynamic = "force-dynamic";

export default async function ContasPage() {
  const data = await serverApi<{ items: BankAccount[] }>("/v1/bank-accounts");
  return <AccountsView accounts={data.items} />;
}
