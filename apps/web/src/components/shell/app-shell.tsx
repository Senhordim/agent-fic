"use client";

import { useEffect, useState, useSyncExternalStore, type ReactNode } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Home,
  List,
  Plus,
  Sparkles,
  Settings,
  Menu,
  Tags,
  Users,
  BarChart3,
  UserCircle,
  PanelLeftClose,
  PanelLeftOpen,
  Landmark,
  CreditCard,
  ReceiptText,
  Bell,
  CalendarClock,
  Upload,
  type LucideIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { Logo } from "@/components/brand/logo";
import { ThemeToggle } from "@/components/theme-toggle";
import { QuickAddSheet } from "@/components/quick-add/quick-add-sheet";
import { FloatingAssistant } from "@/components/agent/floating-assistant";

const SIDEBAR_STORAGE_KEY = "fd-sidebar-collapsed";
const sidebarListeners = new Set<() => void>();

function getSidebarCollapsed(): boolean {
  if (typeof window === "undefined") return false;
  try {
    return window.localStorage.getItem(SIDEBAR_STORAGE_KEY) === "1";
  } catch {
    return false;
  }
}

function subscribeSidebar(callback: () => void): () => void {
  sidebarListeners.add(callback);
  if (typeof window !== "undefined") {
    window.addEventListener("storage", callback);
  }
  return () => {
    sidebarListeners.delete(callback);
    if (typeof window !== "undefined") {
      window.removeEventListener("storage", callback);
    }
  };
}

function setSidebarCollapsed(next: boolean) {
  try {
    window.localStorage.setItem(SIDEBAR_STORAGE_KEY, next ? "1" : "0");
  } catch {
    // localStorage indisponível
  }
  for (const listener of sidebarListeners) listener();
}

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
        "flex h-14 min-w-0 flex-col items-center justify-center gap-1 rounded-lg px-0.5 text-xs font-medium transition-colors sm:text-xs",
        active ? "text-brand-text" : "text-muted-foreground",
      )}
    >
      <Icon className="size-5" aria-hidden="true" />
      <span className="max-w-full truncate">{label}</span>
    </Link>
  );
}

function SideNavLink({
  href,
  label,
  icon: Icon,
  active,
  collapsed,
}: {
  href: string;
  label: string;
  icon: LucideIcon;
  active: boolean;
  collapsed: boolean;
}) {
  return (
    <Link
      href={href}
      aria-current={active ? "page" : undefined}
      aria-label={collapsed ? label : undefined}
      title={collapsed ? label : undefined}
      className={cn(
        "flex h-11 items-center gap-3 rounded-lg text-sm font-medium transition-colors",
        collapsed ? "w-11 justify-center px-0" : "px-3",
        active
          ? "bg-brand-soft text-brand-text"
          : "text-muted-foreground hover:bg-accent hover:text-accent-foreground",
      )}
    >
      <Icon className="size-5 shrink-0" aria-hidden="true" />
      {!collapsed && <span>{label}</span>}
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
  const collapsed = useSyncExternalStore(
    subscribeSidebar,
    getSidebarCollapsed,
    () => false,
  );

  function toggleSidebar() {
    setSidebarCollapsed(!collapsed);
  }

  useEffect(() => {
    const open = () => setQuickAddOpen(true);
    window.addEventListener("app:open-quick-add", open);
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.metaKey || event.ctrlKey || event.altKey) return;
      const target = event.target as HTMLElement | null;
      if (
        target &&
        (target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA" ||
          target.tagName === "SELECT" ||
          target.isContentEditable)
      ) {
        return;
      }
      if (event.key.toLowerCase() === "n") {
        event.preventDefault();
        setQuickAddOpen(true);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("app:open-quick-add", open);
      window.removeEventListener("keydown", onKeyDown);
    };
  }, []);

  const isActive = (href: string) => pathname === href || pathname.startsWith(href + "/");
  const initials = userName.trim().slice(0, 1).toUpperCase() || "U";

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
        data-collapsed={collapsed ? "true" : "false"}
        className={cn(
          "sticky top-0 hidden h-dvh shrink-0 flex-col border-r bg-card py-5 transition-[width] duration-200 md:flex",
          collapsed ? "w-20 items-center px-2" : "w-64 px-4",
        )}
      >
        <div
          className={cn(
            "flex items-center gap-2",
            collapsed ? "flex-col" : "justify-between",
          )}
        >
          <Link
            href="/inicio"
            aria-label="Agentfic — Início"
            className="flex items-center rounded-md p-1"
          >
            {collapsed ? (
              <Logo variant="mark" className="size-9" />
            ) : (
              <Logo variant="notag" className="h-9 w-auto" />
            )}
          </Link>
          <button
            type="button"
            data-testid="sidebar-toggle"
            onClick={toggleSidebar}
            aria-expanded={!collapsed}
            aria-label={collapsed ? "Expandir menu lateral" : "Recolher menu lateral"}
            title={collapsed ? "Expandir menu" : "Recolher menu"}
            className="flex size-11 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
          >
            {collapsed ? (
              <PanelLeftOpen className="size-5" aria-hidden="true" />
            ) : (
              <PanelLeftClose className="size-5" aria-hidden="true" />
            )}
          </button>
        </div>

        {collapsed ? (
          <Button
            type="button"
            size="icon"
            className="mt-5 size-11 bg-brand-gradient text-white hover:brightness-105"
            onClick={() => setQuickAddOpen(true)}
            aria-label="Novo lançamento"
            title="Novo lançamento (N)"
          >
            <Plus className="size-5" aria-hidden="true" />
          </Button>
        ) : (
          <Button
            variant="brand"
            className="mt-5 w-full justify-start"
            onClick={() => setQuickAddOpen(true)}
            aria-keyshortcuts="n"
            title="Novo lançamento (N)"
          >
            <Plus className="size-5" aria-hidden="true" />
            Novo lançamento
          </Button>
        )}

        <nav
          aria-label="Navegação principal"
          className={cn(
            "mt-4 flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto pb-2",
            collapsed ? "items-center" : "w-full",
          )}
        >
          {!collapsed ? (
            <p className="px-3 pt-1 pb-1 text-xs font-bold tracking-[0.18em] text-brand-text uppercase">
              Principal
            </p>
          ) : (
            <div className="my-1 h-px w-8 bg-border" aria-hidden="true" />
          )}
          <SideNavLink
            href="/inicio"
            label="Início"
            icon={Home}
            active={isActive("/inicio")}
            collapsed={collapsed}
          />
          <SideNavLink
            href="/movimentos"
            label="Movimentos"
            icon={List}
            active={isActive("/movimentos")}
            collapsed={collapsed}
          />
          <SideNavLink
            href="/agente"
            label="Assistente"
            icon={Sparkles}
            active={isActive("/agente")}
            collapsed={collapsed}
          />
          {!collapsed ? (
            <p className="px-3 pt-3 pb-1 text-xs font-bold tracking-[0.18em] text-brand-text uppercase">
              Gestão
            </p>
          ) : (
            <div className="my-1 h-px w-8 bg-border" aria-hidden="true" />
          )}
          <SideNavLink
            href="/mais/contas"
            label="Contas"
            icon={Landmark}
            active={isActive("/mais/contas")}
            collapsed={collapsed}
          />
          <SideNavLink
            href="/mais/cartoes"
            label="Cartões"
            icon={CreditCard}
            active={isActive("/mais/cartoes")}
            collapsed={collapsed}
          />
          <SideNavLink
            href="/mais/dividas"
            label="Dívidas"
            icon={ReceiptText}
            active={isActive("/mais/dividas")}
            collapsed={collapsed}
          />
          <SideNavLink
            href="/mais/entradas-futuras"
            label="Entradas futuras"
            icon={CalendarClock}
            active={isActive("/mais/entradas-futuras")}
            collapsed={collapsed}
          />
          <SideNavLink
            href="/mais/importar-ofx"
            label="Importar extrato"
            icon={Upload}
            active={isActive("/mais/importar-ofx")}
            collapsed={collapsed}
          />
          <SideNavLink
            href="/mais/categorias"
            label="Categorias"
            icon={Tags}
            active={isActive("/mais/categorias")}
            collapsed={collapsed}
          />
          <SideNavLink
            href="/mais/alertas"
            label="Alertas"
            icon={Bell}
            active={isActive("/mais/alertas")}
            collapsed={collapsed}
          />
          {!collapsed ? (
            <p className="px-3 pt-3 pb-1 text-xs font-bold tracking-[0.18em] text-brand-text uppercase">
              Conta
            </p>
          ) : (
            <div className="my-1 h-px w-8 bg-border" aria-hidden="true" />
          )}
          <SideNavLink
            href="/mais"
            label="Configurações"
            icon={Settings}
            active={pathname === "/mais"}
            collapsed={collapsed}
          />
          <SideNavLink
            href="/mais/casa"
            label="Casa"
            icon={Users}
            active={isActive("/mais/casa")}
            collapsed={collapsed}
          />
          <SideNavLink
            href="/mais/uso"
            label="Uso do assistente"
            icon={BarChart3}
            active={isActive("/mais/uso")}
            collapsed={collapsed}
          />
        </nav>

        <div className="mt-auto w-full border-t pt-4">
          <div
            className={cn(
              "flex items-center gap-1",
              collapsed ? "flex-col" : "flex-row",
            )}
          >
            <Link
              href="/mais/perfil"
              aria-label="Perfil"
              title={collapsed ? userName : householdName}
              className={cn(
                "flex items-center rounded-md py-2 transition-colors hover:bg-accent",
                collapsed ? "justify-center px-0" : "min-w-0 flex-1 gap-3 px-2",
              )}
            >
              <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-brand-soft text-sm font-semibold text-brand-text">
                {initials}
              </span>
              {!collapsed && (
                <>
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-sm font-medium">{userName}</span>
                    <span className="block truncate text-xs text-muted-foreground">
                      Perfil e conta
                    </span>
                  </span>
                  <UserCircle
                    className="size-4 shrink-0 text-muted-foreground"
                    aria-hidden="true"
                  />
                </>
              )}
            </Link>
            <ThemeToggle placement="top" />
          </div>
        </div>
      </aside>

      <div className="flex min-h-dvh min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-20 flex items-center justify-between gap-2 border-b bg-card/85 px-4 py-2.5 backdrop-blur md:hidden">
          <div className="flex min-w-0 items-center gap-2.5">
            <Logo variant="mark" className="size-8" />
            <div className="min-w-0">
              <p className="truncate text-sm font-bold leading-tight">Olá, {userName}</p>
              <p className="truncate text-xs text-muted-foreground">{householdName}</p>
            </div>
          </div>
          <ThemeToggle className="-mr-2" />
        </header>

        <main
          id="conteudo"
          tabIndex={-1}
          className="flex-1 pb-24 focus:outline-none md:pb-0"
        >
          <div className="w-full">{children}</div>
        </main>

        <nav
          data-testid="mobile-bottom-nav"
          aria-label="Navegação principal"
          className="fixed inset-x-0 bottom-0 z-30 border-t bg-card/95 backdrop-blur md:hidden"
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
                className="-mt-6 flex size-14 items-center justify-center rounded-full bg-brand-gradient text-white shadow-card transition active:scale-[.98]"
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
      <FloatingAssistant
        key={
          pathname === "/agente" || pathname.startsWith("/agente/")
            ? "agent-route"
            : "floating-assistant"
        }
      />
    </div>
  );
}
