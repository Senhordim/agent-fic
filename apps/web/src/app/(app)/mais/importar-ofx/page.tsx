import Link from "next/link";
import { ChevronLeft } from "lucide-react";
import { appApi } from "@/lib/api-server";
import type { BankAccount, Category } from "@/lib/types";
import { ImportOfxView } from "@/components/ofx/import-ofx-view";

export const dynamic = "force-dynamic";

export default async function ImportarOfxPage() {
  const [accounts, categories] = await Promise.all([
    appApi<{ items: BankAccount[] }>("/v1/bank-accounts"),
    appApi<{ items: Category[] }>("/v1/categories?include_archived=false"),
  ]);
  return (
    <div className="space-y-4 px-4 py-5 md:mx-auto md:max-w-4xl md:px-6 md:py-8">
      <div className="space-y-1">
        <Link
          href="/mais"
          className="inline-flex items-center gap-0.5 text-xs text-muted-foreground"
        >
          <ChevronLeft className="size-3.5" aria-hidden="true" /> Mais
        </Link>
        <h1 className="text-lg font-semibold md:text-2xl">Importar OFX</h1>
        <p className="text-xs text-muted-foreground">
          Importe o extrato da conta bancária, revise a conciliação com o que já existe e
          confirme. Valores e datas vêm direto do arquivo; a IA só sugere categorias.
        </p>
      </div>
      <ImportOfxView accounts={accounts.items} categories={categories.items} />
    </div>
  );
}
