import { serverApi } from "@/lib/api-server";
import type { Category } from "@/lib/types";
import { CategoriesView } from "@/components/categories/categories-view";

export const dynamic = "force-dynamic";

export default async function CategoriasPage() {
  const data = await serverApi<{ items: Category[] }>("/v1/categories");
  return <CategoriesView categories={data.items} />;
}
