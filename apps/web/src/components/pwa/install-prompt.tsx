"use client";

import { useEffect, useState, useSyncExternalStore } from "react";
import { Download, X } from "lucide-react";
import { Button } from "@/components/ui/button";

interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed"; platform: string }>;
}

const MOBILE_MEDIA_QUERY = "(max-width: 767px)";

function subscribeMobile(callback: () => void): () => void {
  if (typeof window === "undefined") return () => {};
  const mq = window.matchMedia(MOBILE_MEDIA_QUERY);
  mq.addEventListener("change", callback);
  return () => mq.removeEventListener("change", callback);
}

function getIsMobile(): boolean {
  if (typeof window === "undefined") return false;
  return window.matchMedia(MOBILE_MEDIA_QUERY).matches;
}

export function InstallPrompt() {
  const isMobile = useSyncExternalStore(subscribeMobile, getIsMobile, () => false);
  const [promptEvent, setPromptEvent] = useState<BeforeInstallPromptEvent | null>(null);
  const [visible, setVisible] = useState(false);
  const [installing, setInstalling] = useState(false);

  useEffect(() => {
    if (!isMobile) return;
    const standalone =
      window.matchMedia?.("(display-mode: standalone)").matches ||
      (navigator as unknown as { standalone?: boolean }).standalone === true;
    if (standalone) return;

    const onBeforeInstall = (event: Event) => {
      event.preventDefault();
      setPromptEvent(event as BeforeInstallPromptEvent);
      setVisible(true);
    };
    const onInstalled = () => {
      setVisible(false);
      setPromptEvent(null);
    };
    window.addEventListener("beforeinstallprompt", onBeforeInstall);
    window.addEventListener("appinstalled", onInstalled);
    return () => {
      window.removeEventListener("beforeinstallprompt", onBeforeInstall);
      window.removeEventListener("appinstalled", onInstalled);
    };
  }, [isMobile]);

  async function install() {
    if (!promptEvent) return;
    setInstalling(true);
    try {
      await promptEvent.prompt();
      await promptEvent.userChoice;
    } catch {
      // usuário pode cancelar/fechar o prompt nativo
    } finally {
      setInstalling(false);
      setVisible(false);
      setPromptEvent(null);
    }
  }

  function dismiss() {
    setVisible(false);
    setPromptEvent(null);
  }

  if (!visible || !isMobile) return null;

  return (
    <section
      data-testid="install-prompt"
      className="flex items-start gap-3 rounded-lg border bg-card shadow-card dark:shadow-none p-3 md:hidden"
    >
      <Download className="mt-0.5 size-5 shrink-0 text-brand-text" aria-hidden="true" />
      <div className="min-w-0 flex-1 space-y-2">
        <div>
          <p className="text-sm font-medium">Instale o aplicativo</p>
          <p className="text-xs text-muted-foreground">
            Acesse suas finanças direto da tela inicial do celular.
          </p>
        </div>
        <div className="flex gap-2">
          <Button className="h-11" onClick={install} disabled={installing}>
            {installing ? "Instalando..." : "Instalar aplicativo"}
          </Button>
          <Button variant="ghost" className="h-11" onClick={dismiss}>
            <X className="size-4" aria-hidden="true" />
            Agora não
          </Button>
        </div>
      </div>
    </section>
  );
}
