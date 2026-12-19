"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ChevronRight, MessageSquare, Plus, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api";
import { createChatThread, formatChatDate } from "@/lib/agent/client";
import type { ChatThread } from "@/lib/types";

export function AgentHome({ threads }: { threads: ChatThread[] }) {
  const router = useRouter();
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function newThread() {
    setCreating(true);
    setError(null);
    try {
      const thread = await createChatThread();
      router.push(`/agente/${thread.id}`);
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível criar a conversa.",
      );
      setCreating(false);
    }
  }

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <div className="space-y-1">
        <div className="flex items-center gap-2">
          <Sparkles className="size-5 text-primary" aria-hidden="true" />
          <h1 className="text-lg font-semibold md:text-2xl">Assistente</h1>
        </div>
        <p className="text-xs text-muted-foreground">
          Converse sobre suas finanças, dívidas e metas. O assistente só consulta seus dados;
          ele não altera nada.
        </p>
      </div>

      {error && <p className="text-sm text-destructive">{error}</p>}

      {threads.length === 0 ? (
        <div className="space-y-3 rounded-lg border border-dashed bg-card p-5 text-center">
          <MessageSquare className="mx-auto size-8 text-muted-foreground" aria-hidden="true" />
          <div className="space-y-1">
            <p className="text-sm font-medium">Nenhuma conversa ainda</p>
            <p className="text-xs text-muted-foreground">
              Comece uma conversa para entender sua saúde financeira e planejar a quitação das
              dívidas.
            </p>
          </div>
          <Button className="h-11 w-full" onClick={newThread} disabled={creating}>
            <Plus className="size-4" aria-hidden="true" />
            {creating ? "Criando..." : "Nova conversa"}
          </Button>
        </div>
      ) : (
        <>
          <Button className="h-11 w-full" onClick={newThread} disabled={creating}>
            <Plus className="size-4" aria-hidden="true" />
            {creating ? "Criando..." : "Nova conversa"}
          </Button>
          <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
            {threads.map((t) => (
              <li key={t.id}>
                <Link
                  href={`/agente/${t.id}`}
                  className="flex items-center gap-3 px-4 py-3 active:bg-muted"
                >
                  <MessageSquare
                    className="size-4 shrink-0 text-muted-foreground"
                    aria-hidden="true"
                  />
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-sm font-medium">{t.title}</span>
                    <span className="block text-[11px] text-muted-foreground">
                      {formatChatDate(t.updated_at)}
                    </span>
                  </span>
                  <ChevronRight
                    className="size-4 shrink-0 text-muted-foreground"
                    aria-hidden="true"
                  />
                </Link>
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}
