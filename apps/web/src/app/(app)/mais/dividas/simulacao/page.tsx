import { appApi } from "@/lib/api-server";
import type { Debt } from "@/lib/types";
import { SimulationView } from "@/components/debts/simulation-view";

export const dynamic = "force-dynamic";

export default async function SimulacaoPage() {
  const data = await appApi<{ items: Debt[] }>("/v1/debts?status=active");
  return (
    <SimulationView debts={data.items.map((d) => ({ id: d.id, name: d.name }))} />
  );
}
