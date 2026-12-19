import Link from "next/link";
import { ChevronLeft } from "lucide-react";
import { appApi } from "@/lib/api-server";
import type { BankAccount, Category } from "@/lib/types";
import { ImportOfxView } from "@/components/ofx/import-ofx-view";
import { PageHeader } from "@/components/shell/page-header";

export const dynamic = "force-dynamic";

export default async function ImportarOfxPage() {
  const [accounts, categories, lastImport] = await Promise.all([
    appApi<{ items: BankAccount[] }>("/v1/bank-accounts"),
    appApi<{ items: Category[] }>("/v1/categories?include_archived=false"),
    appApi<{ last_imported_at: string | null }>("/v1/ofx/last-import"),
  ]);
  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <Link
        href="/mais"
        className="inline-flex items-center gap-0.5 text-xs font-medium text-muted-foreground hover:text-brand-text"
      >
        <ChevronLeft className="size-3.5" aria-hidden="true" /> Configurações
      </Link>
      <PageHeader
        eyebrow="Importação"
        title="Importar extrato"
        description="Importe o extrato da conta bancária, revise a conciliação com o que já existe e confirme. Valores e datas vêm direto do arquivo; a IA só sugere categorias."
      />
      <ImportOfxView accounts={accounts.items} categories={categories.items} lastImportedAt={lastImport.last_imported_at} />
    </div>
  );
}
