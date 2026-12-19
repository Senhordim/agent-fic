import type { Metadata } from "next";
import Link from "next/link";
import { WifiOff } from "lucide-react";

export const metadata: Metadata = {
  title: "Offline — Agentfic",
};

export default function OfflinePage() {
  return (
    <main
      data-testid="offline-page"
      className="mx-auto flex min-h-dvh w-full max-w-sm flex-col items-center justify-center gap-3 px-6 text-center"
    >
      <WifiOff className="size-10 text-muted-foreground" aria-hidden="true" />
      <h1 className="font-display text-2xl font-bold tracking-[-0.015em]">Você está offline</h1>
      <p className="text-sm text-muted-foreground">
        Verifique sua conexão com a internet. Seus dados continuam salvos e voltam assim que
        você reconectar — o app não funciona em modo offline para escrita.
      </p>
      <Link
        href="/inicio"
        className="inline-flex h-11 items-center justify-center rounded-lg border border-border px-4 text-sm font-medium"
      >
        Tentar novamente
      </Link>
    </main>
  );
}
