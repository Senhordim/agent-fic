package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/intel"
	"agentfic/api/internal/store"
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
		"computed_at":            s.now().UTC().Format(time.RFC3339),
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

func (s *Server) handleSimulateDebts(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Strategy          string      `json:"strategy"`
		CustomOrder       []uuid.UUID `json:"custom_order"`
		ExtraMonthlyCents int64       `json:"extra_monthly_cents"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := intel.Simulate(r.Context(), s.pool, *ac.HouseholdID, finance.Today(s.now()), intel.SimulateRequest{
		Strategy: req.Strategy, CustomOrder: req.CustomOrder, ExtraMonthlyCents: req.ExtraMonthlyCents,
	})
	if err != nil {
		var ve intel.ValidationError
		if errors.As(err, &ve) {
			writeError(w, http.StatusBadRequest, codeValidation, ve.Message)
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func alertToJSON(a store.Alert) map[string]any {
	var readAt any
	if a.ReadAt != nil {
		readAt = a.ReadAt.UTC().Format(time.RFC3339)
	}
	var resolvedAt any
	if a.ResolvedAt != nil {
		resolvedAt = a.ResolvedAt.UTC().Format(time.RFC3339)
	}
	data := json.RawMessage(a.Data)
	if len(data) == 0 {
		data = json.RawMessage("{}")
	}
	return map[string]any{
		"id": a.ID.String(), "type": a.Type, "severity": a.Severity, "title": a.Title, "body": a.Body,
		"data": data, "dedupe_key": a.DedupeKey, "period": a.Period, "read_at": readAt,
		"resolved_at": resolvedAt, "created_at": a.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *Server) handleListAlerts(w http.ResponseWriter, r *http.Request, ac authCtx) {
	if _, err := intel.Evaluate(r.Context(), s.pool, *ac.HouseholdID, s.now()); err != nil {
		s.internalError(w, r, err)
		return
	}
	q := r.URL.Query().Get("unread")
	unreadOnly := q == "true" || q == "1"
	items, err := store.ListAlerts(r.Context(), s.pool, *ac.HouseholdID, unreadOnly)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	unread, err := store.CountUnreadAlerts(r.Context(), s.pool, *ac.HouseholdID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, a := range items {
		out = append(out, alertToJSON(a))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":        out,
		"unread_count": unread,
		"computed_at":  s.now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleReadAlert(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "alerta não encontrado")
		return
	}
	a, err := store.MarkAlertRead(r.Context(), s.pool, *ac.HouseholdID, id, s.now())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "alerta não encontrado")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, alertToJSON(a))
}

func (s *Server) handleReadAllAlerts(w http.ResponseWriter, r *http.Request, ac authCtx) {
	n, err := store.MarkAllAlertsRead(r.Context(), s.pool, *ac.HouseholdID, s.now())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"updated": n})
}

func (s *Server) handleSpendingByCategory(w http.ResponseWriter, r *http.Request, ac authCtx) {
	today := finance.Today(s.now())
	monthFirst, _ := finance.MonthRange(today)
	from, to := monthFirst, today
	if raw := r.URL.Query().Get("from"); raw != "" {
		d, err := finance.ParseDate(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "from inválido; use YYYY-MM-DD")
			return
		}
		from = d
	}
	if raw := r.URL.Query().Get("to"); raw != "" {
		d, err := finance.ParseDate(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "to inválido; use YYYY-MM-DD")
			return
		}
		to = d
	}
	if from.After(to) {
		writeError(w, http.StatusBadRequest, codeValidation, "from deve ser anterior ou igual a to")
		return
	}
	items, total, err := intel.SpendingByCategory(r.Context(), s.pool, *ac.HouseholdID, from, to)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		var change any
		if it.ChangePct != nil {
			change = *it.ChangePct
		}
		out = append(out, map[string]any{
			"category": categoryToJSON(it.Category), "total_cents": it.TotalCents,
			"previous_avg_cents": it.PreviousAvgCents, "change_pct": change, "share_pct": it.SharePct,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"from":        finance.FormatDate(from),
		"to":          finance.FormatDate(to),
		"total_cents": total,
		"items":       out,
		"computed_at": s.now().UTC().Format(time.RFC3339),
	})
}
