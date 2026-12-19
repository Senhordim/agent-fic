import { notFound } from "next/navigation";
import { ApiError, serverApi } from "@/lib/api-server";
import type { BankAccount, DebtDetailResponse } from "@/lib/types";
import { DebtDetailView } from "@/components/debts/debt-detail-view";

export const dynamic = "force-dynamic";

export default async function DividaDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  let detail: DebtDetailResponse;
  let accounts: { items: BankAccount[] };
  try {
    [detail, accounts] = await Promise.all([
      serverApi<DebtDetailResponse>(`/v1/debts/${id}`),
      serverApi<{ items: BankAccount[] }>("/v1/bank-accounts"),
    ]);
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) {
      notFound();
    }
    throw err;
  }
  return <DebtDetailView detail={detail} accounts={accounts.items} />;
}
