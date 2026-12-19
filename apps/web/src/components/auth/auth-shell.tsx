import type { ReactNode } from "react";
import { Logo } from "@/components/brand/logo";
import { ThemeToggle } from "@/components/theme-toggle";

export function AuthShell({
  title,
  subtitle,
  children,
  wide = false,
}: {
  title: string;
  subtitle?: string;
  children: ReactNode;
  wide?: boolean;
}) {
  return (
    <div className="min-h-dvh bg-background md:grid md:grid-cols-[minmax(0,1fr)_minmax(460px,44%)]">
      <section className="relative flex min-h-[270px] flex-col items-center justify-center gap-2 overflow-hidden bg-brand-gradient px-6 py-9 text-center md:min-h-dvh md:gap-3">
        <div className="pointer-events-none absolute inset-0 bg-ink/40" aria-hidden="true" />
        <div className="relative flex flex-col items-center gap-2 md:gap-3">
          <Logo variant="stacked" tone="on-dark" className="h-40 w-auto md:h-48" />
          <p className="text-xs lowercase tracking-[0.11em] text-mint md:text-sm">
            gestão financeira familiar
          </p>
        </div>
      </section>
      <main className="relative -mt-6 flex flex-col rounded-t-xl bg-card px-5 pb-10 pt-8 shadow-card md:mt-0 md:justify-center md:rounded-none md:px-10 md:py-12 md:shadow-none">
        <div className="absolute top-3 right-3">
          <ThemeToggle />
        </div>
        <div className={wide ? "mx-auto w-full max-w-lg" : "mx-auto w-full max-w-sm"}>
          <div className="mb-5 space-y-1">
            <p className="text-eyebrow">Agentfic</p>
            <h1 className="font-display text-2xl font-bold tracking-[-0.015em] text-foreground md:text-3xl">
              {title}
            </h1>
            {subtitle && <p className="text-sm text-muted-foreground">{subtitle}</p>}
          </div>
          {children}
        </div>
      </main>
    </div>
  );
}
