// @vitest-environment node
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { NextRequest } from "next/server";

const goFetchMock = vi.fn();
const generateTextMock = vi.fn();
const meteredGenerateMock = vi.fn(async (_cookie: string, run: () => Promise<unknown>) => run());

vi.mock("@/lib/agent/api", () => ({ goFetch: (...args: unknown[]) => goFetchMock(...args) }));
vi.mock("@/lib/agent/provider", () => ({
  chatModel: () => ({ modelId: "fake/model" }),
  chatModelId: () => "fake/model",
}));
vi.mock("@/lib/agent/usage", () => {
  class LlmUsageError extends Error {
    constructor(
      message: string,
      readonly status: number,
      readonly code: string,
    ) {
      super(message);
      this.name = "LlmUsageError";
    }
  }
  return {
    LlmUsageError,
    meteredGenerate: (...args: unknown[]) => meteredGenerateMock(...(args as [string, () => Promise<unknown>])),
  };
});
vi.mock("ai", () => ({ generateText: (...args: unknown[]) => generateTextMock(...args) }));

import { LlmUsageError } from "@/lib/agent/usage";
import { POST } from "./route";

const categories = [
  { id: "cat-mercado", name: "Mercado", kind: "expense", archived_at: null },
  { id: "cat-outros", name: "Outros", kind: "expense", archived_at: null },
  { id: "cat-salario", name: "Salário", kind: "income", archived_at: null },
];

function request(entries: { id: string; kind: "income" | "expense"; description: string }[]) {
  return new NextRequest("http://localhost/api/categorize", {
    method: "POST",
    headers: { "content-type": "application/json", cookie: "session=abc" },
    body: JSON.stringify({ entries }),
  });
}

beforeEach(() => {
  goFetchMock.mockReset();
  generateTextMock.mockReset();
  meteredGenerateMock.mockClear();
  goFetchMock.mockImplementation(async (_cookie: string, path: string) => {
    if (path.startsWith("/v1/categories")) {
      return { ok: true, status: 200, data: { items: categories } };
    }
    if (path.startsWith("/v1/category-rules")) {
      return { ok: true, status: 200, data: { items: [] } };
    }
    return { ok: false, status: 404, data: {} };
  });
});

afterEach(() => {
  vi.useRealTimers();
});

describe("POST /api/categorize", () => {
  it("aplica fallback por palavras-chave quando a IA falha depois das tentativas", async () => {
    generateTextMock.mockRejectedValue(new Error("The operation was aborted due to timeout"));

    const res = await POST(
      request([{ id: "t1", kind: "expense", description: "SUPERMERCADO EXTRA" }]),
    );
    const body = (await res.json()) as {
      suggestions: { fitid: string; category_id: string }[];
      error?: string;
    };

    expect(res.status).toBe(200);
    expect(generateTextMock).toHaveBeenCalledTimes(2);
    expect(body.suggestions).toEqual([{ fitid: "t1", category_id: "cat-mercado" }]);
    expect(body.error).toMatch(/sugestões básicas/);
  });

  it("retorna as sugestões da IA quando ela responde", async () => {
    generateTextMock.mockResolvedValue({
      text: JSON.stringify({
        suggestions: [{ fitid: "t1", category_id: "cat-salario" }],
      }),
    });

    const res = await POST(request([{ id: "t1", kind: "income", description: "Crédito" }]));
    const body = (await res.json()) as {
      suggestions: { fitid: string; category_id: string }[];
      error?: string;
    };

    expect(res.status).toBe(200);
    expect(body).toEqual({
      suggestions: [{ fitid: "t1", category_id: "cat-salario" }],
    });
    expect(generateTextMock).toHaveBeenCalledTimes(1);
  });

  it("divide entradas em chunks e agrega sugestões de todos", async () => {
    generateTextMock.mockImplementation(async (opts: { prompt: string }) => {
      const payload = JSON.parse(opts.prompt.replace(/^MOVES_CATEGORIZE\n/, "")) as {
        entries: { fitid: string }[];
      };
      return {
        text: JSON.stringify({
          suggestions: payload.entries.map((e) => ({
            fitid: e.fitid,
            category_id: "cat-mercado",
          })),
        }),
      };
    });
    const entries = Array.from({ length: 30 }, (_, i) => ({
      id: `t${i}`,
      kind: "expense" as const,
      description: `Compra ${i}`,
    }));

    const res = await POST(request(entries));
    const body = (await res.json()) as {
      suggestions: { fitid: string; category_id: string }[];
    };

    expect(res.status).toBe(200);
    expect(generateTextMock).toHaveBeenCalledTimes(2);
    expect(body.suggestions).toHaveLength(30);
  });

  it("propaga 429 quando a cota de IA esgota sem sugestões", async () => {
    meteredGenerateMock.mockRejectedValue(
      new LlmUsageError("Limite de mensagens por hora atingido.", 429, "rate_limited"),
    );

    const res = await POST(
      request([{ id: "t1", kind: "expense", description: "Compra aleatória" }]),
    );

    expect(res.status).toBe(429);
  });
});
