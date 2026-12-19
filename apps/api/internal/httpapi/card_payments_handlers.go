package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

func cardPaymentToJSON(p store.CardPayment) map[string]any {
	return map[string]any{
		"id":              p.ID.String(),
		"credit_card_id":  p.CreditCardID.String(),
		"closing_date":    finance.FormatDate(p.ClosingDate),
		"bank_account_id": p.BankAccountID.String(),
		"amount_cents":    p.AmountCents,
		"paid_on":         finance.FormatDate(p.PaidOn),
		"created_at":      p.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *Server) handlePayCardInvoice(w http.ResponseWriter, r *http.Request, ac authCtx) {
	cardID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "cartão não encontrado")
		return
	}
	var req struct {
		ClosingDate   string `json:"closing_date"`
		BankAccountID string `json:"bank_account_id"`
		AmountCents   *int64 `json:"amount_cents"`
		PaidOn        string `json:"paid_on"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	closingDate, err := finance.ParseDate(req.ClosingDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, "closing_date inválida; use YYYY-MM-DD")
		return
	}
	accID, msg, err := s.resolveActiveAccount(r.Context(), *ac.HouseholdID, req.BankAccountID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	paidOn := finance.Today(s.now())
	if strings.TrimSpace(req.PaidOn) != "" {
		paidOn, err = finance.ParseDate(strings.TrimSpace(req.PaidOn))
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "paid_on inválido; use YYYY-MM-DD")
			return
		}
	}
	payment, txn, err := store.PayCardInvoice(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, cardID, closingDate, accID, req.AmountCents, paidOn)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "fatura não encontrada")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, codeConflict, "fatura já está paga")
		case errors.Is(err, store.ErrInvalidAmount):
			writeError(w, http.StatusBadRequest, codeValidation, "valor inválido ou maior que a fatura em aberto")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"payment":     cardPaymentToJSON(payment),
		"transaction": transactionToJSON(txn),
	})
}
