"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { History, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api";
import { createChatThread } from "@/lib/agent/client";
import type { ChatMessage, ChatThread } from "@/lib/types";
import { AgentConversation } from "./agent-conversation";
import { AgentThreadsDrawer } from "./agent-threads-drawer";

export function AgentChat({
  thread,
  initialMessages,
  threads,
}: {
  thread: ChatThread;
  initialMessages: ChatMessage[];
  threads: ChatThread[];
}) {
  const router = useRouter();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState<string | null>(null);

  async function newThread() {
    setCreating(true);
    setCreateError(null);
    try {
      const created = await createChatThread();
      router.push(`/agente/${created.id}`);
    } catch (err) {
      setCreateError(
        err instanceof ApiError ? err.message : "Não foi possível criar a conversa.",
      );
      setCreating(false);
    }
  }

  return (
    <>
      <div className="flex h-[calc(100dvh-10rem)] flex-col overflow-hidden md:h-[calc(100dvh-2rem)] md:py-2">
        <div className="flex items-center gap-2 border-b px-3 py-2">
          <h1 className="min-w-0 flex-1 truncate font-display text-base font-bold">
            {thread.title}
          </h1>
          <Button
            variant="outline"
            className="h-11"
            onClick={() => setDrawerOpen(true)}
            aria-label="Conversas"
          >
            <History className="size-3.5" aria-hidden="true" />
            <span>Conversas</span>
          </Button>
          <Button
            variant="outline"
            size="icon"
            className="size-11 shrink-0"
            onClick={newThread}
            disabled={creating}
            aria-label="Nova conversa"
            title="Nova conversa"
          >
            <Plus className="size-3.5" aria-hidden="true" />
          </Button>
        </div>
        {createError && (
          <p className="px-3 pt-2 text-xs text-destructive">{createError}</p>
        )}

        <AgentConversation
          key={thread.id}
          threadId={thread.id}
          initialMessages={initialMessages}
          onFinish={() => router.refresh()}
        />
      </div>
      <AgentThreadsDrawer
        open={drawerOpen}
        onOpenChange={setDrawerOpen}
        threads={threads}
        currentThreadId={thread.id}
      />
    </>
  );
}
