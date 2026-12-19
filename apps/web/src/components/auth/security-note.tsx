import { Lock } from "lucide-react";
import { cn } from "@/lib/utils";

export function SecurityNote({ className }: { className?: string }) {
  return (
    <p
      className={cn(
        "flex items-center justify-center gap-1.5 text-xs text-muted-foreground",
        className,
      )}
    >
      <Lock className="size-3.5" aria-hidden="true" />
      Dados protegidos de ponta a ponta
    </p>
  );
}
