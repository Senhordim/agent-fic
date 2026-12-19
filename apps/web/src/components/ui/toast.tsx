"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { AlertCircle, CheckCircle2, Info, X } from "lucide-react";
import { cn } from "@/lib/utils";

export type ToastVariant = "success" | "error" | "info";

export type ToastInput = {
  title: string;
  description?: string;
  variant?: ToastVariant;
  duration?: number;
};

type ToastItem = Required<Pick<ToastInput, "title" | "variant">> & {
  id: string;
  description?: string;
  duration: number;
};

type ToastContextValue = {
  toast: (input: ToastInput | string) => void;
};

export const TOAST_EVENT = "app:toast";

const ToastContext = createContext<ToastContextValue | null>(null);

export function dispatchToast(input: ToastInput) {
  if (typeof window === "undefined") return;
  window.dispatchEvent(new CustomEvent<ToastInput>(TOAST_EVENT, { detail: input }));
}

export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext);
  if (ctx) return ctx;
  return {
    toast: (input) =>
      dispatchToast(typeof input === "string" ? { title: input } : input),
  };
}

const variantStyles: Record<ToastVariant, string> = {
  success: "border-l-4 border-l-brand bg-card text-foreground",
  error: "border-l-4 border-l-destructive bg-card text-foreground",
  info: "border-l-4 border-l-amber bg-card text-foreground",
};

const iconStyles: Record<ToastVariant, string> = {
  success: "text-brand",
  error: "text-destructive",
  info: "text-amber-foreground",
};

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<ToastItem[]>([]);

  const remove = useCallback((id: string) => {
    setToasts((prev) => prev.filter((item) => item.id !== id));
  }, []);

  const push = useCallback(
    (input: ToastInput | string) => {
      if (typeof window === "undefined") return;
      const normalized = typeof input === "string" ? { title: input } : input;
      if (!normalized.title.trim()) return;
      const item: ToastItem = {
        id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
        title: normalized.title,
        description: normalized.description,
        variant: normalized.variant ?? "success",
        duration: normalized.duration ?? 4500,
      };
      setToasts((prev) => [...prev.slice(-3), item]);
      window.setTimeout(() => remove(item.id), item.duration);
    },
    [remove],
  );

  useEffect(() => {
    const handler = (event: Event) => {
      const detail = (event as CustomEvent<ToastInput>).detail;
      if (detail && typeof detail.title === "string") {
        push(detail);
      }
    };
    window.addEventListener(TOAST_EVENT, handler);
    return () => window.removeEventListener(TOAST_EVENT, handler);
  }, [push]);

  const value = useMemo(() => ({ toast: push }), [push]);

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div
        className="pointer-events-none fixed inset-x-4 bottom-20 z-[70] flex flex-col items-center gap-2 md:inset-x-auto md:right-6 md:bottom-6 md:items-end"
        aria-live="polite"
        aria-atomic="false"
      >
        {toasts.map((t) => {
          const VariantIcon =
            t.variant === "success"
              ? CheckCircle2
              : t.variant === "error"
                ? AlertCircle
                : Info;
          return (
            <div
              key={t.id}
              data-testid="toast"
              data-variant={t.variant}
              role={t.variant === "error" ? "alert" : "status"}
              className={cn(
                "pointer-events-auto flex w-full max-w-sm items-start gap-3 rounded-lg border bg-card px-4 py-3 text-sm text-foreground shadow-card",
                variantStyles[t.variant],
              )}
            >
              <VariantIcon
                className={cn("mt-0.5 size-5 shrink-0", iconStyles[t.variant])}
                aria-hidden="true"
              />
              <div className="min-w-0 flex-1">
                <p className="font-medium">{t.title}</p>
                {t.description && (
                  <p className="mt-0.5 text-xs opacity-90">{t.description}</p>
                )}
              </div>
              <button
                type="button"
                aria-label="Fechar notificação"
                onClick={() => remove(t.id)}
                className="rounded p-1 opacity-80 transition hover:opacity-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white"
              >
                <X className="size-4" aria-hidden="true" />
              </button>
            </div>
          );
        })}
      </div>
    </ToastContext.Provider>
  );
}
