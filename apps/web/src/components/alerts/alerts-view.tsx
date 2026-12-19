"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Bell, Check } from "lucide-react";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { ApiError, browserApi } from "@/lib/api";
import type { Alert } from "@/lib/types";
import { AlertItem } from "@/components/alerts/alert-item";
import { PageHeader } from "@/components/shell/page-header";

const SEVERITY_GROUPS: { severity: string; title: string }[] = [
  { severity: "critical", title: "Crítico" },
  { severity: "warning", title: "Atenção" },
  { severity: "info", title: "Info" },
];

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

  const known = new Set(SEVERITY_GROUPS.map((g) => g.severity));
  const groups = [
    ...SEVERITY_GROUPS.map((g) => ({
      ...g,
      items: alerts.filter((a) => a.severity === g.severity),
    })),
    { severity: "other", title: "Outros", items: alerts.filter((a) => !known.has(a.severity)) },
  ].filter((g) => g.items.length > 0);

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <PageHeader
        eyebrow="Acompanhamento"
        title="Alertas"
        description={unreadCount === 0 ? "Nenhum alerta não lido" : `${unreadCount} não lido(s)`}
        actions={
          <Button
            variant="outline"
            className="h-11"
            onClick={markAll}
            disabled={busyAll || unreadCount === 0}
          >
            Marcar todos como lidos
          </Button>
        }
      />

      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}

      {alerts.length === 0 ? (
        <EmptyState
          icon={Bell}
          title="Nenhum alerta por aqui"
          description="Quando algo precisar de atenção nas suas finanças, você verá aqui."
        />
      ) : (
        <div className="space-y-5">
          {groups.map((group) => (
            <section key={group.severity} className="min-w-0 space-y-2" aria-label={group.title}>
              <h2 className="flex items-center gap-2 text-sm font-semibold">
                {group.title}
                <span className="rounded-full bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground">
                  {group.items.length}
                </span>
              </h2>
              <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
                {group.items.map((a) => (
                  <li key={a.id} className="min-w-0">
                    <AlertItem
                      alert={a}
                      action={
                        a.read_at === null ? (
                          <Button
                            variant="ghost"
                            size="icon"
                            className="size-11 shrink-0"
                            onClick={() => markRead(a.id)}
                            disabled={busyId === a.id}
                            aria-label="Marcar como lido"
                            title="Marcar como lido"
                          >
                            <Check className="size-4" aria-hidden="true" />
                          </Button>
                        ) : undefined
                      }
                    />
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </div>
      )}
    </div>
  );
}
