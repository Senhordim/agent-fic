"use client";

import Link from "next/link";
import { CalendarClock, Plus, Sparkles, Upload } from "lucide-react";

const actions = [
  {
    label: "Nova despesa",
    icon: Plus,
    kind: "button" as const,
    testId: "quick-action-new-expense",
  },
  {
    label: "Importar extrato",
    icon: Upload,
    href: "/mais/importar-ofx",
  },
  {
    label: "Simular quitação",
    icon: CalendarClock,
    href: "/mais/dividas/simulacao",
  },
  {
    label: "Falar com agente",
    icon: Sparkles,
    href: "/agente",
  },
];

export function QuickActions() {
  function openQuickAdd() {
    window.dispatchEvent(new CustomEvent("app:open-quick-add"));
  }

  return (
    <section aria-labelledby="quick-actions-title" data-testid="quick-actions">
      <h2 id="quick-actions-title" className="sr-only">
        Ações rápidas
      </h2>
      <ul className="grid grid-cols-4 gap-2 sm:gap-3 md:max-w-2xl">
        {actions.map(({ label, icon: Icon, href, kind, testId }) => {
          const content = (
            <>
              <span className="flex size-12 items-center justify-center rounded-full border border-border bg-brand-soft text-brand-text transition-colors group-hover:bg-brand group-hover:text-white">
                <Icon className="size-5" aria-hidden="true" />
              </span>
              <span className="text-center text-[11px] leading-tight font-medium text-foreground sm:text-xs">
                {label}
              </span>
            </>
          );
          return (
            <li key={label}>
              {kind === "button" ? (
                <button
                  type="button"
                  onClick={openQuickAdd}
                  data-testid={testId}
                  className="group flex w-full flex-col items-center gap-2 rounded-lg p-2 transition-colors hover:bg-card"
                >
                  {content}
                </button>
              ) : (
                <Link
                  href={href as string}
                  className="group flex w-full flex-col items-center gap-2 rounded-lg p-2 transition-colors hover:bg-card"
                >
                  {content}
                </Link>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
