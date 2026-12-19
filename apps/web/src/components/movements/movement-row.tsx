import type { Movement } from "@/lib/types";
import { formatBRL, formatDateShort } from "@/lib/format";
import { parseMovementDescription } from "@/lib/movement-display";
import { cn } from "@/lib/utils";
import { CategoryIcon } from "@/components/movements/category-icon";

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
  const parsed = parseMovementDescription(movement.description);
  const subtitle = [
    parsed.subtitle,
    movement.category?.name,
    movement.credit_card_id
      ? `Cartão ${movement.credit_card_name}`
      : movement.bank_account_name,
    showDate ? formatDateShort(movement.occurred_on) : null,
  ]
    .filter(Boolean)
    .join(" · ");

  const bubbleCls =
    movement.classification === "investment"
      ? "bg-amber-soft text-amber-foreground"
      : movement.classification === "transfer"
        ? "bg-accent text-accent-foreground"
        : isIncome
          ? "bg-brand-soft text-brand-text"
          : "bg-muted text-foreground";

  const content = (
    <>
      <span
        className={cn(
          "flex size-10 shrink-0 items-center justify-center rounded-full",
          bubbleCls,
        )}
        aria-hidden="true"
      >
        <CategoryIcon
          icon={movement.category?.icon}
          classification={movement.classification}
          className="size-5"
        />
      </span>
      <span className="min-w-0 flex-1">
        <span
          data-testid="movement-description"
          className="block truncate text-sm font-medium text-foreground"
        >
          {parsed.title}
        </span>
        <span className="block truncate text-xs text-muted-foreground">{subtitle}</span>
      </span>
      <span
        data-testid="movement-amount"
        className={cn(
          "shrink-0 text-sm font-semibold tabular-nums whitespace-nowrap",
          isIncome ? "text-brand-text" : "text-destructive",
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
        className="flex w-full min-w-0 items-center gap-3 px-4 py-3 text-left transition-colors hover:bg-accent active:bg-muted"
      >
        {content}
      </button>
    );
  }
  return <div className="flex min-w-0 items-center gap-3 px-4 py-3">{content}</div>;
}
