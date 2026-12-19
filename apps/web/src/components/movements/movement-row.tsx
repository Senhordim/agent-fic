import type { Movement } from "@/lib/types";
import { formatDateShort } from "@/lib/format";
import { Money } from "@/components/ui/money";
import { parseMovementDescription } from "@/lib/movement-display";
import { cn } from "@/lib/utils";
import { CategoryIcon } from "@/components/movements/category-icon";

export function MovementRow({
  movement,
  onClick,
  showDate = false,
  selected,
  onToggleSelect,
  onEditCategory,
}: {
  movement: Movement;
  onClick?: () => void;
  showDate?: boolean;
  selected?: boolean;
  onToggleSelect?: () => void;
  onEditCategory?: () => void;
}) {
  const isIncome = movement.kind === "income";
  const parsed = parseMovementDescription(movement.description);
  const subtitle = [
    parsed.subtitle,
    movement.category?.name &&
    !(movement.category.name.toLowerCase() === "outros" || movement.category.name.toLowerCase() === "outros ganhos")
      ? movement.category.name
      : null,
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
    </>
  );

  return (
    <div className="flex w-full min-w-0 items-center gap-2 px-4 py-3">
      {onToggleSelect && (
        <input
          type="checkbox"
          checked={selected ?? false}
          onChange={onToggleSelect}
          aria-label={`Selecionar ${parsed.title}`}
          className="size-4 shrink-0 accent-[var(--brand)]"
        />
      )}
      {onClick ? (
        <button
          type="button"
          onClick={onClick}
          className="flex min-w-0 flex-1 items-center gap-3 rounded-md text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
        >
          {content}
        </button>
      ) : (
        <div className="flex min-w-0 flex-1 items-center gap-3">{content}</div>
      )}
      <div className="flex shrink-0 flex-col items-end gap-1">
        <Money
          value={isIncome ? movement.amount_cents : -movement.amount_cents}
          sign="always"
          tone={isIncome ? "positive" : "negative"}
          data-testid="movement-amount"
          className="text-sm font-semibold"
        />
        {onEditCategory && (
          <button
            type="button"
            onClick={onEditCategory}
            aria-label={`Categorizar ${parsed.title}`}
            className="inline-flex min-h-11 items-center rounded-full bg-amber-soft px-2.5 py-0.5 text-xs font-semibold text-amber-foreground transition-[filter] hover:brightness-95 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
          >
            Sem categoria
          </button>
        )}
      </div>
    </div>
  );
}
