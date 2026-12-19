package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

func debtToJSON(d store.Debt) map[string]any {
	return map[string]any{
		"id":                        d.ID.String(),
		"name":                      d.Name,
		"creditor":                  d.Creditor,
		"kind":                      d.Kind,
		"outstanding_balance_cents": d.OutstandingBalanceCents,
		"interest_rate_monthly_bps": d.InterestRateMonthlyBps,
		"installment_amount_cents":  d.InstallmentAmountCents,
		"installments_remaining":    d.InstallmentsRemaining,
		"due_day":                   d.DueDay,
		"status":                    d.Status,
		"notes":                     d.Notes,
		"created_at":                d.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":                d.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func balanceUpdateToJSON(u store.DebtBalanceUpdate) map[string]any {
	return map[string]any{
		"id":                     u.ID.String(),
		"previous_balance_cents": u.PreviousBalanceCents,
		"new_balance_cents":      u.NewBalanceCents,
		"note":                   u.Note,
		"created_at":             u.CreatedAt.UTC().Format(time.RFC3339),
	}
}

type nullableInt struct {
	Set   bool
	Value *int
}

func (n *nullableInt) UnmarshalJSON(data []byte) error {
	n.Set = true
	if string(data) == "null" {
		n.Value = nil
		return nil
	}
	var v int
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	n.Value = &v
	return nil
}

type nullableInt64 struct {
	Set   bool
	Value *int64
}

func (n *nullableInt64) UnmarshalJSON(data []byte) error {
	n.Set = true
	if string(data) == "null" {
		n.Value = nil
		return nil
	}
	var v int64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	n.Value = &v
	return nil
}

func validDebtKind(k string) bool {
	switch k {
	case "loan", "financing", "personal", "revolving", "other":
		return true
	}
	return false
}

func validDebtDates(dueDay *int, bps *int, installment *int64, remaining *int) string {
	if dueDay != nil && (*dueDay < 1 || *dueDay > 28) {
		return "dia de vencimento deve estar entre 1 e 28"
	}
	if bps != nil && *bps < 0 {
		return "juros mensais não podem ser negativos"
	}
	if installment != nil && *installment <= 0 {
		return "valor da parcela deve ser maior que zero"
	}
	if remaining != nil && *remaining < 0 {
		return "parcelas restantes não podem ser negativas"
	}
	return ""
}

func (s *Server) handleListDebts(w http.ResponseWriter, r *http.Request, ac authCtx) {
	status := r.URL.Query().Get("status")
	if status != "" && status != "active" && status != "settled" {
		writeError(w, http.StatusBadRequest, codeValidation, "status inválido")
		return
	}
	items, err := store.ListDebts(r.Context(), s.pool, *ac.HouseholdID, status)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, d := range items {
		out = append(out, debtToJSON(d))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) handleCreateDebt(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Name                    string `json:"name"`
		Creditor                string `json:"creditor"`
		Kind                    string `json:"kind"`
		OutstandingBalanceCents int64  `json:"outstanding_balance_cents"`
		InterestRateMonthlyBps  *int   `json:"interest_rate_monthly_bps"`
		InstallmentAmountCents  *int64 `json:"installment_amount_cents"`
		InstallmentsRemaining   *int   `json:"installments_remaining"`
		DueDay                  *int   `json:"due_day"`
		Notes                   string `json:"notes"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if !validNameLen(name, 1, 80) {
		writeError(w, http.StatusBadRequest, codeValidation, "nome da dívida deve ter entre 1 e 80 caracteres")
		return
	}
	creditor := strings.TrimSpace(req.Creditor)
	if !validNameLen(creditor, 0, 80) {
		writeError(w, http.StatusBadRequest, codeValidation, "credor deve ter até 80 caracteres")
		return
	}
	if !validDebtKind(req.Kind) {
		writeError(w, http.StatusBadRequest, codeValidation, "tipo deve ser loan, financing, personal, revolving ou other")
		return
	}
	if req.OutstandingBalanceCents < 0 {
		writeError(w, http.StatusBadRequest, codeValidation, "saldo devedor não pode ser negativo")
		return
	}
	if msg := validDebtDates(req.DueDay, req.InterestRateMonthlyBps, req.InstallmentAmountCents, req.InstallmentsRemaining); msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	notes := strings.TrimSpace(req.Notes)
	if !validNameLen(notes, 0, 500) {
		writeError(w, http.StatusBadRequest, codeValidation, "observações devem ter até 500 caracteres")
		return
	}
	d, err := store.CreateDebt(r.Context(), s.pool, *ac.HouseholdID, store.DebtInput{
		Name: name, Creditor: creditor, Kind: req.Kind, OutstandingBalanceCents: req.OutstandingBalanceCents,
		InterestRateMonthlyBps: req.InterestRateMonthlyBps, InstallmentAmountCents: req.InstallmentAmountCents,
		InstallmentsRemaining: req.InstallmentsRemaining, DueDay: req.DueDay, Notes: notes,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, debtToJSON(d))
}

func (s *Server) handleGetDebt(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
		return
	}
	d, updates, payments, err := store.GetDebtDetail(r.Context(), s.pool, *ac.HouseholdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	upOut := make([]map[string]any, 0, len(updates))
	for _, u := range updates {
		upOut = append(upOut, balanceUpdateToJSON(u))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"debt":            debtToJSON(d),
		"balance_updates": upOut,
		"payments":        transactionsToJSON(payments),
	})
}

func (s *Server) handleUpdateDebt(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
		return
	}
	var req struct {
		Name                   *string       `json:"name"`
		Creditor               *string       `json:"creditor"`
		Kind                   *string       `json:"kind"`
		InterestRateMonthlyBps nullableInt   `json:"interest_rate_monthly_bps"`
		InstallmentAmountCents nullableInt64 `json:"installment_amount_cents"`
		InstallmentsRemaining  nullableInt   `json:"installments_remaining"`
		DueDay                 nullableInt   `json:"due_day"`
		Notes                  *string       `json:"notes"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	up := store.DebtUpdate{}
	if req.InterestRateMonthlyBps.Set {
		if req.InterestRateMonthlyBps.Value == nil {
			up.ClearInterestRate = true
		} else {
			up.InterestRateMonthlyBps = req.InterestRateMonthlyBps.Value
		}
	}
	if req.InstallmentAmountCents.Set {
		if req.InstallmentAmountCents.Value == nil {
			up.ClearInstallmentAmount = true
		} else {
			up.InstallmentAmountCents = req.InstallmentAmountCents.Value
		}
	}
	if req.InstallmentsRemaining.Set {
		if req.InstallmentsRemaining.Value == nil {
			up.ClearInstallmentsRemaining = true
		} else {
			up.InstallmentsRemaining = req.InstallmentsRemaining.Value
		}
	}
	if req.DueDay.Set {
		if req.DueDay.Value == nil {
			up.ClearDueDay = true
		} else {
			up.DueDay = req.DueDay.Value
		}
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if !validNameLen(name, 1, 80) {
			writeError(w, http.StatusBadRequest, codeValidation, "nome da dívida deve ter entre 1 e 80 caracteres")
			return
		}
		up.Name = &name
	}
	if req.Creditor != nil {
		creditor := strings.TrimSpace(*req.Creditor)
		if !validNameLen(creditor, 0, 80) {
			writeError(w, http.StatusBadRequest, codeValidation, "credor deve ter até 80 caracteres")
			return
		}
		up.Creditor = &creditor
	}
	if req.Kind != nil {
		if !validDebtKind(*req.Kind) {
			writeError(w, http.StatusBadRequest, codeValidation, "tipo deve ser loan, financing, personal, revolving ou other")
			return
		}
		up.Kind = req.Kind
	}
	if msg := validDebtDates(up.DueDay, up.InterestRateMonthlyBps, up.InstallmentAmountCents, up.InstallmentsRemaining); msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	if req.Notes != nil {
		notes := strings.TrimSpace(*req.Notes)
		if !validNameLen(notes, 0, 500) {
			writeError(w, http.StatusBadRequest, codeValidation, "observações devem ter até 500 caracteres")
			return
		}
		up.Notes = &notes
	}
	d, err := store.UpdateDebt(r.Context(), s.pool, *ac.HouseholdID, id, up)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, codeConflict, "dívida quitada não pode ser editada")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, debtToJSON(d))
}

func (s *Server) handleDeleteDebt(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
		return
	}
	if err := store.DeleteDebt(r.Context(), s.pool, *ac.HouseholdID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handlePayDebt(w http.ResponseWriter, r *http.Request, ac authCtx) {
	debtID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
		return
	}
	var req struct {
		BankAccountID string `json:"bank_account_id"`
		AmountCents   int64  `json:"amount_cents"`
		OccurredOn    string `json:"occurred_on"`
		CategoryID    string `json:"category_id"`
		Description   string `json:"description"`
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
	if req.AmountCents <= 0 {
		writeError(w, http.StatusBadRequest, codeValidation, "valor deve ser maior que zero")
		return
	}
	occurredOn := finance.Today(s.now())
	if strings.TrimSpace(req.OccurredOn) != "" {
		occurredOn, err = finance.ParseDate(strings.TrimSpace(req.OccurredOn))
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "data inválida; use YYYY-MM-DD")
			return
		}
	}
	desc := ""
	if strings.TrimSpace(req.Description) != "" {
		d, ok := validDescription(req.Description, 120)
		if !ok {
			writeError(w, http.StatusBadRequest, codeValidation, "descrição deve ter entre 1 e 120 caracteres")
			return
		}
		desc = d
	}
	var catID uuid.UUID
	if strings.TrimSpace(req.CategoryID) == "" {
		id, err := store.FindCategoryByNameKind(r.Context(), s.pool, *ac.HouseholdID, "Dívidas", "expense")
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusBadRequest, codeValidation, "informe category_id (categoria 'Dívidas' não encontrada)")
				return
			}
			s.internalError(w, r, err)
			return
		}
		catID = id
	} else {
		id, msg, err := s.resolveCategoryForKind(r.Context(), *ac.HouseholdID, "expense", req.CategoryID)
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		if msg != "" {
			writeError(w, http.StatusBadRequest, codeValidation, msg)
			return
		}
		catID = id
	}
	d, txn, err := store.PayDebt(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, debtID, accID, catID, req.AmountCents, occurredOn, desc)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, codeConflict, "dívida já está quitada")
		case errors.Is(err, store.ErrInvalidAmount):
			writeError(w, http.StatusBadRequest, codeValidation, "valor inválido ou maior que o saldo devedor")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"debt":        debtToJSON(d),
		"transaction": transactionToJSON(txn),
	})
}

func (s *Server) handleUpdateDebtBalance(w http.ResponseWriter, r *http.Request, ac authCtx) {
	debtID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
		return
	}
	var req struct {
		NewBalanceCents int64  `json:"new_balance_cents"`
		Note            string `json:"note"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	note := strings.TrimSpace(req.Note)
	if !validNameLen(note, 0, 500) {
		writeError(w, http.StatusBadRequest, codeValidation, "observação deve ter até 500 caracteres")
		return
	}
	d, up, err := store.UpdateDebtBalance(r.Context(), s.pool, *ac.HouseholdID, debtID, req.NewBalanceCents, note)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, codeConflict, "dívida quitada não pode ser atualizada")
		case errors.Is(err, store.ErrInvalidAmount):
			writeError(w, http.StatusBadRequest, codeValidation, "novo saldo não pode ser negativo")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"debt":   debtToJSON(d),
		"update": balanceUpdateToJSON(up),
	})
}
