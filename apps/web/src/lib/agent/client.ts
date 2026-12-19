import { browserApi } from "@/lib/api";
import type { ChatThread } from "@/lib/types";

/** Cria uma nova conversa do assistente para o usuário atual. */
export async function createChatThread(): Promise<ChatThread> {
  return browserApi<ChatThread>("/v1/chat/threads", {
    method: "POST",
    body: JSON.stringify({}),
  });
}

const dateTimeFormatter = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "America/Sao_Paulo",
  day: "2-digit",
  month: "short",
  hour: "2-digit",
  minute: "2-digit",
});

export function formatChatDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return dateTimeFormatter.format(d);
}

/** Extrai a mensagem amigável do envelope de erro (HTTP ou stream) sem expor stack. */
export function chatErrorMessage(error: unknown): string {
  const parseRaw = (raw: string): string | null => {
    try {
      const data = JSON.parse(raw) as { error?: { message?: unknown } };
      if (typeof data?.error?.message === "string" && data.error.message.trim()) {
        return data.error.message;
      }
    } catch {
      // não é JSON
    }
    if (raw.trim() && raw.length <= 200 && !raw.trim().startsWith("{")) {
      return raw;
    }
    return null;
  };
  if (typeof error === "string") {
    const fromRaw = parseRaw(error);
    if (fromRaw) return fromRaw;
  }
  if (error && typeof error === "object") {
    const e = error as { responseBody?: unknown; message?: unknown };
    if (typeof e.responseBody === "string") {
      const fromBody = parseRaw(e.responseBody);
      if (fromBody) return fromBody;
    }
    if (typeof e.message === "string") {
      const fromMessage = parseRaw(e.message);
      if (fromMessage) return fromMessage;
    }
  }
  return "O assistente está indisponível no momento. Tente novamente.";
}
