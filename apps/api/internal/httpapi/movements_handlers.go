package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

func movementToJSON(m store.Movement) map[string]any {
	var cat any
	if m.Category != nil {
		cat = categoryToJSON(*m.Category)
	}
	displayTitle, displaySubtitle := finance.DisplayBankDescription(m.Description)
	return map[string]any{
		"display_title":     displayTitle,
		"display_subtitle":  displaySubtitle,
		"entry_type":        m.EntryType,
		"id":                m.ID.String(),
		"kind":              m.Kind,
		"classification":    finance.Classify(m.Kind, m.Description, m.TransferGroupID != nil),
		"description":       m.Description,
		"amount_cents":      m.AmountCents,
		"occurred_on":       finance.FormatDate(m.OccurredOn),
		"category":          cat,
		"bank_account_id":   uuidPtrStr(m.BankAccountID),
		"bank_account_name": m.BankAccountName,
		"credit_card_id":    uuidPtrStr(m.CreditCardID),
		"credit_card_name":  m.CreditCardName,
		"transfer_group_id": uuidPtrStr(m.TransferGroupID),
		"card_payment_id":   uuidPtrStr(m.CardPaymentID),
		"future_income_id":  uuidPtrStr(m.FutureIncomeID),
		"debt_id":           uuidPtrStr(m.DebtID),
		"created_at":        m.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func movementsToJSON(items []store.Movement) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, m := range items {
		out = append(out, movementToJSON(m))
	}
	return out
}

func (s *Server) handleListMovements(w http.ResponseWriter, r *http.Request, ac authCtx) {
	q := r.URL.Query()
	var f store.MovementFilter
	var ok bool
	if f.From, ok = parseOptionalDate(q.Get("from")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "data inválida; use YYYY-MM-DD")
		return
	}
	if f.To, ok = parseOptionalDate(q.Get("to")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "data inválida; use YYYY-MM-DD")
		return
	}
	f.Kind = q.Get("kind")
	if f.Kind != "" && !validFinanceKind(f.Kind) {
		writeError(w, http.StatusBadRequest, codeValidation, "tipo deve ser income ou expense")
		return
	}
	if f.CategoryID, ok = parseOptionalUUID(q.Get("category_id")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "category_id inválido")
		return
	}
	if f.BankAccountID, ok = parseOptionalUUID(q.Get("bank_account_id")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "bank_account_id inválido")
		return
	}
	if f.CreditCardID, ok = parseOptionalUUID(q.Get("credit_card_id")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "credit_card_id inválido")
		return
	}
	f.Search = strings.TrimSpace(q.Get("search"))
	f.Uncategorized = q.Get("uncategorized") == "true" || q.Get("uncategorized") == "1"
	if f.Limit, ok = parseLimit(q.Get("limit")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "limit deve estar entre 1 e 100")
		return
	}
	f.Cursor = q.Get("cursor")

	items, next, err := store.ListMovements(r.Context(), s.pool, *ac.HouseholdID, f)
	if err != nil {
		if errors.Is(err, store.ErrBadCursor) {
			writeError(w, http.StatusBadRequest, codeValidation, "cursor inválido")
			return
		}
		s.internalError(w, r, err)
		return
	}
	totals, err := store.MovementTotals(r.Context(), s.pool, *ac.HouseholdID, f)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	var nextVal any
	if next != "" {
		nextVal = next
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":       movementsToJSON(items),
		"next_cursor": nextVal,
		"summary": map[string]any{
			"income_cents":  totals.IncomeCents,
			"expense_cents": totals.ExpenseCents,
			"net_cents":     totals.NetCents,
		},
	})
}
