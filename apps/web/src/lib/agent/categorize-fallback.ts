export type CategorizeEntry = {
  id: string;
  kind: "income" | "expense";
  description: string;
};

export type CategorizeCategory = {
  id: string;
  name: string;
  kind: "income" | "expense";
};

export type CategorySuggestion = {
  fitid: string;
  category_id: string;
};

function normalize(value: string): string {
  return value
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase();
}

const KEYWORDS: Record<string, string[]> = {
  mercado: [
    "supermercado",
    "mercado",
    "padaria",
    "feira",
    "hortifruti",
    "acougue",
    "carrefour",
    "assai",
    "extra",
    "atacadao",
  ],
  transporte: ["uber", "99", "taxi", "posto", "gasolina", "etanol", "combustivel", "estacionamento", "pedagio"],
  lazer: ["cinema", "restaurante", "lanche", "ifood", "bar", "cafe", "viagem", "show", "palato"],
  saude: ["farmacia", "drogaria", "hospital", "clinica", "exame"],
  moradia: ["aluguel", "condominio", "energia", "luz", "agua", "internet", "gas"],
  assinaturas: ["netflix", "spotify", "prime", "streaming", "assinatura"],
  educacao: ["escola", "curso", "faculdade", "livro", "colegio"],
  salario: ["salario", "folha", "pagamento"],
  "outros ganhos": ["freela", "bonus", "renda", "reembolso"],
};

export function chunkEntries<T>(items: T[], size: number): T[][] {
  const chunkSize = Math.max(1, size);
  const chunks: T[][] = [];
  for (let i = 0; i < items.length; i += chunkSize) {
    chunks.push(items.slice(i, i + chunkSize));
  }
  return chunks;
}

/** Sugestões locais determinísticas usadas como fallback quando a IA falha/demora. */
export function heuristicCategorySuggestions(
  entries: CategorizeEntry[],
  categories: CategorizeCategory[],
): CategorySuggestion[] {
  const usable = categories.filter((c) => normalize(c.name) !== "outros" && normalize(c.name) !== "outros ganhos");
  const out: CategorySuggestion[] = [];
  for (const entry of entries) {
    const text = normalize(entry.description);
    let chosen: CategorizeCategory | undefined;
    for (const category of usable) {
      if (category.kind !== entry.kind) continue;
      const catName = normalize(category.name);
      const terms = KEYWORDS[catName] ?? [catName];
      if (terms.some((term) => term.length >= 3 && text.includes(term))) {
        chosen = category;
        break;
      }
    }
    if (chosen) out.push({ fitid: entry.id, category_id: chosen.id });
  }
  return out;
}
