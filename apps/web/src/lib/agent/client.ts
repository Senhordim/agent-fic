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
