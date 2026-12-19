"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Button } from "@/components/ui/button";
import { ApiError, browserApi } from "@/lib/api";
import type { Alert } from "@/lib/types";
import { AlertItem } from "@/components/alerts/alert-item";

export function AlertsView({
  alerts,
  unreadCount,
}: {
  alerts: Alert[];
  unreadCount: number;
}) {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [busyAll, setBusyAll] = useState(false);

  async function markRead(id: string) {
    setBusyId(id);
    setError(null);
    try {
      await browserApi(`/v1/alerts/${id}/read`, { method: "POST" });
      router.refresh();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.");
    } finally {
      setBusyId(null);
    }
  }

  async function markAll() {
    setBusyAll(true);
    setError(null);
    try {
      await browserApi("/v1/alerts/read-all", { method: "POST" });
      router.refresh();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.");
    } finally {
      setBusyAll(false);
    }
  }

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <div className="flex items-center justify-between gap-2">
        <div>
          <h1 className="text-lg font-semibold md:text-2xl">Alertas</h1>
          <p className="text-xs text-muted-foreground">
            {unreadCount === 0 ? "Nenhum alerta não lido" : `${unreadCount} não lido(s)`}
          </p>
        </div>
        <Button
          variant="outline"
          className="h-11"
          onClick={markAll}
          disabled={busyAll || unreadCount === 0}
        >
          Marcar todos como lidos
        </Button>
      </div>

      {error && (
        <p aria-live="polite" className="text-sm text-destructive">
          {error}
        </p>
      )}

      {alerts.length === 0 ? (
        <p className="rounded-xl border border-dashed p-4 text-sm text-muted-foreground">
          Nenhum alerta.
        </p>
      ) : (
        <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
          {alerts.map((a) => (
            <li key={a.id}>
              <AlertItem
                alert={a}
                action={
                  a.read_at === null ? (
                    <Button
                      variant="outline"
                      className="h-11 shrink-0"
                      onClick={() => markRead(a.id)}
                      disabled={busyId === a.id}
                    >
                      Marcar como lido
                    </Button>
                  ) : undefined
                }
              />
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
