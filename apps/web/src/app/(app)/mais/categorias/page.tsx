import { appApi } from "@/lib/api-server";
import type { Category, SpendingByCategoryResponse } from "@/lib/types";
import { CategoriesView } from "@/components/categories/categories-view";

export const dynamic = "force-dynamic";

export default async function CategoriasPage() {
  const [data, spending] = await Promise.all([
    appApi<{ items: Category[] }>("/v1/categories"),
    appApi<SpendingByCategoryResponse>("/v1/spending-by-category"),
  ]);
  const totals: Record<string, number> = {};
  for (const item of spending.items) {
    totals[item.category.id] = item.total_cents;
  }
  return <CategoriesView categories={data.items} totals={totals} />;
}
