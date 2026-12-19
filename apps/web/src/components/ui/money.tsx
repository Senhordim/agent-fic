import type { HTMLAttributes } from "react";
import { formatBRL } from "@/lib/format";
import { cn } from "@/lib/utils";

export type MoneyTone = "auto" | "positive" | "negative" | "neutral" | "muted" | "inherit";
export type MoneySign = "auto" | "always" | "never";

const toneClasses: Record<Exclude<MoneyTone, "inherit">, string> = {
  auto: "",
  positive: "text-brand-text",
  negative: "text-destructive",
  neutral: "text-foreground",
  muted: "text-muted-foreground",
};

/**
 * Valor monetário em centavos, sempre com tabular-nums e cor por sinal.
 * - tone="auto": negativo em `destructive`, não negativo em `foreground`.
 * - sign="always": prefixa "+" em positivos e "-" em negativos.
 */
export function Money({
  value,
  sign = "auto",
  tone = "auto",
  className,
  ...props
}: {
  value: number;
  sign?: MoneySign;
  tone?: MoneyTone;
} & Omit<HTMLAttributes<HTMLSpanElement>, "children">) {
  const negative = value < 0;
  const showSign = sign === "always" || (sign === "auto" && negative);
  const prefix = sign === "always" ? (negative ? "-" : "+") : showSign ? "-" : "";
  const resolvedTone: MoneyTone =
    tone === "auto" ? (negative ? "negative" : "neutral") : tone;
  const text = `${prefix}${formatBRL(Math.abs(value))}`;
  return (
    <span
      data-slot="money"
      {...props}
      className={cn(
        "tabular-nums whitespace-nowrap",
        resolvedTone === "inherit"
          ? undefined
          : toneClasses[resolvedTone as Exclude<MoneyTone, "inherit">],
        className,
      )}
    >
      {text}
    </span>
  );
}
