package httpapi

import (
	"net/http"
	"strconv"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/intel"
)

func (s *Server) handleHealthScore(w http.ResponseWriter, r *http.Request, ac authCtx) {
	now := s.now()
	res, err := intel.HealthScore(r.Context(), s.pool, *ac.HouseholdID, finance.Today(now), now)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleCashflow(w http.ResponseWriter, r *http.Request, ac authCtx) {
	days := 30
	if raw := r.URL.Query().Get("days"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || (n != 30 && n != 60 && n != 90) {
			writeError(w, http.StatusBadRequest, codeValidation, "days deve ser 30, 60 ou 90")
			return
		}
		days = n
	}
	res, err := intel.Cashflow(r.Context(), s.pool, *ac.HouseholdID, finance.Today(s.now()), days)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	buckets := make([]map[string]any, 0, len(res.Buckets))
	for _, b := range res.Buckets {
		buckets = append(buckets, map[string]any{
			"date": finance.FormatDate(b.Date), "incomes_cents": b.IncomesCents,
			"outflows_cents": b.OutflowsCents, "balance_cents": b.BalanceCents,
		})
	}
	events := make([]map[string]any, 0, len(res.Events))
	for _, e := range res.Events {
		events = append(events, map[string]any{
			"date": finance.FormatDate(e.Date), "type": e.Type, "description": e.Description,
			"amount_cents": e.AmountCents, "counts_as": e.CountsAs,
		})
	}
	var firstNeg any
	if res.FirstNegativeDate != nil {
		firstNeg = finance.FormatDate(*res.FirstNegativeDate)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"days":                   res.Days,
		"from":                   finance.FormatDate(res.From),
		"to":                     finance.FormatDate(res.To),
		"starting_balance_cents": res.StartingBalanceCents,
		"ending_balance_cents":   res.EndingBalanceCents,
		"lowest_balance_cents":   res.LowestBalanceCents,
		"lowest_balance_date":    finance.FormatDate(res.LowestBalanceDate),
		"first_negative_date":    firstNeg,
		"buckets":                buckets,
		"events":                 events,
	})
}
