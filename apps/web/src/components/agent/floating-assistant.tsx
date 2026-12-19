"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Maximize2, Sparkles, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { browserApi } from "@/lib/api";
import type {
  ChatMessage,
  ChatThread,
  ChatThreadDetail,
  ChatThreadsResponse,
} from "@/lib/types";
import { cn } from "@/lib/utils";
import { AgentConversation } from "./agent-conversation";

type LoadStatus = "idle" | "loading" | "ready" | "error";

export function FloatingAssistant() {
  const pathname = usePathname();
  const fullScreenRoute = pathname === "/agente" || pathname.startsWith("/agente/");

  const [open, setOpen] = useState(false);
  const [openPath, setOpenPath] = useState<string | null>(null);
  const [mounted, setMounted] = useState(false);
  const [thread, setThread] = useState<ChatThread | null>(null);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [status, setStatus] = useState<LoadStatus>("idle");
  const [error, setError] = useState<string | null>(null);

  const triggerRef = useRef<HTMLButtonElement>(null);
  const panelRef = useRef<HTMLDivElement>(null);
  const wasOpenRef = useRef(false);
  const loadingRef = useRef(false);
  const requestIdRef = useRef(0);

  async function loadThread() {
    if (loadingRef.current) return;
    loadingRef.current = true;
    const requestId = ++requestIdRef.current;
    setStatus("loading");
    setError(null);
    try {
      const list = await browserApi<ChatThreadsResponse>("/v1/chat/threads");
      let target: ChatThread | undefined = list.items?.[0];
      let loadedMessages: ChatMessage[] = [];
      if (target) {
        try {
          const detail = await browserApi<ChatThreadDetail>(
            `/v1/chat/threads/${encodeURIComponent(target.id)}`,
          );
          target = detail.thread;
          loadedMessages = detail.messages ?? [];
        } catch (err) {
          if (!(err instanceof Error) || !("status" in err) || err.status !== 404) {
            throw err;
          }
          target = undefined;
        }
      }
      if (!target) {
        target = await browserApi<ChatThread>(
          "/v1/chat/threads",
          { method: "POST", body: JSON.stringify({}) },
          { silent: true },
        );
      }
      if (requestId !== requestIdRef.current) return;
      setThread(target);
      setMessages(loadedMessages);
      setStatus("ready");
    } catch (err) {
      if (requestId !== requestIdRef.current) return;
      setStatus("error");
      setError(
        err instanceof Error && err.message
          ? err.message
          : "Não foi possível abrir o assistente agora.",
      );
    } finally {
      if (requestId === requestIdRef.current) {
        loadingRef.current = false;
      }
    }
  }

  const isOpen = open && openPath === pathname && !fullScreenRoute;

  function openPanel() {
    setMounted(true);
    setOpenPath(pathname);
    setOpen(true);
    if (status === "idle" || status === "error") {
      void loadThread();
    }
  }

  useEffect(() => {
    if (isOpen === wasOpenRef.current) return;
    wasOpenRef.current = isOpen;
    if (isOpen) {
      panelRef.current?.focus();
    } else {
      triggerRef.current?.focus();
    }
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      event.preventDefault();
      setOpen(false);
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [isOpen]);

  if (fullScreenRoute) return null;

  const fullScreenHref = thread ? `/agente/${thread.id}` : "/agente";

  return (
    <>
      {!isOpen && (
        <button
          ref={triggerRef}
          type="button"
          data-testid="floating-assistant-toggle"
          aria-label="Abrir assistente"
          aria-controls="floating-assistant-panel"
          onClick={openPanel}
          className="fixed right-4 bottom-20 z-40 inline-flex h-14 items-center gap-2 rounded-full bg-brand-gradient px-4 text-sm font-bold text-white shadow-2xl transition hover:brightness-105 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background active:scale-[.98] md:right-6 md:bottom-6 md:px-5"
        >
          <Sparkles className="size-5" aria-hidden="true" />
          <span>Assistente</span>
        </button>
      )}

      {mounted && (
        <div
          ref={panelRef}
          id="floating-assistant-panel"
          data-testid="floating-assistant-panel"
          role="dialog"
          aria-label="Assistente financeiro"
          aria-hidden={!isOpen}
          tabIndex={-1}
          className={cn(
            "fixed left-3 right-3 bottom-20 z-50 flex h-[min(70dvh,32rem)] flex-col overflow-hidden rounded-2xl border bg-card text-card-foreground shadow-2xl outline-none",
            "md:left-auto md:right-6 md:bottom-6 md:h-[min(40rem,calc(100dvh-3rem))] md:w-[26rem]",
            "animate-in fade-in-0 slide-in-from-bottom-4 zoom-in-95 duration-200",
            !isOpen && "hidden",
          )}
        >
          <div className="flex shrink-0 items-center gap-2 border-b bg-card px-3 py-2.5">
            <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text">
              <Sparkles className="size-4" aria-hidden="true" />
            </span>
            <div className="min-w-0 flex-1">
              <h2 className="truncate font-display text-sm font-bold">Assistente</h2>
              <p className="truncate text-xs text-muted-foreground">
                Pergunte sobre suas finanças
              </p>
            </div>
            <Link
              href={fullScreenHref}
              data-testid="floating-assistant-expand"
              aria-label="Abrir em tela cheia"
              title="Abrir em tela cheia"
              className="inline-flex h-11 shrink-0 items-center gap-1.5 rounded-md px-2.5 text-xs font-semibold text-brand-text transition-colors hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
            >
              <Maximize2 className="size-4" aria-hidden="true" />
              <span>Tela cheia</span>
            </Link>
            <button
              type="button"
              onClick={() => setOpen(false)}
              aria-label="Fechar assistente"
              title="Fechar assistente"
              className="inline-flex size-11 shrink-0 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-accent hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
            >
              <X className="size-5" aria-hidden="true" />
            </button>
          </div>

          {status === "loading" && (
            <div
              role="status"
              aria-live="polite"
              className="flex min-h-0 flex-1 flex-col gap-3 p-4"
            >
              <div className="h-4 w-2/5 animate-pulse rounded bg-muted" />
              <div className="ml-auto h-10 w-3/5 animate-pulse rounded-2xl bg-muted" />
              <div className="h-20 w-4/5 animate-pulse rounded-2xl bg-muted" />
              <p className="mt-auto text-center text-xs text-muted-foreground">
                Preparando o assistente...
              </p>
            </div>
          )}

          {status === "error" && (
            <div
              role="alert"
              className="flex min-h-0 flex-1 flex-col items-center justify-center gap-3 p-5 text-center"
            >
              <p className="text-sm font-medium">Não foi possível abrir o assistente</p>
              <p className="text-xs text-muted-foreground">{error}</p>
              <Button variant="outline" className="h-11" onClick={() => void loadThread()}>
                Tentar novamente
              </Button>
            </div>
          )}

          {status === "ready" && thread && (
            <AgentConversation
              key={thread.id}
              threadId={thread.id}
              initialMessages={messages}
              compact
            />
          )}
        </div>
      )}
    </>
  );
}
