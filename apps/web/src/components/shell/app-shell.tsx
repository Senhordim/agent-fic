"use client";

import { useState, type ReactNode } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Home,
  List,
  Plus,
  Sparkles,
  Menu,
  UserCircle,
  Wallet,
  type LucideIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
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

function SideNavLink({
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
        "flex h-11 items-center gap-3 rounded-lg px-3 text-sm font-medium transition-colors",
        active
          ? "bg-muted text-foreground"
          : "text-muted-foreground hover:bg-muted/60 hover:text-foreground",
      )}
    >
      <Icon className="size-5 shrink-0" aria-hidden="true" />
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
    <div className="min-h-dvh bg-background md:flex">
      <a
        href="#conteudo"
        className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:rounded-lg focus:bg-background focus:px-4 focus:py-2 focus:text-sm focus:font-medium focus:shadow-lg"
      >
        Pular para o conteúdo
      </a>

      <aside
        data-testid="desktop-sidebar"
        className="sticky top-0 hidden h-dvh w-64 shrink-0 flex-col border-r bg-card/30 px-4 py-5 md:flex"
      >
        <Link
          href="/inicio"
          className="flex items-center gap-2 rounded-lg px-2 py-1 text-base font-semibold"
        >
          <span className="flex size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground">
            <Wallet className="size-5" aria-hidden="true" />
          </span>
          <span>Finanças Domésticas</span>
        </Link>

        <Button
          className="mt-5 h-11 w-full justify-start gap-2"
          onClick={() => setQuickAddOpen(true)}
        >
          <Plus className="size-4" aria-hidden="true" />
          Novo lançamento
        </Button>

        <nav aria-label="Navegação principal" className="mt-5 flex flex-col gap-1">
          <SideNavLink href="/inicio" label="Início" icon={Home} active={isActive("/inicio")} />
          <SideNavLink
            href="/movimentos"
            label="Movimentos"
            icon={List}
            active={isActive("/movimentos")}
          />
          <SideNavLink
            href="/agente"
            label="Assistente"
            icon={Sparkles}
            active={isActive("/agente")}
          />
          <SideNavLink href="/mais" label="Mais" icon={Menu} active={isActive("/mais")} />
        </nav>

        <div className="mt-auto border-t pt-4">
          <Link
            href="/mais/perfil"
            title={householdName}
            className="flex items-center gap-3 rounded-lg px-2 py-2 transition-colors hover:bg-muted"
          >
            <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-muted text-sm font-semibold">
              {userName.trim().slice(0, 1).toUpperCase() || "U"}
            </span>
            <span className="min-w-0 flex-1">
              <span className="block truncate text-sm font-medium">{userName}</span>
              <span className="block truncate text-xs text-muted-foreground">
                Perfil e conta
              </span>
            </span>
            <UserCircle className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          </Link>
        </div>
      </aside>

      <div className="flex min-h-dvh min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-20 flex items-center justify-between border-b bg-background/95 px-4 py-2.5 backdrop-blur md:hidden">
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold leading-tight">Olá, {userName}</p>
            <p className="truncate text-xs text-muted-foreground">{householdName}</p>
          </div>
        </header>

        <main
          id="conteudo"
          tabIndex={-1}
          className="flex-1 pb-24 focus:outline-none md:pb-0"
        >
          <div className="mx-auto w-full max-w-5xl md:px-2 lg:px-4">{children}</div>
        </main>

        <nav
          data-testid="mobile-bottom-nav"
          aria-label="Navegação principal"
          className="fixed inset-x-0 bottom-0 z-30 border-t bg-background/95 backdrop-blur md:hidden"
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
      </div>

      <QuickAddSheet open={quickAddOpen} onOpenChange={setQuickAddOpen} />
    </div>
  );
}
