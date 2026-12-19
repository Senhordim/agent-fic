import { serverApi } from "@/lib/api-server";
import type { Debt } from "@/lib/types";
import { DebtsView } from "@/components/debts/debts-view";

export const dynamic = "force-dynamic";

export default async function DividasPage() {
  const data = await serverApi<{ items: Debt[] }>("/v1/debts");
  return <DebtsView debts={data.items} />;
}
