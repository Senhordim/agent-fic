"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { MessageSquare, Plus } from "lucide-react";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api";
import { createChatThread, formatChatDate } from "@/lib/agent/client";
import type { ChatThread } from "@/lib/types";
import { cn } from "@/lib/utils";

export function AgentThreadsDrawer({
  open,
  onOpenChange,
  threads,
  currentThreadId,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  threads: ChatThread[];
  currentThreadId?: string;
}) {
  const router = useRouter();
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function newThread() {
    setCreating(true);
    setError(null);
    try {
      const thread = await createChatThread();
      onOpenChange(false);
      router.push(`/agente/${thread.id}`);
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível criar a conversa.",
      );
      setCreating(false);
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent
        side="right"
        className="w-[85%] max-w-sm gap-3 overflow-y-auto p-0"
      >
        <SheetHeader className="gap-1 border-b p-4 pr-12 text-left">
          <SheetTitle>Conversas</SheetTitle>
          <SheetDescription>Seu histórico com o assistente</SheetDescription>
        </SheetHeader>
        <div className="space-y-3 px-4 pb-6">
          <Button className="h-11 w-full" onClick={newThread} disabled={creating}>
            <Plus className="size-4" aria-hidden="true" />
            {creating ? "Criando..." : "Nova conversa"}
          </Button>
          {error && <p className="text-xs text-destructive">{error}</p>}
          {threads.length === 0 ? (
            <p className="text-xs text-muted-foreground">Nenhuma conversa ainda.</p>
          ) : (
            <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
              {threads.map((t) => (
                <li key={t.id}>
                  <Link
                    href={`/agente/${t.id}`}
                    onClick={() => onOpenChange(false)}
                    className={cn(
                      "flex items-start gap-2.5 px-3 py-2.5 active:bg-muted",
                      t.id === currentThreadId && "bg-muted/60",
                    )}
                  >
                    <MessageSquare
                      className="mt-0.5 size-4 shrink-0 text-muted-foreground"
                      aria-hidden="true"
                    />
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-sm font-medium">{t.title}</span>
                      <span className="block text-[11px] text-muted-foreground">
                        {formatChatDate(t.updated_at)}
                      </span>
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
          <Link
            href="/agente"
            onClick={() => onOpenChange(false)}
            className="block text-center text-xs font-medium text-brand-text"
          >
            Ver todas as conversas
          </Link>
        </div>
      </SheetContent>
    </Sheet>
  );
}
