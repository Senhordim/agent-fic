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

func futureIncomeToJSON(f store.FutureIncome) map[string]any {
	return map[string]any{
		"id":                      f.ID.String(),
		"description":             f.Description,
		"amount_cents":            f.AmountCents,
		"expected_on":             finance.FormatDate(f.ExpectedOn),
		"recurrence":              f.Recurrence,
		"status":                  f.Status,
		"category":                categoryToJSON(f.Category),
		"received_transaction_id": uuidPtrStr(f.ReceivedTransactionID),
		"created_at":              f.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func validRecurrence(r string) bool { return r == "once" || r == "monthly" }

func (s *Server) handleListFutureIncomes(w http.ResponseWriter, r *http.Request, ac authCtx) {
	status := r.URL.Query().Get("status")
	if status != "" && status != "expected" && status != "received" && status != "cancelled" {
		writeError(w, http.StatusBadRequest, codeValidation, "status inválido")
		return
	}
	items, err := store.ListFutureIncomes(r.Context(), s.pool, *ac.HouseholdID, status)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, f := range items {
		out = append(out, futureIncomeToJSON(f))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) handleCreateFutureIncome(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Description string `json:"description"`
		AmountCents int64  `json:"amount_cents"`
		ExpectedOn  string `json:"expected_on"`
		CategoryID  string `json:"category_id"`
		Recurrence  string `json:"recurrence"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	desc, ok := validDescription(req.Description, 120)
	if !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "descrição deve ter entre 1 e 120 caracteres")
		return
	}
	if req.AmountCents <= 0 {
		writeError(w, http.StatusBadRequest, codeValidation, "valor deve ser maior que zero")
		return
	}
	expectedOn, err := finance.ParseDate(req.ExpectedOn)
	if err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, "data prevista inválida; use YYYY-MM-DD")
		return
	}
	if !validRecurrence(req.Recurrence) {
		writeError(w, http.StatusBadRequest, codeValidation, "recorrência deve ser once ou monthly")
		return
	}
	catID, msg, err := s.resolveCategoryForKind(r.Context(), *ac.HouseholdID, "income", req.CategoryID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	f, err := store.CreateFutureIncome(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, store.FutureIncomeInput{
		Description: desc, AmountCents: req.AmountCents, ExpectedOn: expectedOn, CategoryID: catID, Recurrence: req.Recurrence,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, futureIncomeToJSON(f))
}

func (s *Server) handleUpdateFutureIncome(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "entrada futura não encontrada")
		return
	}
	var req struct {
		Description *string `json:"description"`
		AmountCents *int64  `json:"amount_cents"`
		ExpectedOn  *string `json:"expected_on"`
		CategoryID  *string `json:"category_id"`
		Recurrence  *string `json:"recurrence"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	up := store.FutureIncomeUpdate{}
	if req.Description != nil {
		desc, ok := validDescription(*req.Description, 120)
		if !ok {
			writeError(w, http.StatusBadRequest, codeValidation, "descrição deve ter entre 1 e 120 caracteres")
			return
		}
		up.Description = &desc
	}
	if req.AmountCents != nil {
		if *req.AmountCents <= 0 {
			writeError(w, http.StatusBadRequest, codeValidation, "valor deve ser maior que zero")
			return
		}
		up.AmountCents = req.AmountCents
	}
	if req.ExpectedOn != nil {
		d, err := finance.ParseDate(*req.ExpectedOn)
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "data prevista inválida; use YYYY-MM-DD")
			return
		}
		up.ExpectedOn = &d
	}
	if req.CategoryID != nil {
		catID, msg, err := s.resolveCategoryForKind(r.Context(), *ac.HouseholdID, "income", *req.CategoryID)
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		if msg != "" {
			writeError(w, http.StatusBadRequest, codeValidation, msg)
			return
		}
		up.CategoryID = &catID
	}
	if req.Recurrence != nil {
		if !validRecurrence(*req.Recurrence) {
			writeError(w, http.StatusBadRequest, codeValidation, "recorrência deve ser once ou monthly")
			return
		}
		up.Recurrence = req.Recurrence
	}
	f, err := store.UpdateFutureIncome(r.Context(), s.pool, *ac.HouseholdID, id, up)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "entrada futura não encontrada")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, codeConflict, "apenas entradas previstas podem ser editadas")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, futureIncomeToJSON(f))
}

func (s *Server) handleDeleteFutureIncome(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "entrada futura não encontrada")
		return
	}
	if err := store.DeleteFutureIncome(r.Context(), s.pool, *ac.HouseholdID, id); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "entrada futura não encontrada")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, codeConflict, "entrada já recebida não pode ser excluída")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleReceiveFutureIncome(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "entrada futura não encontrada")
		return
	}
	var req struct {
		BankAccountID string `json:"bank_account_id"`
		OccurredOn    string `json:"occurred_on"`
		AmountCents   *int64 `json:"amount_cents"`
	}
	if !decodeJSON(w, r, &req) {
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
	occurredOn := finance.Today(s.now())
	if strings.TrimSpace(req.OccurredOn) != "" {
		occurredOn, err = finance.ParseDate(strings.TrimSpace(req.OccurredOn))
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "data de recebimento inválida; use YYYY-MM-DD")
			return
		}
	}
	if req.AmountCents != nil && *req.AmountCents <= 0 {
		writeError(w, http.StatusBadRequest, codeValidation, "valor deve ser maior que zero")
		return
	}
	f, txn, err := store.ReceiveFutureIncome(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, id, accID, occurredOn, req.AmountCents)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "entrada futura não encontrada")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, codeConflict, "entrada futura não está prevista")
		case errors.Is(err, store.ErrInvalidAmount):
			writeError(w, http.StatusBadRequest, codeValidation, "valor deve ser maior que zero")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"future_income": futureIncomeToJSON(f),
		"transaction":   transactionToJSON(txn),
	})
}

func (s *Server) handleCancelFutureIncome(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "entrada futura não encontrada")
		return
	}
	f, err := store.CancelFutureIncome(r.Context(), s.pool, *ac.HouseholdID, id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "entrada futura não encontrada")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, codeConflict, "apenas entradas previstas podem ser canceladas")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, futureIncomeToJSON(f))
}
