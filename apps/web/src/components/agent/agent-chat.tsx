"use client";

import { useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import {
  Check,
  Copy,
  History,
  Plus,
  SendHorizontal,
  Sparkles,
} from "lucide-react";
import {
  ActionBarPrimitive,
  AssistantRuntimeProvider,
  ComposerPrimitive,
  MessagePrimitive,
  ThreadPrimitive,
  useAuiState,
  type TextMessagePartProps,
} from "@assistant-ui/react";
import {
  AssistantChatTransport,
  useChatRuntime,
} from "@assistant-ui/react-ai-sdk";
import type { UIMessage } from "ai";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api";
import { chatErrorMessage, createChatThread } from "@/lib/agent/client";
import type { ChatMessage, ChatThread } from "@/lib/types";
import { agentToolComponents, CompactToolFallback } from "./agent-cards";
import { AgentThreadsDrawer } from "./agent-threads-drawer";
import { MarkdownMessage } from "./markdown-message";

const SUGGESTIONS = [
  "Como está minha saúde financeira?",
  "Qual dívida quitar primeiro?",
  "Quanto sobra até o fim do mês?",
];

function ChatTextPart({ text }: TextMessagePartProps) {
  return <span className="whitespace-pre-wrap break-words">{text}</span>;
}

function AssistantTextPart({ text }: TextMessagePartProps) {
  return <MarkdownMessage text={text} />;
}

const assistantPartComponents = {
  Text: AssistantTextPart,
  tools: {
    by_name: agentToolComponents,
    Fallback: CompactToolFallback,
  },
};

function AssistantErrorText() {
  const error = useAuiState((s) => {
    const status = s.message.status;
    if (status?.type !== "incomplete" || status.reason !== "error") return null;
    return status.error ?? null;
  });
  return (
    <p
      role="alert"
      data-testid="agent-error"
      className="rounded-lg bg-destructive/10 px-3 py-2 text-xs text-destructive"
    >
      {chatErrorMessage(error)}
    </p>
  );
}

function ThinkingIndicator() {
  const thinking = useAuiState((s) => {
    if (!s.thread.isRunning) return false;
    const last = s.thread.messages[s.thread.messages.length - 1];
    if (!last || last.role !== "assistant") return true;
    return !last.parts.some((part) => {
      const type = (part as { type?: string }).type;
      return type !== "step-start" && type !== "reasoning";
    });
  });
  if (!thinking) return null;
  return (
    <div
      data-testid="agent-thinking"
      role="status"
      aria-live="polite"
      className="flex items-center gap-2 px-1 py-2 text-xs font-medium text-brand-text"
    >
      <span className="inline-flex items-center gap-1" aria-hidden="true">
        <span className="size-1.5 animate-bounce rounded-full bg-brand [animation-delay:-0.3s]" />
        <span className="size-1.5 animate-bounce rounded-full bg-brand [animation-delay:-0.15s]" />
        <span className="size-1.5 animate-bounce rounded-full bg-brand" />
      </span>
      Assistente digitando...
    </div>
  );
}

function UserMessage() {
  return (
    <MessagePrimitive.Root className="flex justify-end py-1.5">
      <div className="max-w-[85%] rounded-2xl rounded-br-sm bg-primary px-3.5 py-2 text-sm text-primary-foreground">
        <MessagePrimitive.Parts components={{ Text: ChatTextPart }} />
      </div>
    </MessagePrimitive.Root>
  );
}

function AssistantMessage() {
  return (
    <MessagePrimitive.Root className="flex justify-start py-1.5">
      <div className="w-full min-w-0 max-w-[92%] space-y-1 text-sm">
        <MessagePrimitive.Parts components={assistantPartComponents} />
        <MessagePrimitive.Error>
          <AssistantErrorText />
        </MessagePrimitive.Error>
        <div className="flex items-center justify-start pt-0.5">
          <ActionBarPrimitive.Root hideWhenRunning>
            <ActionBarPrimitive.Copy
              copiedDuration={2000}
              aria-label="Copiar resposta"
              title="Copiar resposta"
              className="group inline-flex size-11 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-accent hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
            >
              <Copy className="size-4 group-data-[copied=true]:hidden" aria-hidden="true" />
              <Check
                className="hidden size-4 text-brand-text group-data-[copied=true]:block"
                aria-hidden="true"
              />
              <span className="sr-only">Copiar resposta</span>
            </ActionBarPrimitive.Copy>
          </ActionBarPrimitive.Root>
        </div>
      </div>
    </MessagePrimitive.Root>
  );
}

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

  const transport = useMemo(
    () =>
      new AssistantChatTransport({
        api: "/api/chat",
        body: { threadId: thread.id },
      }),
    [thread.id],
  );

  const runtime = useChatRuntime({
    transport,
    messages: initialMessages as unknown as UIMessage[],
    onFinish: () => router.refresh(),
  });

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
    <AssistantRuntimeProvider runtime={runtime}>
      <div className="flex h-[calc(100dvh-10rem)] flex-col overflow-hidden md:h-[calc(100dvh-2rem)] md:py-2">
        <div className="flex items-center gap-2 border-b px-3 py-2">
          <h1 className="min-w-0 flex-1 truncate font-display text-base font-bold">{thread.title}</h1>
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

        <ThreadPrimitive.Root className="flex min-h-0 flex-1 flex-col">
          <ThreadPrimitive.Viewport
            autoScroll
            turnAnchor="bottom"
            className="flex-1 overflow-y-auto px-3 py-2"
          >
            <ThreadPrimitive.Empty>
              <div
                className="flex flex-col items-center gap-3 py-10 text-center"
                data-testid="agent-empty"
              >
                <span className="flex size-12 items-center justify-center rounded-full bg-brand-soft text-brand-text"><Sparkles className="size-6" aria-hidden="true" /></span>
                <div className="space-y-1">
                  <p className="text-sm font-medium">Pergunte sobre suas finanças</p>
                  <p className="text-xs text-muted-foreground">
                    O assistente consulta seus dados e explica em linguagem simples.
                  </p>
                </div>
                <div className="flex flex-wrap justify-center gap-2">
                  {SUGGESTIONS.map((prompt) => (
                    <ThreadPrimitive.Suggestion
                      key={prompt}
                      prompt={prompt}
                      send
                      className="inline-flex min-h-11 items-center rounded-full border border-border bg-background px-4 py-2 text-xs font-medium text-foreground transition-colors hover:bg-accent active:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
                    >
                      {prompt}
                    </ThreadPrimitive.Suggestion>
                  ))}
                </div>
              </div>
            </ThreadPrimitive.Empty>
            <ThreadPrimitive.Messages
              components={{
                UserMessage,
                AssistantMessage,
              }}
            />
            <ThinkingIndicator />
          </ThreadPrimitive.Viewport>

          <ComposerPrimitive.Root className="flex items-end gap-2 border-t bg-background px-3 py-2.5">
            <ComposerPrimitive.Input
              rows={1}
              aria-label="Mensagem para o assistente"
              placeholder="Pergunte sobre suas finanças..."
              className="max-h-32 min-h-11 flex-1 resize-none rounded-md border border-input bg-muted px-3 py-2 text-base outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 md:text-sm dark:bg-card"
            />
            <ComposerPrimitive.Send
              aria-label="Enviar mensagem"
              className="inline-flex size-11 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground transition active:scale-95 disabled:opacity-40"
            >
              <SendHorizontal className="size-4" aria-hidden="true" />
              <span className="sr-only">Enviar</span>
            </ComposerPrimitive.Send>
          </ComposerPrimitive.Root>
        </ThreadPrimitive.Root>
      </div>
      <AgentThreadsDrawer
        open={drawerOpen}
        onOpenChange={setDrawerOpen}
        threads={threads}
        currentThreadId={thread.id}
      />
    </AssistantRuntimeProvider>
  );
}
