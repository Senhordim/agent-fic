import { goFetch } from "@/lib/agent/api";
import { chatModelId } from "@/lib/agent/provider";

export class LlmUsageError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code: string,
  ) {
    super(message);
    this.name = "LlmUsageError";
  }
}

export function chatRateLimitPerHour(): number {
  const raw = process.env.CHAT_RATE_LIMIT_PER_HOUR;
  if (!raw) return 20;
  const n = Number.parseInt(raw, 10);
  return Number.isFinite(n) && n >= 1 && n <= 1000 ? n : 20;
}

type ReserveResponse = {
  id?: string;
  used?: number;
  limit?: number;
  error?: { code?: string; message?: string };
};

export async function reserveLlmUsage(
  cookie: string,
  opts: { model?: string; limit?: number; threadId?: string } = {},
): Promise<{ id: string; used: number; limit: number }> {
  const model = opts.model ?? chatModelId();
  const limit = opts.limit ?? chatRateLimitPerHour();
  const res = await goFetch<ReserveResponse>(cookie, "/v1/llm-usage/reserve", {
    method: "POST",
    body: JSON.stringify({
      model,
      limit,
      ...(opts.threadId ? { thread_id: opts.threadId } : {}),
    }),
  });
  if (!res.ok) {
    const message =
      res.data?.error?.message ??
      (res.status === 429
        ? "Limite de mensagens por hora atingido. Tente novamente mais tarde."
        : "Não foi possível reservar a cota do assistente agora.");
    throw new LlmUsageError(message, res.status, res.data?.error?.code ?? "upstream_error");
  }
  if (!res.data?.id) {
    throw new LlmUsageError("Reserva de uso inválida.", 502, "upstream_error");
  }
  return {
    id: res.data.id,
    used: res.data.used ?? 0,
    limit: res.data.limit ?? limit,
  };
}

export async function completeLlmUsage(
  cookie: string,
  id: string,
  data: {
    model: string;
    input_tokens: number;
    output_tokens: number;
    cost_usd: number;
    latency_ms: number;
  },
): Promise<void> {
  await goFetch(cookie, `/v1/llm-usage/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify(data),
  });
}

type UsageLike = {
  inputTokens?: number;
  outputTokens?: number;
  promptTokens?: number;
  completionTokens?: number;
};

function stepCost(providerMetadata: unknown): number {
  const meta = providerMetadata as
    | { openrouter?: { usage?: { cost?: unknown } } }
    | undefined;
  const cost = meta?.openrouter?.usage?.cost;
  return typeof cost === "number" && Number.isFinite(cost) && cost >= 0 ? cost : 0;
}

export async function extractGenerateUsage(
  result: unknown,
): Promise<{ inputTokens: number; outputTokens: number; costUsd: number }> {
  const r = result as { usage?: unknown; steps?: unknown };
  let usage: UsageLike | undefined;
  try {
    usage = (await Promise.resolve(r.usage)) as UsageLike | undefined;
  } catch {
    usage = undefined;
  }
  const inputTokens = Math.max(0, Math.trunc(usage?.inputTokens ?? usage?.promptTokens ?? 0));
  const outputTokens = Math.max(0, Math.trunc(usage?.outputTokens ?? usage?.completionTokens ?? 0));
  let costUsd = 0;
  try {
    const steps = (await Promise.resolve(r.steps)) as unknown[];
    if (Array.isArray(steps)) {
      costUsd = steps.reduce<number>(
        (sum, step) => sum + stepCost((step as { providerMetadata?: unknown })?.providerMetadata),
        0,
      );
    }
  } catch {
    costUsd = 0;
  }
  return { inputTokens, outputTokens, costUsd };
}

/** Reserva cota antes de chamar o modelo, executa e completa o uso (em erro completa com zeros). */
export async function meteredGenerate<T>(
  cookie: string,
  run: () => Promise<T>,
): Promise<T> {
  const model = chatModelId();
  const reservation = await reserveLlmUsage(cookie, { model });
  const startedAt = Date.now();
  try {
    const result = await run();
    const usage = await extractGenerateUsage(result);
    await completeLlmUsage(cookie, reservation.id, {
      model,
      input_tokens: usage.inputTokens,
      output_tokens: usage.outputTokens,
      cost_usd: usage.costUsd,
      latency_ms: Math.max(0, Date.now() - startedAt),
    }).catch(() => {});
    return result;
  } catch (err) {
    await completeLlmUsage(cookie, reservation.id, {
      model,
      input_tokens: 0,
      output_tokens: 0,
      cost_usd: 0,
      latency_ms: Math.max(0, Date.now() - startedAt),
    }).catch(() => {});
    throw err;
  }
}
