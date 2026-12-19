import { notFound } from "next/navigation";
import { ApiError, serverApi } from "@/lib/api-server";
import type { BankAccount, CreditCard, Invoice } from "@/lib/types";
import { CardDetailView } from "@/components/cards/card-detail-view";

export const dynamic = "force-dynamic";

export default async function CartaoDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  let card: CreditCard;
  let invoices: { items: Invoice[] };
  let accounts: { items: BankAccount[] };
  try {
    [card, invoices, accounts] = await Promise.all([
      serverApi<CreditCard>(`/v1/credit-cards/${id}`),
      serverApi<{ items: Invoice[] }>(`/v1/credit-cards/${id}/invoices`),
      serverApi<{ items: BankAccount[] }>("/v1/bank-accounts"),
    ]);
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) {
      notFound();
    }
    throw err;
  }
  return <CardDetailView card={card} invoices={invoices.items} accounts={accounts.items} />;
}
