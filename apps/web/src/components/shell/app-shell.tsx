"use client";

import { useState, type ReactNode } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Home, List, Plus, Sparkles, Menu, type LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";
import { QuickAddSheet } from "@/components/quick-add/quick-add-sheet";

function NavLink({
  href,
  label,
  icon: Icon,
  active,
}: {
  href: string;
  label: string;
  icon: LucideIcon;
  active: boolean;
}) {
  return (
    <Link
      href={href}
      aria-current={active ? "page" : undefined}
      className={cn(
        "flex h-14 flex-col items-center justify-center gap-1 rounded-lg text-[11px] font-medium transition-colors",
        active ? "text-foreground" : "text-muted-foreground",
      )}
    >
      <Icon className="size-5" aria-hidden="true" />
      <span>{label}</span>
    </Link>
  );
}

export function AppShell({
  userName,
  householdName,
  children,
}: {
  userName: string;
  householdName: string;
  children: ReactNode;
}) {
  const pathname = usePathname();
  const [quickAddOpen, setQuickAddOpen] = useState(false);
  const isActive = (href: string) => pathname === href || pathname.startsWith(href + "/");

  return (
    <div className="mx-auto flex min-h-dvh w-full max-w-md flex-col bg-background">
      <a
        href="#conteudo"
        className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:rounded-lg focus:bg-background focus:px-4 focus:py-2 focus:text-sm focus:font-medium focus:shadow-lg"
      >
        Pular para o conteúdo
      </a>
      <header className="sticky top-0 z-20 flex items-center justify-between border-b bg-background/95 px-4 py-2.5 backdrop-blur">
        <div className="min-w-0">
          <p className="truncate text-sm font-semibold leading-tight">Olá, {userName}</p>
          <p className="truncate text-xs text-muted-foreground">{householdName}</p>
        </div>
      </header>
      <main id="conteudo" tabIndex={-1} className="flex-1 pb-24 focus:outline-none">
        {children}
      </main>
      <nav
        aria-label="Navegação principal"
        className="fixed inset-x-0 bottom-0 z-30 border-t bg-background/95 backdrop-blur"
      >
        <div className="mx-auto grid h-16 max-w-md grid-cols-5 items-center px-1">
          <NavLink href="/inicio" label="Início" icon={Home} active={isActive("/inicio")} />
          <NavLink
            href="/movimentos"
            label="Movimentos"
            icon={List}
            active={isActive("/movimentos")}
          />
          <div className="flex justify-center">
            <button
              type="button"
              aria-label="Adicionar"
              onClick={() => setQuickAddOpen(true)}
              className="-mt-6 flex size-14 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-lg transition active:scale-95"
            >
              <Plus className="size-7" aria-hidden="true" />
            </button>
          </div>
          <NavLink
            href="/agente"
            label="Assistente"
            icon={Sparkles}
            active={isActive("/agente")}
          />
          <NavLink href="/mais" label="Mais" icon={Menu} active={isActive("/mais")} />
        </div>
      </nav>
      <QuickAddSheet open={quickAddOpen} onOpenChange={setQuickAddOpen} />
    </div>
  );
}
