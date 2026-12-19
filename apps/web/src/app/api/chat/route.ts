import type { NextRequest } from "next/server";
import {
  consumeStream,
  convertToModelMessages,
  generateId,
  stepCountIs,
  streamText,
  type LanguageModelUsage,
  type UIMessage,
} from "ai";
import { z } from "zod";
import { goFetch, type GoResult } from "@/lib/agent/api";
import { completeLlmUsage, LlmUsageError, reserveLlmUsage } from "@/lib/agent/usage";
import {
  chatModel,
  chatModelId,
  MissingOpenRouterKeyError,
} from "@/lib/agent/provider";
import { SYSTEM_PROMPT } from "@/lib/agent/prompt";
import { buildTools } from "@/lib/agent/tools";

export const runtime = "nodejs";
export const maxDuration = 90;

const UUID_RE =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const MAX_HISTORY = 40;

const incomingMessageSchema = z
  .object({
    id: z.string().min(1).max(120),
    role: z.enum(["user", "assistant"]),
    parts: z
      .array(
        z
          .object({
            type: z.string().min(1),
          })
          .passthrough(),
      )
      .max(100),
  })
  .passthrough();

const chatBodySchema = z.object({
  threadId: z.string().regex(UUID_RE),
  messages: z.array(incomingMessageSchema).min(1).max(200),
});


const defaultRateLimit = 20;

function errorResponse(status: number, code: string, message: string): Response {
  return Response.json({ error: { code, message } }, { status });
}

function parseRateLimit(raw: string | undefined): number {
  if (!raw) return defaultRateLimit;
  const n = Number.parseInt(raw, 10);
  if (!Number.isFinite(n) || n < 1 || n > 1000) return defaultRateLimit;
  return n;
}

function mapAuthError(res: GoResult<unknown>): Response | null {
  if (res.status === 401) {
    return errorResponse(401, "unauthorized", "Faça login para continuar.");
  }
  if (res.status === 403) {
    return errorResponse(
      403,
      "household_required",
      "Crie ou entre em uma casa para usar o assistente.",
    );
  }
  return null;
}

function stepCostUsd(providerMetadata: unknown): number {
  const meta = providerMetadata as
    | { openrouter?: { usage?: { cost?: unknown } } }
    | undefined;
  const cost = meta?.openrouter?.usage?.cost;
  return typeof cost === "number" && Number.isFinite(cost) && cost >= 0 ? cost : 0;
}

export async function POST(req: NextRequest): Promise<Response> {
  let body: unknown;
  try {
    body = await req.json();
  } catch {
    return errorResponse(400, "validation_error", "Corpo JSON inválido.");
  }
  const parsed = chatBodySchema.safeParse(body);
  if (!parsed.success) {
    return errorResponse(
      400,
      "validation_error",
      "Informe threadId válido e ao menos uma mensagem.",
    );
  }
  const { threadId } = parsed.data;
  const cookie = req.headers.get("cookie") ?? "";

  // A thread é sempre validada no Go (sessão, casa e dono da conversa).
  const threadRes = await goFetch(cookie, `/v1/chat/threads/${threadId}`);
  if (!threadRes.ok) {
    const authErr = mapAuthError(threadRes);
    if (authErr) return authErr;
    if (threadRes.status === 404) {
      return errorResponse(404, "not_found", "Conversa não encontrada.");
    }
    return errorResponse(
      502,
      "upstream_error",
      "Não foi possível validar a conversa agora.",
    );
  }

  let model;
  try {
    model = chatModel();
  } catch (err) {
    if (err instanceof MissingOpenRouterKeyError) {
      return errorResponse(
        503,
        "assistant_unavailable",
        "Assistente indisponível: configure OPENROUTER_API_KEY.",
      );
    }
    throw err;
  }

  const limit = parseRateLimit(process.env.CHAT_RATE_LIMIT_PER_HOUR);
  let reservationId = "";
  try {
    const reservation = await reserveLlmUsage(cookie, {
      model: chatModelId(),
      limit,
      threadId,
    });
    reservationId = reservation.id;
  } catch (err) {
    if (err instanceof LlmUsageError) {
      if (err.status === 401) return errorResponse(401, "unauthorized", "Faça login para continuar.");
      if (err.status === 403) {
        return errorResponse(
          403,
          "household_required",
          "Crie ou entre em uma casa para usar o assistente.",
        );
      }
      if (err.status === 429) return errorResponse(429, "rate_limited", err.message);
      return errorResponse(502, "upstream_error", err.message);
    }
    return errorResponse(502, "upstream_error", "Não foi possível verificar o limite de mensagens agora.");
  }

  const tools = buildTools(cookie);
  const recent = parsed.data.messages.slice(-MAX_HISTORY) as unknown as UIMessage[];
  let modelMessages;
  try {
    modelMessages = await convertToModelMessages(recent, { tools });
  } catch {
    return errorResponse(
      400,
      "validation_error",
      "Não foi possível interpretar o histórico de mensagens.",
    );
  }

  const startedAt = Date.now();
  const modelId = chatModelId();
  let capturedUsage: LanguageModelUsage | undefined;
  let capturedCostUsd = 0;

  const result = streamText({
    model,
    system: SYSTEM_PROMPT,
    messages: modelMessages,
    tools,
    stopWhen: stepCountIs(8),
    temperature: 0.2,
    maxOutputTokens: 1200,
    abortSignal: AbortSignal.timeout(90_000),
    onEnd: (event) => {
      capturedUsage = event.usage;
      capturedCostUsd = (event.steps ?? []).reduce(
        (sum, step) => sum + stepCostUsd(step.providerMetadata),
        0,
      );
    },
    onError: ({ error }) => {
      // Loga apenas status/mensagem do provedor, sem corpo de requisição nem credenciais.
      const statusCode = (error as { statusCode?: unknown } | undefined)?.statusCode;
      const status = typeof statusCode === "number" ? ` (HTTP ${statusCode})` : "";
      const message = (error instanceof Error ? error.message : "").slice(0, 300);
      console.error(`[agent] erro ao gerar resposta do assistente${status}: ${message}`);
    },
  });

  return result.toUIMessageStreamResponse({
    originalMessages: recent,
    generateMessageId: generateId,
    consumeSseStream: consumeStream,
    onError: () => "O assistente está indisponível no momento. Tente novamente.",
    onEnd: async ({ messages: finalMessages }) => {
      try {
        const persistable = finalMessages
          .filter((m) => m.role === "user" || m.role === "assistant")
          .map((m) => ({ id: m.id, role: m.role, parts: m.parts }));

        let inputTokens = capturedUsage?.inputTokens ?? 0;
        let outputTokens = capturedUsage?.outputTokens ?? 0;
        let costUsd = capturedCostUsd;
        if (!capturedUsage) {
          try {
            const usage = await result.usage;
            inputTokens = usage.inputTokens ?? 0;
            outputTokens = usage.outputTokens ?? 0;
          } catch {
            // sem usage disponível (ex.: erro do provedor); registra zeros
          }
        }
        if (costUsd === 0) {
          try {
            const steps = await result.steps;
            costUsd = steps.reduce(
              (sum, step) => sum + stepCostUsd(step.providerMetadata),
              0,
            );
          } catch {
            costUsd = 0;
          }
        }

        const [messagesRes, usageRes] = await Promise.all([
          goFetch(cookie, `/v1/chat/threads/${threadId}/messages`, {
            method: "PUT",
            body: JSON.stringify({ messages: persistable }),
          }),
          completeLlmUsage(cookie, reservationId, {
            model: modelId,
            input_tokens: Math.max(0, Math.trunc(inputTokens)),
            output_tokens: Math.max(0, Math.trunc(outputTokens)),
            cost_usd: Math.max(0, costUsd),
            latency_ms: Math.max(0, Date.now() - startedAt),
          })
            .then(() => ({ ok: true, status: 204 }))
            .catch(() => ({ ok: false, status: 502 })),
        ]);
        if (!messagesRes.ok) {
          console.error(
            `[agent] falha ao persistir mensagens (HTTP ${messagesRes.status})`,
          );
        }
        if (!usageRes.ok) {
          console.error(`[agent] falha ao registrar uso (HTTP ${usageRes.status})`);
        }
      } catch {
        console.error("[agent] falha ao persistir resultado do chat");
      }
    },
  });
}
