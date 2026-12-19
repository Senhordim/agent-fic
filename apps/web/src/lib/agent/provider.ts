import { createOpenRouter } from "@openrouter/ai-sdk-provider";

export class MissingOpenRouterKeyError extends Error {
  constructor() {
    super("OPENROUTER_API_KEY não configurada");
    this.name = "MissingOpenRouterKeyError";
  }
}

function cleanModelId(raw: string | undefined): string {
  return (raw ?? "").trim().replace(/^["']+|["']+$/g, "").trim();
}

export function chatModelId(): string {
  return cleanModelId(process.env.OPENROUTER_MODEL) || "openai/gpt-5-mini";
}

function fallbackModels(): string[] {
  return (process.env.OPENROUTER_MODEL_FALLBACKS ?? "")
    .split(",")
    .map((m) => cleanModelId(m))
    .filter(Boolean);
}

function dataCollectionPolicy(): "allow" | "deny" {
  return process.env.OPENROUTER_DATA_COLLECTION?.trim().toLowerCase() === "allow"
    ? "allow"
    : "deny";
}

function providerOrder(): string[] {
  return (process.env.OPENROUTER_PROVIDER_ORDER ?? "")
    .split(",")
    .map((p) => cleanModelId(p))
    .filter(Boolean);
}

/**
 * Modelo do OpenRouter com roteamento configurável.
 * Por padrão exige provedores sem coleta/treino (`data_collection: deny`);
 * `OPENROUTER_DATA_COLLECTION=allow` libera provedores que treinam (ex.: BYOK
 * DeepSeek) e `OPENROUTER_PROVIDER_ORDER` prioriza slugs de provedor (ex.: deepseek).
 */
export function chatModel() {
  const apiKey = process.env.OPENROUTER_API_KEY?.trim();
  if (!apiKey) {
    throw new MissingOpenRouterKeyError();
  }
  const baseURL = process.env.OPENROUTER_BASE_URL?.trim() || undefined;
  const openrouter = createOpenRouter({
    apiKey,
    ...(baseURL ? { baseURL } : {}),
    compatibility: "strict",
  });
  const fallbacks = fallbackModels();
  const order = providerOrder();
  return openrouter(chatModelId(), {
    provider: {
      data_collection: dataCollectionPolicy(),
      allow_fallbacks: true,
      ...(order.length > 0 ? { order } : {}),
    },
    usage: { include: true },
    ...(fallbacks.length > 0 ? { models: fallbacks } : {}),
  });
}
