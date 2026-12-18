package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/auth"
	"agentfic/api/internal/store"
)

func (s *Server) handleCreateHousehold(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	name, ok := validateName(req.Name)
	if !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "nome da casa inválido")
		return
	}
	h, err := store.CreateHouseholdWithOwner(r.Context(), s.pool, ac.UserID, name)
	if err != nil {
		if errors.Is(err, store.ErrAlreadyInHousehold) {
			writeError(w, http.StatusConflict, codeAlreadyInHousehold, "você já pertence a uma casa")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"household": map[string]string{"id": h.ID.String(), "name": h.Name, "role": "owner"},
	})
}

func (s *Server) handleCurrentHousehold(w http.ResponseWriter, r *http.Request, ac authCtx) {
	if ac.HouseholdID == nil {
		writeError(w, http.StatusNotFound, codeNotFound, "você ainda não pertence a uma casa")
		return
	}
	h, role, members, err := store.GetCurrentHousehold(r.Context(), s.pool, ac.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "você ainda não pertence a uma casa")
			return
		}
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]string, 0, len(members))
	for _, m := range members {
		out = append(out, map[string]string{
			"id":        m.UserID.String(),
			"name":      m.Name,
			"email":     m.Email,
			"role":      m.Role,
			"joined_at": m.JoinedAt.UTC().Format(time.RFC3339),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"household": map[string]string{"id": h.ID.String(), "name": h.Name, "role": role},
		"members":   out,
	})
}

func (s *Server) handleCreateInvite(w http.ResponseWriter, r *http.Request, ac authCtx) {
	if ac.HouseholdID == nil || ac.Role != "owner" {
		writeError(w, http.StatusForbidden, codeForbidden, "apenas o dono da casa pode gerar convites")
		return
	}
	code, hash, err := auth.NewInviteCode()
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	expiresAt := s.now().Add(7 * 24 * time.Hour)
	if err := store.CreateInvite(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, hash, expiresAt); err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{
		"code":       code,
		"expires_at": expiresAt.UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleAcceptInvite(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Code string `json:"code"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if auth.NormalizeInviteCode(req.Code) == "" {
		writeError(w, http.StatusBadRequest, codeValidation, "código de convite inválido")
		return
	}
	h, err := store.AcceptInvite(r.Context(), s.pool, ac.UserID, auth.HashInviteCode(req.Code), s.now())
	if err != nil {
		switch {
		case errors.Is(err, store.ErrInviteInvalid):
			writeError(w, http.StatusNotFound, codeInviteInvalid, "código de convite inválido")
		case errors.Is(err, store.ErrInviteExpired):
			writeError(w, http.StatusGone, codeInviteExpired, "convite expirado")
		case errors.Is(err, store.ErrAlreadyInHousehold):
			writeError(w, http.StatusConflict, codeAlreadyInHousehold, "você já pertence a uma casa")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"household": map[string]string{"id": h.ID.String(), "name": h.Name, "role": "member"},
	})
}

func (s *Server) handleRemoveMember(w http.ResponseWriter, r *http.Request, ac authCtx) {
	if ac.HouseholdID == nil || ac.Role != "owner" {
		writeError(w, http.StatusForbidden, codeForbidden, "apenas o dono da casa pode remover membros")
		return
	}
	target, err := uuid.Parse(r.PathValue("userId"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "membro não encontrado")
		return
	}
	if target == ac.UserID {
		writeError(w, http.StatusBadRequest, codeValidation, "o dono não pode remover a si mesmo")
		return
	}
	if err := store.RemoveMember(r.Context(), s.pool, *ac.HouseholdID, target); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "membro não encontrado")
			return
		}
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDeleteHousehold(w http.ResponseWriter, r *http.Request, ac authCtx) {
	if ac.HouseholdID == nil || ac.Role != "owner" {
		writeError(w, http.StatusForbidden, codeForbidden, "apenas o dono da casa pode apagar a casa")
		return
	}
	if err := store.DeleteHousehold(r.Context(), s.pool, *ac.HouseholdID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "casa não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
