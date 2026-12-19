import type { ReactNode } from "react";
import type { Alert } from "@/lib/types";
import { cn } from "@/lib/utils";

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
  return (
    <div className="flex items-start gap-3 px-4 py-3">
      <div className="min-w-0 flex-1 space-y-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className={cn("rounded-full px-2 py-0.5 text-[10px] font-semibold", cls)}>
            {label}
          </span>
          <p className="text-sm font-medium">{alert.title}</p>
        </div>
        <p className="text-xs text-muted-foreground">{alert.body}</p>
      </div>
      {action}
    </div>
  );
}
