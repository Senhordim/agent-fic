package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

func uuidPtrStr(p *uuid.UUID) any {
	if p == nil {
		return nil
	}
	return p.String()
}

func transactionToJSON(t store.Transaction) map[string]any {
	var cat any
	if t.Category != nil {
		cat = categoryToJSON(*t.Category)
	}
	return map[string]any{
		"id":                t.ID.String(),
		"kind":              t.Kind,
		"amount_cents":      t.AmountCents,
		"occurred_on":       finance.FormatDate(t.OccurredOn),
		"description":       t.Description,
		"category":          cat,
		"bank_account_id":   t.BankAccountID.String(),
		"bank_account_name": t.BankAccountName,
		"transfer_group_id": uuidPtrStr(t.TransferGroupID),
		"card_payment_id":   uuidPtrStr(t.CardPaymentID),
		"future_income_id":  uuidPtrStr(t.FutureIncomeID),
		"debt_id":           uuidPtrStr(t.DebtID),
		"created_at":        t.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func transactionsToJSON(items []store.Transaction) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, t := range items {
		out = append(out, transactionToJSON(t))
	}
	return out
}

// resolveCategoryForKind valida que a categoria existe na casa, não está arquivada e é do kind.
// Devolve (id, msgValidação, errInterno).
func (s *Server) resolveCategoryForKind(ctx context.Context, householdID uuid.UUID, kind, rawID string) (uuid.UUID, string, error) {
	id, err := uuid.Parse(strings.TrimSpace(rawID))
	if err != nil {
		return uuid.Nil, "categoria não encontrada", nil
	}
	c, err := store.GetCategory(ctx, s.pool, householdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return uuid.Nil, "categoria não encontrada", nil
		}
		return uuid.Nil, "", err
	}
	if c.ArchivedAt != nil {
		return uuid.Nil, "categoria arquivada", nil
	}
	if c.Kind != kind {
		return uuid.Nil, "a categoria deve ser do tipo " + kind, nil
	}
	return id, "", nil
}

// resolveActiveAccount valida que a conta existe na casa e não está arquivada.
func (s *Server) resolveActiveAccount(ctx context.Context, householdID uuid.UUID, rawID string) (uuid.UUID, string, error) {
	id, err := uuid.Parse(strings.TrimSpace(rawID))
	if err != nil {
		return uuid.Nil, "conta não encontrada", nil
	}
	a, err := store.GetBankAccount(ctx, s.pool, householdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return uuid.Nil, "conta não encontrada", nil
		}
		return uuid.Nil, "", err
	}
	if a.ArchivedAt != nil {
		return uuid.Nil, "conta arquivada", nil
	}
	return id, "", nil
}

func validDescription(s string, max int) (string, bool) {
	d := strings.TrimSpace(s)
	if !validNameLen(d, 1, max) {
		return "", false
	}
	return d, true
}

func parseLimit(raw string) (int, bool) {
	if raw == "" {
		return 0, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 100 {
		return 0, false
	}
	return n, true
}

func parseOptionalDate(raw string) (*time.Time, bool) {
	if raw == "" {
		return nil, true
	}
	d, err := finance.ParseDate(raw)
	if err != nil {
		return nil, false
	}
	return &d, true
}

func parseOptionalUUID(raw string) (*uuid.UUID, bool) {
	if raw == "" {
		return nil, true
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, false
	}
	return &id, true
}

func (s *Server) handleListTransactions(w http.ResponseWriter, r *http.Request, ac authCtx) {
	q := r.URL.Query()
	var f store.TransactionFilter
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
	f.Search = strings.TrimSpace(q.Get("search"))
	if f.Limit, ok = parseLimit(q.Get("limit")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "limit deve estar entre 1 e 100")
		return
	}
	f.Cursor = q.Get("cursor")

	items, next, err := store.ListTransactions(r.Context(), s.pool, *ac.HouseholdID, f)
	if err != nil {
		if errors.Is(err, store.ErrBadCursor) {
			writeError(w, http.StatusBadRequest, codeValidation, "cursor inválido")
			return
		}
		s.internalError(w, r, err)
		return
	}
	var nextVal any
	if next != "" {
		nextVal = next
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": transactionsToJSON(items), "next_cursor": nextVal})
}

func (s *Server) handleCreateTransaction(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Kind          string `json:"kind"`
		AmountCents   int64  `json:"amount_cents"`
		OccurredOn    string `json:"occurred_on"`
		Description   string `json:"description"`
		CategoryID    string `json:"category_id"`
		BankAccountID string `json:"bank_account_id"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if !validFinanceKind(req.Kind) {
		writeError(w, http.StatusBadRequest, codeValidation, "tipo deve ser income ou expense")
		return
	}
	if req.AmountCents <= 0 {
		writeError(w, http.StatusBadRequest, codeValidation, "valor deve ser maior que zero")
		return
	}
	occurred, err := finance.ParseDate(req.OccurredOn)
	if err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, "data inválida; use YYYY-MM-DD")
		return
	}
	desc, ok := validDescription(req.Description, 120)
	if !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "descrição deve ter entre 1 e 120 caracteres")
		return
	}
	catID, msg, err := s.resolveCategoryForKind(r.Context(), *ac.HouseholdID, req.Kind, req.CategoryID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, msg)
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
	tx, err := store.CreateTransaction(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, store.TransactionInput{
		Kind: req.Kind, AmountCents: req.AmountCents, OccurredOn: occurred,
		Description: desc, CategoryID: catID, BankAccountID: accID,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, transactionToJSON(tx))
}

func (s *Server) handleGetTransaction(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "lançamento não encontrado")
		return
	}
	tx, err := store.GetTransaction(r.Context(), s.pool, *ac.HouseholdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "lançamento não encontrado")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, transactionToJSON(tx))
}

func (s *Server) handleUpdateTransaction(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "lançamento não encontrado")
		return
	}
	var req struct {
		AmountCents   *int64  `json:"amount_cents"`
		OccurredOn    *string `json:"occurred_on"`
		Description   *string `json:"description"`
		CategoryID    *string `json:"category_id"`
		BankAccountID *string `json:"bank_account_id"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	current, err := store.GetTransaction(r.Context(), s.pool, *ac.HouseholdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "lançamento não encontrado")
			return
		}
		s.internalError(w, r, err)
		return
	}
	up := store.TransactionUpdate{AmountCents: req.AmountCents}
	if req.AmountCents != nil && *req.AmountCents <= 0 {
		writeError(w, http.StatusBadRequest, codeValidation, "valor deve ser maior que zero")
		return
	}
	if req.OccurredOn != nil {
		d, err := finance.ParseDate(*req.OccurredOn)
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "data inválida; use YYYY-MM-DD")
			return
		}
		up.OccurredOn = &d
	}
	if req.Description != nil {
		desc, ok := validDescription(*req.Description, 120)
		if !ok {
			writeError(w, http.StatusBadRequest, codeValidation, "descrição deve ter entre 1 e 120 caracteres")
			return
		}
		up.Description = &desc
	}
	if req.CategoryID != nil {
		catID, msg, err := s.resolveCategoryForKind(r.Context(), *ac.HouseholdID, current.Kind, *req.CategoryID)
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
	if req.BankAccountID != nil {
		accID, msg, err := s.resolveActiveAccount(r.Context(), *ac.HouseholdID, *req.BankAccountID)
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		if msg != "" {
			writeError(w, http.StatusBadRequest, codeValidation, msg)
			return
		}
		up.BankAccountID = &accID
	}
	tx, err := store.UpdateTransaction(r.Context(), s.pool, *ac.HouseholdID, id, up)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "lançamento não encontrado")
		case errors.Is(err, store.ErrLinked):
			writeError(w, http.StatusConflict, codeConflict, "lançamento vinculado não pode ser editado diretamente")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, transactionToJSON(tx))
}

func (s *Server) handleDeleteTransaction(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "lançamento não encontrado")
		return
	}
	if err := store.DeleteTransaction(r.Context(), s.pool, *ac.HouseholdID, id); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "lançamento não encontrado")
		case errors.Is(err, store.ErrLinked):
			writeError(w, http.StatusConflict, codeConflict, "lançamento vinculado não pode ser excluído diretamente")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCreateTransfer(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		FromAccountID string `json:"from_account_id"`
		ToAccountID   string `json:"to_account_id"`
		AmountCents   int64  `json:"amount_cents"`
		OccurredOn    string `json:"occurred_on"`
		Description   string `json:"description"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.AmountCents <= 0 {
		writeError(w, http.StatusBadRequest, codeValidation, "valor deve ser maior que zero")
		return
	}
	occurred, err := finance.ParseDate(req.OccurredOn)
	if err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, "data inválida; use YYYY-MM-DD")
		return
	}
	desc := strings.TrimSpace(req.Description)
	if !validNameLen(desc, 0, 120) {
		writeError(w, http.StatusBadRequest, codeValidation, "descrição deve ter até 120 caracteres")
		return
	}
	fromID, msg, err := s.resolveActiveAccount(r.Context(), *ac.HouseholdID, req.FromAccountID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, "conta de origem: "+msg)
		return
	}
	toID, msg, err := s.resolveActiveAccount(r.Context(), *ac.HouseholdID, req.ToAccountID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, "conta de destino: "+msg)
		return
	}
	if fromID == toID {
		writeError(w, http.StatusBadRequest, codeValidation, "as contas de origem e destino devem ser diferentes")
		return
	}
	from, to, err := store.CreateTransfer(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, fromID, toID, req.AmountCents, occurred, desc)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusBadRequest, codeValidation, "conta não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"transfer_group_id": from.TransferGroupID.String(),
		"from":              transactionToJSON(from),
		"to":                transactionToJSON(to),
	})
}
