export type AlertAction = {
  href: string;
  label: string;
};

const ACTIONS: Record<string, AlertAction> = {
  negative_cashflow: { href: "/movimentos", label: "Ver movimentos" },
  debt_overdue: { href: "/mais/dividas", label: "Ver dívidas" },
  income_commitment_critical: { href: "/mais/dividas", label: "Ver dívidas" },
  income_commitment_high: { href: "/mais/dividas", label: "Ver dívidas" },
  invoice_overdue: { href: "/mais/cartoes", label: "Ver cartões" },
  invoice_closing_soon: { href: "/mais/cartoes", label: "Ver cartões" },
  card_limit_high: { href: "/mais/cartoes", label: "Ver cartões" },
  future_income_overdue: { href: "/mais/entradas-futuras", label: "Ver entradas futuras" },
  category_spike: { href: "/movimentos", label: "Ver movimentos" },
  score_band_drop: { href: "#saude", label: "Ver saúde financeira" },
  uncategorized_movements: { href: "/movimentos/categorizar", label: "Categorizar" },
};

export function alertAction(type: string): AlertAction {
  return ACTIONS[type] ?? { href: "/mais/alertas", label: "Ver alertas" };
}
