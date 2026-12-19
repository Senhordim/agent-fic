import { describe, expect, it } from "vitest";
import { chunkEntries, heuristicCategorySuggestions } from "./categorize-fallback";

describe("categorize fallback", () => {
  it("divide entradas em chunks", () => {
    const chunks = chunkEntries([1, 2, 3, 4, 5], 2);
    expect(chunks).toEqual([[1, 2], [3, 4], [5]]);
  });

  it("sugere categorias por palavras-chave respeitando o tipo", () => {
    const categories = [
      { id: "m", name: "Mercado", kind: "expense" as const },
      { id: "t", name: "Transporte", kind: "expense" as const },
      { id: "s", name: "Salário", kind: "income" as const },
      { id: "o", name: "Outros", kind: "expense" as const },
    ];
    const suggestions = heuristicCategorySuggestions(
      [
        { id: "1", kind: "expense", description: "SUPERMERCADO EXTRA" },
        { id: "2", kind: "income", description: "Salario ACME" },
        { id: "3", kind: "expense", description: "Uber do Brasil" },
        { id: "4", kind: "expense", description: "Coisa aleatória" },
        { id: "5", kind: "expense", description: "Salario ACME" },
      ],
      categories,
    );
    expect(suggestions).toEqual([
      { fitid: "1", category_id: "m" },
      { fitid: "2", category_id: "s" },
      { fitid: "3", category_id: "t" },
    ]);
  });
});
