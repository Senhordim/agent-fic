import type { ReactNode } from "react";
import Link from "next/link";
import type { Alert } from "@/lib/types";
import { cn } from "@/lib/utils";
import { alertAction } from "@/components/alerts/alert-action";

const severityLabels: Record<string, string> = {
  info: "Info",
  warning: "Atenção",
  critical: "Crítico",
};

const severityClasses: Record<string, string> = {
  info: "bg-accent text-accent-foreground",
  warning: "bg-amber-soft text-amber-foreground",
  critical: "bg-destructive/10 text-destructive",
};

export function AlertItem({
  alert,
  action,
}: {
  alert: Alert;
  action?: ReactNode;
}) {
  const label = severityLabels[alert.severity] ?? alert.severity;
  const cls = severityClasses[alert.severity] ?? "bg-muted text-muted-foreground";
  const target = alertAction(alert.type);
  return (
    <div className="flex min-w-0 items-start gap-2 px-4 py-3">
      <Link
        href={target.href}
        className="group min-w-0 flex-1 space-y-1 rounded-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
      >
        <div className="flex flex-wrap items-center gap-2">
          <span
            aria-label={`Severidade: ${label}`}
            className={cn("rounded-full px-2 py-0.5 text-xs font-semibold", cls)}
          >
            {label}
          </span>
          <p className="min-w-0 break-words text-sm font-medium group-hover:underline">
            {alert.title}
          </p>
        </div>
        <p className="break-words text-sm text-muted-foreground">{alert.body}</p>
      </Link>
      {action && <div className="shrink-0">{action}</div>}
    </div>
  );
}
