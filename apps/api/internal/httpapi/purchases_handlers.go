package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

func purchaseToJSON(p store.Purchase) map[string]any {
	return map[string]any{
		"id":                 p.ID.String(),
		"credit_card_id":     p.CreditCardID.String(),
		"credit_card_name":   p.CreditCardName,
		"description":        p.Description,
		"category_id":        p.CategoryID.String(),
		"category":           categoryToJSON(p.Category),
		"total_amount_cents": p.TotalAmountCents,
		"installments_count": p.InstallmentsCount,
		"purchase_date":      finance.FormatDate(p.PurchaseDate),
		"created_at":         p.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func invoiceToJSON(inv store.Invoice) map[string]any {
	items := make([]map[string]any, 0, len(inv.Items))
	for _, it := range inv.Items {
		items = append(items, map[string]any{
			"purchase_id":        it.PurchaseID.String(),
			"description":        it.Description,
			"category":           categoryToJSON(it.Category),
			"installment_number": it.InstallmentNumber,
			"installments_count": it.InstallmentsCount,
			"amount_cents":       it.AmountCents,
			"purchase_date":      finance.FormatDate(it.PurchaseDate),
		})
	}
	return map[string]any{
		"closing_date":      finance.FormatDate(inv.ClosingDate),
		"due_date":          finance.FormatDate(inv.DueDate),
		"total_cents":       inv.TotalCents,
		"paid_cents":        inv.PaidCents,
		"outstanding_cents": inv.OutstandingCents,
		"is_closed":         inv.IsClosed,
		"items":             items,
	}
}

// resolvePurchaseCard valida que o cartão existe na casa e não está arquivado.
func (s *Server) resolvePurchaseCard(ctx context.Context, householdID uuid.UUID, rawID string) (uuid.UUID, string, error) {
	id, err := uuid.Parse(strings.TrimSpace(rawID))
	if err != nil {
		return uuid.Nil, "cartão não encontrado", nil
	}
	card, err := store.GetCreditCard(ctx, s.pool, householdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return uuid.Nil, "cartão não encontrado", nil
		}
		return uuid.Nil, "", err
	}
	if card.ArchivedAt != nil {
		return uuid.Nil, "cartão arquivado", nil
	}
	return id, "", nil
}

func validPurchaseNumbers(total int64, installments int) string {
	if installments < 1 || installments > 60 {
		return "número de parcelas deve estar entre 1 e 60"
	}
	if total <= 0 {
		return "valor total deve ser maior que zero"
	}
	if total < int64(installments) {
		return "valor total deve ser pelo menos o número de parcelas (cada parcela >= 1 centavo)"
	}
	return ""
}

func (s *Server) handleListPurchases(w http.ResponseWriter, r *http.Request, ac authCtx) {
	q := r.URL.Query()
	var f store.PurchaseFilter
	var ok bool
	if f.From, ok = parseOptionalDate(q.Get("from")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "data inválida; use YYYY-MM-DD")
		return
	}
	if f.To, ok = parseOptionalDate(q.Get("to")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "data inválida; use YYYY-MM-DD")
		return
	}
	if f.CreditCardID, ok = parseOptionalUUID(q.Get("credit_card_id")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "credit_card_id inválido")
		return
	}
	if f.CategoryID, ok = parseOptionalUUID(q.Get("category_id")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "category_id inválido")
		return
	}
	f.Search = strings.TrimSpace(q.Get("search"))
	if f.Limit, ok = parseLimit(q.Get("limit")); !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "limit deve estar entre 1 e 100")
		return
	}
	f.Cursor = q.Get("cursor")

	items, next, err := store.ListPurchases(r.Context(), s.pool, *ac.HouseholdID, f)
	if err != nil {
		if errors.Is(err, store.ErrBadCursor) {
			writeError(w, http.StatusBadRequest, codeValidation, "cursor inválido")
			return
		}
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, p := range items {
		out = append(out, purchaseToJSON(p))
	}
	var nextVal any
	if next != "" {
		nextVal = next
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "next_cursor": nextVal})
}

func (s *Server) handleCreatePurchase(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		CreditCardID      string `json:"credit_card_id"`
		Description       string `json:"description"`
		CategoryID        string `json:"category_id"`
		TotalAmountCents  int64  `json:"total_amount_cents"`
		InstallmentsCount int    `json:"installments_count"`
		PurchaseDate      string `json:"purchase_date"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	cardID, msg, err := s.resolvePurchaseCard(r.Context(), *ac.HouseholdID, req.CreditCardID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	catID, msg, err := s.resolveCategoryForKind(r.Context(), *ac.HouseholdID, "expense", req.CategoryID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	desc, ok := validDescription(req.Description, 120)
	if !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "descrição deve ter entre 1 e 120 caracteres")
		return
	}
	if msg := validPurchaseNumbers(req.TotalAmountCents, req.InstallmentsCount); msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	purchaseDate, err := finance.ParseDate(req.PurchaseDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, "data da compra inválida; use YYYY-MM-DD")
		return
	}
	p, err := store.CreatePurchase(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, store.PurchaseInput{
		CreditCardID: cardID, Description: desc, CategoryID: catID,
		TotalAmountCents: req.TotalAmountCents, InstallmentsCount: req.InstallmentsCount, PurchaseDate: purchaseDate,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, purchaseToJSON(p))
}

func (s *Server) handleGetPurchase(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "compra não encontrada")
		return
	}
	p, err := store.GetPurchase(r.Context(), s.pool, *ac.HouseholdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "compra não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, purchaseToJSON(p))
}

func (s *Server) handleUpdatePurchase(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "compra não encontrada")
		return
	}
	var req struct {
		CreditCardID      *string `json:"credit_card_id"`
		Description       *string `json:"description"`
		CategoryID        *string `json:"category_id"`
		TotalAmountCents  *int64  `json:"total_amount_cents"`
		InstallmentsCount *int    `json:"installments_count"`
		PurchaseDate      *string `json:"purchase_date"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	current, err := store.GetPurchase(r.Context(), s.pool, *ac.HouseholdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "compra não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	up := store.PurchaseUpdate{}
	if req.CreditCardID != nil {
		cardID, msg, err := s.resolvePurchaseCard(r.Context(), *ac.HouseholdID, *req.CreditCardID)
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		if msg != "" {
			writeError(w, http.StatusBadRequest, codeValidation, msg)
			return
		}
		up.CreditCardID = &cardID
	}
	if req.CategoryID != nil {
		catID, msg, err := s.resolveCategoryForKind(r.Context(), *ac.HouseholdID, "expense", *req.CategoryID)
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
	if req.Description != nil {
		desc, ok := validDescription(*req.Description, 120)
		if !ok {
			writeError(w, http.StatusBadRequest, codeValidation, "descrição deve ter entre 1 e 120 caracteres")
			return
		}
		up.Description = &desc
	}
	if req.TotalAmountCents != nil || req.InstallmentsCount != nil {
		total := current.TotalAmountCents
		if req.TotalAmountCents != nil {
			total = *req.TotalAmountCents
		}
		n := current.InstallmentsCount
		if req.InstallmentsCount != nil {
			n = *req.InstallmentsCount
		}
		if msg := validPurchaseNumbers(total, n); msg != "" {
			writeError(w, http.StatusBadRequest, codeValidation, msg)
			return
		}
	}
	up.TotalAmountCents = req.TotalAmountCents
	up.InstallmentsCount = req.InstallmentsCount
	if req.PurchaseDate != nil {
		d, err := finance.ParseDate(*req.PurchaseDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "data da compra inválida; use YYYY-MM-DD")
			return
		}
		up.PurchaseDate = &d
	}
	p, err := store.UpdatePurchase(r.Context(), s.pool, *ac.HouseholdID, id, up)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "compra não encontrada")
			return
		}
		if errors.Is(err, store.ErrPurchasePaid) {
			writeError(w, http.StatusConflict, codeConflict, "compra de fatura já paga não pode ser alterada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, purchaseToJSON(p))
}

func (s *Server) handleDeletePurchase(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "compra não encontrada")
		return
	}
	if err := store.DeletePurchase(r.Context(), s.pool, *ac.HouseholdID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "compra não encontrada")
			return
		}
		if errors.Is(err, store.ErrPurchasePaid) {
			writeError(w, http.StatusConflict, codeConflict, "compra de fatura já paga não pode ser excluída")
			return
		}
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCardInvoices(w http.ResponseWriter, r *http.Request, ac authCtx) {
	cardID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "cartão não encontrado")
		return
	}
	invs, err := store.CardInvoices(r.Context(), s.pool, *ac.HouseholdID, cardID, finance.Today(s.now()))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "cartão não encontrado")
			return
		}
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(invs))
	for _, inv := range invs {
		out = append(out, invoiceToJSON(inv))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}
