package httpapi

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"agentfic/api/internal/store"
)

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func validFinanceKind(k string) bool { return k == "income" || k == "expense" }

func categoryToJSON(c store.Category) map[string]any {
	out := map[string]any{
		"id":          c.ID.String(),
		"name":        c.Name,
		"kind":        c.Kind,
		"color":       c.Color,
		"icon":        c.Icon,
		"archived_at": nil,
		"created_at":  c.CreatedAt.UTC().Format(time.RFC3339),
	}
	if c.ArchivedAt != nil {
		out["archived_at"] = c.ArchivedAt.UTC().Format(time.RFC3339)
	}
	return out
}

func categoriesToJSON(items []store.Category) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, c := range items {
		out = append(out, categoryToJSON(c))
	}
	return out
}

func validNameLen(s string, min, max int) bool {
	n := utf8.RuneCountInString(s)
	return n >= min && n <= max
}

func (s *Server) handleListCategories(w http.ResponseWriter, r *http.Request, ac authCtx) {
	kind := r.URL.Query().Get("kind")
	if kind != "" && !validFinanceKind(kind) {
		writeError(w, http.StatusBadRequest, codeValidation, "tipo deve ser income ou expense")
		return
	}
	includeArchived := r.URL.Query().Get("include_archived") == "true" || r.URL.Query().Get("include_archived") == "1"
	items, err := store.ListCategories(r.Context(), s.pool, *ac.HouseholdID, kind, includeArchived)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": categoriesToJSON(items)})
}

func (s *Server) handleCreateCategory(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Name  string `json:"name"`
		Kind  string `json:"kind"`
		Color string `json:"color"`
		Icon  string `json:"icon"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if !validNameLen(name, 1, 40) {
		writeError(w, http.StatusBadRequest, codeValidation, "nome da categoria deve ter entre 1 e 40 caracteres")
		return
	}
	if !validFinanceKind(req.Kind) {
		writeError(w, http.StatusBadRequest, codeValidation, "tipo deve ser income ou expense")
		return
	}
	color := strings.TrimSpace(req.Color)
	if color == "" {
		color = "#64748b"
	} else if !hexColorRe.MatchString(color) {
		writeError(w, http.StatusBadRequest, codeValidation, "cor inválida; use #rrggbb")
		return
	}
	icon := strings.TrimSpace(req.Icon)
	if icon == "" {
		icon = "circle"
	} else if !validNameLen(icon, 1, 40) {
		writeError(w, http.StatusBadRequest, codeValidation, "ícone inválido")
		return
	}
	c, err := store.CreateCategory(r.Context(), s.pool, *ac.HouseholdID, name, req.Kind, color, icon)
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			writeError(w, http.StatusConflict, codeConflict, "já existe uma categoria com esse nome")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, categoryToJSON(c))
}

func (s *Server) handleUpdateCategory(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "categoria não encontrada")
		return
	}
	var req struct {
		Name     *string `json:"name"`
		Color    *string `json:"color"`
		Icon     *string `json:"icon"`
		Archived *bool   `json:"archived"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	up := store.CategoryUpdate{Archived: req.Archived}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if !validNameLen(name, 1, 40) {
			writeError(w, http.StatusBadRequest, codeValidation, "nome da categoria deve ter entre 1 e 40 caracteres")
			return
		}
		up.Name = &name
	}
	if req.Color != nil {
		color := strings.TrimSpace(*req.Color)
		if !hexColorRe.MatchString(color) {
			writeError(w, http.StatusBadRequest, codeValidation, "cor inválida; use #rrggbb")
			return
		}
		up.Color = &color
	}
	if req.Icon != nil {
		icon := strings.TrimSpace(*req.Icon)
		if !validNameLen(icon, 1, 40) {
			writeError(w, http.StatusBadRequest, codeValidation, "ícone inválido")
			return
		}
		up.Icon = &icon
	}
	c, err := store.UpdateCategory(r.Context(), s.pool, *ac.HouseholdID, id, up)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "categoria não encontrada")
		case errors.Is(err, store.ErrDuplicate):
			writeError(w, http.StatusConflict, codeConflict, "já existe uma categoria com esse nome")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, categoryToJSON(c))
}

func (s *Server) handleDeleteCategory(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "categoria não encontrada")
		return
	}
	if err := store.DeleteCategory(r.Context(), s.pool, *ac.HouseholdID, id); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "categoria não encontrada")
		case errors.Is(err, store.ErrInUse):
			writeError(w, http.StatusConflict, codeConflict, "categoria em uso; arquive em vez de excluir")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
