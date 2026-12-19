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

func categoryRuleToJSON(r store.CategoryRule) map[string]any {
	var cat any
	if r.Category != nil {
		cat = categoryToJSON(*r.Category)
	}
	return map[string]any{
		"id":          r.ID.String(),
		"kind":        r.Kind,
		"match_key":   r.MatchKey,
		"category_id": r.CategoryID.String(),
		"category":    cat,
		"created_at":  r.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":  r.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *Server) handleListCategoryRules(w http.ResponseWriter, r *http.Request, ac authCtx) {
	kind := r.URL.Query().Get("kind")
	if kind != "" && !validFinanceKind(kind) {
		writeError(w, http.StatusBadRequest, codeValidation, "tipo deve ser income ou expense")
		return
	}
	items, err := store.ListCategoryRules(r.Context(), s.pool, *ac.HouseholdID, kind)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		out = append(out, categoryRuleToJSON(it))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) handleCreateCategoryRule(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Description string `json:"description"`
		Kind        string `json:"kind"`
		CategoryID  string `json:"category_id"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if !validFinanceKind(req.Kind) {
		writeError(w, http.StatusBadRequest, codeValidation, "tipo deve ser income ou expense")
		return
	}
	key := finance.CounterpartyKey(req.Description)
	if key == "" {
		writeError(w, http.StatusBadRequest, codeValidation, "descrição inválida para lembrar o favorecido")
		return
	}
	catID, msg, err := s.resolveCategoryForKind(r.Context(), *ac.HouseholdID, req.Kind, strings.TrimSpace(req.CategoryID))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	rule, err := store.UpsertCategoryRule(r.Context(), s.pool, *ac.HouseholdID, req.Kind, key, catID, s.now())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, categoryRuleToJSON(rule))
}

func (s *Server) handleDeleteCategoryRule(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "regra não encontrada")
		return
	}
	if err := store.DeleteCategoryRule(r.Context(), s.pool, *ac.HouseholdID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "regra não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
