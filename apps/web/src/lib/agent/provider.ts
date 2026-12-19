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

/** Modelo do OpenRouter com roteamento sem coleta de dados e fallback permitido. */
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
  return openrouter(chatModelId(), {
    provider: { data_collection: "deny", allow_fallbacks: true },
    usage: { include: true },
    ...(fallbacks.length > 0 ? { models: fallbacks } : {}),
  });
}
