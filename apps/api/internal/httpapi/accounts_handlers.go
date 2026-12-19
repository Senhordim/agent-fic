package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/store"
)

func validAccountType(t string) bool {
	switch t {
	case "checking", "savings", "cash", "other":
		return true
	}
	return false
}

func accountToJSON(a store.BankAccount) map[string]any {
	out := map[string]any{
		"id":                    a.ID.String(),
		"name":                  a.Name,
		"institution":           a.Institution,
		"type":                  a.Type,
		"initial_balance_cents": a.InitialBalanceCents,
		"balance_cents":         a.BalanceCents,
		"archived_at":           nil,
		"created_at":            a.CreatedAt.UTC().Format(time.RFC3339),
	}
	if a.ArchivedAt != nil {
		out["archived_at"] = a.ArchivedAt.UTC().Format(time.RFC3339)
	}
	return out
}

func (s *Server) handleListBankAccounts(w http.ResponseWriter, r *http.Request, ac authCtx) {
	includeArchived := r.URL.Query().Get("include_archived") == "true" || r.URL.Query().Get("include_archived") == "1"
	items, err := store.ListBankAccounts(r.Context(), s.pool, *ac.HouseholdID, includeArchived)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, a := range items {
		out = append(out, accountToJSON(a))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) handleCreateBankAccount(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Name                string `json:"name"`
		Institution         string `json:"institution"`
		Type                string `json:"type"`
		InitialBalanceCents int64  `json:"initial_balance_cents"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if !validNameLen(name, 1, 80) {
		writeError(w, http.StatusBadRequest, codeValidation, "nome da conta deve ter entre 1 e 80 caracteres")
		return
	}
	institution := strings.TrimSpace(req.Institution)
	if !validNameLen(institution, 0, 80) {
		writeError(w, http.StatusBadRequest, codeValidation, "instituição deve ter até 80 caracteres")
		return
	}
	if !validAccountType(req.Type) {
		writeError(w, http.StatusBadRequest, codeValidation, "tipo deve ser checking, savings, cash ou other")
		return
	}
	a, err := store.CreateBankAccount(r.Context(), s.pool, *ac.HouseholdID, store.AccountInput{
		Name: name, Institution: institution, Type: req.Type, InitialBalanceCents: req.InitialBalanceCents,
	})
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			writeError(w, http.StatusConflict, codeConflict, "já existe uma conta com esse nome")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, accountToJSON(a))
}

func (s *Server) handleGetBankAccount(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "conta não encontrada")
		return
	}
	a, err := store.GetBankAccount(r.Context(), s.pool, *ac.HouseholdID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "conta não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, accountToJSON(a))
}

func (s *Server) handleUpdateBankAccount(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "conta não encontrada")
		return
	}
	var req struct {
		Name                *string `json:"name"`
		Institution         *string `json:"institution"`
		Type                *string `json:"type"`
		InitialBalanceCents *int64  `json:"initial_balance_cents"`
		Archived            *bool   `json:"archived"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	up := store.AccountUpdate{InitialBalanceCents: req.InitialBalanceCents, Archived: req.Archived}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if !validNameLen(name, 1, 80) {
			writeError(w, http.StatusBadRequest, codeValidation, "nome da conta deve ter entre 1 e 80 caracteres")
			return
		}
		up.Name = &name
	}
	if req.Institution != nil {
		institution := strings.TrimSpace(*req.Institution)
		if !validNameLen(institution, 0, 80) {
			writeError(w, http.StatusBadRequest, codeValidation, "instituição deve ter até 80 caracteres")
			return
		}
		up.Institution = &institution
	}
	if req.Type != nil {
		if !validAccountType(*req.Type) {
			writeError(w, http.StatusBadRequest, codeValidation, "tipo deve ser checking, savings, cash ou other")
			return
		}
		up.Type = req.Type
	}
	a, err := store.UpdateBankAccount(r.Context(), s.pool, *ac.HouseholdID, id, up)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "conta não encontrada")
		case errors.Is(err, store.ErrDuplicate):
			writeError(w, http.StatusConflict, codeConflict, "já existe uma conta com esse nome")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, accountToJSON(a))
}
