package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/store"
)

func cardToJSON(c store.CreditCard) map[string]any {
	out := map[string]any{
		"id":                 c.ID.String(),
		"name":               c.Name,
		"issuer":             c.Issuer,
		"limit_cents":        c.LimitCents,
		"closing_day":        c.ClosingDay,
		"due_day":            c.DueDay,
		"payment_account_id": uuidPtrStr(c.PaymentAccountID),
		"used_cents":         c.UsedCents,
		"available_cents":    c.AvailableCents,
		"archived_at":        nil,
		"created_at":         c.CreatedAt.UTC().Format(time.RFC3339),
	}
	if c.ArchivedAt != nil {
		out["archived_at"] = c.ArchivedAt.UTC().Format(time.RFC3339)
	}
	return out
}

// resolveCardPaymentAccount valida payment_account_id opcional (string vazia = nil).
func (s *Server) resolveCardPaymentAccount(r *http.Request, householdID uuid.UUID, raw string) (*uuid.UUID, string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, "", nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, "conta de pagamento não encontrada", nil
	}
	a, err := store.GetBankAccount(r.Context(), s.pool, householdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, "conta de pagamento não encontrada", nil
		}
		return nil, "", err
	}
	if a.ArchivedAt != nil {
		return nil, "conta de pagamento arquivada", nil
	}
	return &id, "", nil
}

func validCardDays(closingDay, dueDay int) bool {
	return closingDay >= 1 && closingDay <= 28 && dueDay >= 1 && dueDay <= 28
}

func (s *Server) handleListCreditCards(w http.ResponseWriter, r *http.Request, ac authCtx) {
	includeArchived := r.URL.Query().Get("include_archived") == "true" || r.URL.Query().Get("include_archived") == "1"
	items, err := store.ListCreditCards(r.Context(), s.pool, *ac.HouseholdID, includeArchived)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, c := range items {
		out = append(out, cardToJSON(c))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) handleCreateCreditCard(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Name             string `json:"name"`
		Issuer           string `json:"issuer"`
		LimitCents       int64  `json:"limit_cents"`
		ClosingDay       int    `json:"closing_day"`
		DueDay           int    `json:"due_day"`
		PaymentAccountID string `json:"payment_account_id"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if !validNameLen(name, 1, 80) {
		writeError(w, http.StatusBadRequest, codeValidation, "nome do cartão deve ter entre 1 e 80 caracteres")
		return
	}
	issuer := strings.TrimSpace(req.Issuer)
	if !validNameLen(issuer, 0, 80) {
		writeError(w, http.StatusBadRequest, codeValidation, "emissor deve ter até 80 caracteres")
		return
	}
	if req.LimitCents < 0 {
		writeError(w, http.StatusBadRequest, codeValidation, "limite não pode ser negativo")
		return
	}
	if !validCardDays(req.ClosingDay, req.DueDay) {
		writeError(w, http.StatusBadRequest, codeValidation, "fechamento e vencimento devem estar entre 1 e 28")
		return
	}
	payAcc, msg, err := s.resolveCardPaymentAccount(r, *ac.HouseholdID, req.PaymentAccountID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	c, err := store.CreateCreditCard(r.Context(), s.pool, *ac.HouseholdID, store.CardInput{
		Name: name, Issuer: issuer, LimitCents: req.LimitCents,
		ClosingDay: req.ClosingDay, DueDay: req.DueDay, PaymentAccountID: payAcc,
	})
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			writeError(w, http.StatusConflict, codeConflict, "já existe um cartão com esse nome")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, cardToJSON(c))
}

func (s *Server) handleGetCreditCard(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "cartão não encontrado")
		return
	}
	c, err := store.GetCreditCard(r.Context(), s.pool, *ac.HouseholdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "cartão não encontrado")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, cardToJSON(c))
}

func (s *Server) handleUpdateCreditCard(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "cartão não encontrado")
		return
	}
	var req struct {
		Name                *string `json:"name"`
		Issuer              *string `json:"issuer"`
		LimitCents          *int64  `json:"limit_cents"`
		ClosingDay          *int    `json:"closing_day"`
		DueDay              *int    `json:"due_day"`
		PaymentAccountID    *string `json:"payment_account_id"`
		ClearPaymentAccount bool    `json:"clear_payment_account"`
		Archived            *bool   `json:"archived"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	up := store.CardUpdate{Archived: req.Archived, ClearPaymentAccount: req.ClearPaymentAccount}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if !validNameLen(name, 1, 80) {
			writeError(w, http.StatusBadRequest, codeValidation, "nome do cartão deve ter entre 1 e 80 caracteres")
			return
		}
		up.Name = &name
	}
	if req.Issuer != nil {
		issuer := strings.TrimSpace(*req.Issuer)
		if !validNameLen(issuer, 0, 80) {
			writeError(w, http.StatusBadRequest, codeValidation, "emissor deve ter até 80 caracteres")
			return
		}
		up.Issuer = &issuer
	}
	if req.LimitCents != nil {
		if *req.LimitCents < 0 {
			writeError(w, http.StatusBadRequest, codeValidation, "limite não pode ser negativo")
			return
		}
		up.LimitCents = req.LimitCents
	}
	if req.ClosingDay != nil {
		if *req.ClosingDay < 1 || *req.ClosingDay > 28 {
			writeError(w, http.StatusBadRequest, codeValidation, "fechamento deve estar entre 1 e 28")
			return
		}
		up.ClosingDay = req.ClosingDay
	}
	if req.DueDay != nil {
		if *req.DueDay < 1 || *req.DueDay > 28 {
			writeError(w, http.StatusBadRequest, codeValidation, "vencimento deve estar entre 1 e 28")
			return
		}
		up.DueDay = req.DueDay
	}
	if req.PaymentAccountID != nil && !req.ClearPaymentAccount {
		payAcc, msg, err := s.resolveCardPaymentAccount(r, *ac.HouseholdID, *req.PaymentAccountID)
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		if msg != "" {
			writeError(w, http.StatusBadRequest, codeValidation, msg)
			return
		}
		up.PaymentAccountID = payAcc
	}
	c, err := store.UpdateCreditCard(r.Context(), s.pool, *ac.HouseholdID, id, up)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "cartão não encontrado")
		case errors.Is(err, store.ErrDuplicate):
			writeError(w, http.StatusConflict, codeConflict, "já existe um cartão com esse nome")
		case errors.Is(err, store.ErrCardHasPayments):
			writeError(w, http.StatusConflict, codeConflict, "não é possível alterar o dia de fechamento de um cartão com pagamentos registrados")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, codeConflict, "cartão com faturas em aberto não pode ser arquivado")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, cardToJSON(c))
}
