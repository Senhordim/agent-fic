"use client";

import { useMemo } from "react";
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
import {
  Check,
  Copy,
  SendHorizontal,
  Sparkles,
} from "lucide-react";
import { chatErrorMessage } from "@/lib/agent/client";
import type { ChatMessage } from "@/lib/types";
import { agentToolComponents, CompactToolFallback } from "./agent-cards";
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

export function AgentConversation({
  threadId,
  initialMessages,
  onFinish,
  compact = false,
}: {
  threadId: string;
  initialMessages: ChatMessage[];
  onFinish?: () => void;
  compact?: boolean;
}) {
  const transport = useMemo(
    () =>
      new AssistantChatTransport({
        api: "/api/chat",
        body: { threadId },
      }),
    [threadId],
  );

  const runtime = useChatRuntime({
    transport,
    messages: initialMessages as unknown as UIMessage[],
    onFinish,
  });

  return (
    <AssistantRuntimeProvider runtime={runtime}>
      <ThreadPrimitive.Root className="flex min-h-0 flex-1 flex-col">
        <ThreadPrimitive.Viewport
          autoScroll
          turnAnchor="bottom"
          className="flex-1 overflow-y-auto px-3 py-2"
        >
          <ThreadPrimitive.Empty>
            <div
              className={
                compact
                  ? "flex flex-col items-center gap-2.5 py-6 text-center"
                  : "flex flex-col items-center gap-3 py-10 text-center"
              }
              data-testid="agent-empty"
            >
              <span className="flex size-12 items-center justify-center rounded-full bg-brand-soft text-brand-text">
                <Sparkles className="size-6" aria-hidden="true" />
              </span>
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
    </AssistantRuntimeProvider>
  );
}
