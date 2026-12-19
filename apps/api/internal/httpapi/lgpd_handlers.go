package httpapi

import (
	"errors"
	"net/http"

	"agentfic/api/internal/store"
)

func (s *Server) handleExportHousehold(w http.ResponseWriter, r *http.Request, ac authCtx) {
	exp, err := store.ExportHousehold(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, s.now())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "casa não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, exp)
}

func (s *Server) handleDeleteMe(w http.ResponseWriter, r *http.Request, ac authCtx) {
	if err := store.DeleteUserAccount(r.Context(), s.pool, ac.UserID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, codeUnauthenticated, "sessão inválida ou expirada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleResetHousehold(w http.ResponseWriter, r *http.Request, ac authCtx) {
	if ac.HouseholdID == nil || ac.Role != "owner" {
		writeError(w, http.StatusForbidden, codeForbidden, "apenas o dono da casa pode resetar a casa")
		return
	}
	if err := store.ResetHousehold(r.Context(), s.pool, *ac.HouseholdID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "casa não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
