import type { Movement } from "@/lib/types";
import { formatBRL, formatDateShort } from "@/lib/format";
import { cn } from "@/lib/utils";

export function MovementRow({
  movement,
  onClick,
  showDate = false,
}: {
  movement: Movement;
  onClick?: () => void;
  showDate?: boolean;
}) {
  const isIncome = movement.kind === "income";
  const color = movement.category?.color ?? "#64748b";
  const initial = movement.category?.name
    ? movement.category.name.charAt(0).toUpperCase()
    : isIncome
      ? "+"
      : "-";
  const subtitle = [
    movement.category?.name,
    movement.credit_card_id
      ? `Cartão ${movement.credit_card_name}`
      : movement.bank_account_name,
    showDate ? formatDateShort(movement.occurred_on) : null,
  ]
    .filter(Boolean)
    .join(" · ");

  const content = (
    <>
      <span
        className="flex size-10 shrink-0 items-center justify-center rounded-full text-xs font-semibold text-white"
        style={{ backgroundColor: color }}
        aria-hidden="true"
      >
        {initial}
      </span>
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium">{movement.description}</span>
        <span className="block truncate text-xs text-muted-foreground">{subtitle}</span>
      </span>
      <span
        className={cn(
          "shrink-0 text-sm font-semibold tabular-nums",
          isIncome ? "text-emerald-600" : "text-foreground",
        )}
      >
        {isIncome ? "+ " : "- "}
        {formatBRL(movement.amount_cents)}
      </span>
    </>
  );

  if (onClick) {
    return (
      <button
        type="button"
        onClick={onClick}
        className="flex w-full items-center gap-3 px-4 py-3 text-left active:bg-muted"
      >
        {content}
      </button>
    );
  }
  return <div className="flex items-center gap-3 px-4 py-3">{content}</div>;
}
