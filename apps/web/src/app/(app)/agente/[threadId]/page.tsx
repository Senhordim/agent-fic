import { notFound } from "next/navigation";
import { ApiError, appApi } from "@/lib/api-server";
import type { ChatThreadDetail, ChatThreadsResponse } from "@/lib/types";
import { AgentChat } from "@/components/agent/agent-chat";

export const dynamic = "force-dynamic";

export default async function AgenteThreadPage({
  params,
}: {
  params: Promise<{ threadId: string }>;
}) {
  const { threadId } = await params;
  let detail: ChatThreadDetail;
  let list: ChatThreadsResponse;
  try {
    [detail, list] = await Promise.all([
      appApi<ChatThreadDetail>(`/v1/chat/threads/${encodeURIComponent(threadId)}`),
      appApi<ChatThreadsResponse>("/v1/chat/threads"),
    ]);
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) {
      notFound();
    }
    throw err;
  }
  return (
    <AgentChat
      thread={detail.thread}
      initialMessages={detail.messages}
      threads={list.items}
    />
  );
}
