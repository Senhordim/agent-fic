import Link from "next/link";
import { ChevronLeft } from "lucide-react";
import { appApi } from "@/lib/api-server";
import type { Category, Movement } from "@/lib/types";
import { todayISO } from "@/lib/format";
import { PageHeader } from "@/components/shell/page-header";
import { CategorizeView } from "@/components/movements/categorize-view";

export const dynamic = "force-dynamic";

export default async function CategorizarPage() {
  const today = todayISO();
  const [y, m] = today.split("-");
  const lastDay = new Date(Date.UTC(Number(y), Number(m), 0)).getUTCDate();
  const from = `${y}-${m}-01`;
  const to = `${y}-${m}-${String(lastDay).padStart(2, "0")}`;

  const [movs, cats] = await Promise.all([
    appApi<{ items: Movement[] }>(
      `/v1/movements?from=${from}&to=${to}&uncategorized=true&limit=100`,
    ),
    appApi<{ items: Category[] }>("/v1/categories?include_archived=false"),
  ]);

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <Link
        href="/movimentos"
        className="inline-flex items-center gap-0.5 text-xs font-medium text-muted-foreground hover:text-brand-text"
      >
        <ChevronLeft className="size-3.5" aria-hidden="true" /> Movimentos
      </Link>
      <PageHeader
        eyebrow="Categorização"
        title="Categorizar com IA"
        description="Revise em lote os movimentos sem categoria (ou categorizados como Outros). A IA sugere e você confirma antes de salvar."
      />
      <CategorizeView movements={movs.items} categories={cats.items} />
    </div>
  );
}
