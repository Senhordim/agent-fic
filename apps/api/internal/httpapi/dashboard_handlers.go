package httpapi

import (
	"net/http"
	"strings"
	"time"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/intel"
	"agentfic/api/internal/store"
)

func (s *Server) handleGetDashboard(w http.ResponseWriter, r *http.Request, ac authCtx) {
	today := finance.Today(s.now())
	var first, last time.Time
	month := strings.TrimSpace(r.URL.Query().Get("month"))
	if month == "" {
		first, last = finance.MonthRange(today)
	} else {
		var err error
		first, last, err = finance.ParseMonth(month)
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "mês inválido; use YYYY-MM")
			return
		}
	}
	var flow store.FlowBreakdown
	if month == "" {
		snapshot, snapErr := intel.SnapshotFor(r.Context(), s.pool, *ac.HouseholdID, s.now())
		if snapErr != nil {
			s.internalError(w, r, snapErr)
			return
		}
		flow = snapshot.MonthFlow
	} else {
		var flowErr error
		flow, flowErr = intel.MonthFlow(r.Context(), s.pool, *ac.HouseholdID, first, last)
		if flowErr != nil {
			s.internalError(w, r, flowErr)
			return
		}
	}
	d, err := store.GetDashboard(r.Context(), s.pool, *ac.HouseholdID, first, last, today)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	accounts := make([]map[string]any, 0, len(d.Accounts))
	for _, a := range d.Accounts {
		accounts = append(accounts, map[string]any{
			"id": a.ID.String(), "name": a.Name, "type": a.Type, "balance_cents": a.BalanceCents,
		})
	}
	cards := make([]map[string]any, 0, len(d.Cards))
	for _, c := range d.Cards {
		cards = append(cards, map[string]any{
			"id": c.ID.String(), "name": c.Name, "limit_cents": c.LimitCents,
			"used_cents": c.UsedCents, "available_cents": c.AvailableCents,
			"current_invoice": invoiceToJSON(c.CurrentInvoice),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"month":                    d.Month,
		"balance_total_cents":      d.BalanceTotalCents,
		"accounts":                 accounts,
		"cards_used_total_cents":   d.CardsUsedTotalCents,
		"cards":                    cards,
		"debts_active_total_cents": d.DebtsActiveTotalCents,
		"month_summary": map[string]any{
			"from":          finance.FormatDate(first),
			"to":            finance.FormatDate(last),
			"income_cents":  flow.IncomeCents,
			"expense_cents": flow.TotalExpenseCents(),
			"net_cents":     flow.IncomeCents - flow.TotalExpenseCents(),
		},
		"computed_at":                   s.now().UTC().Format(time.RFC3339),
		"uncategorized_movements_count": d.UncategorizedMovementsCount,
		"recent_movements":              movementsToJSON(d.RecentMovements),
	})
}
