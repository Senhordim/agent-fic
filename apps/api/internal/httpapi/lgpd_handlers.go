package httpapi

import (
	"errors"
	"net/http"

	"agentfic/api/internal/store"
)

func (s *Server) handleExportHousehold(w http.ResponseWriter, r *http.Request, ac authCtx) {
	exp, err := store.ExportHousehold(r.Context(), s.pool, *ac.HouseholdID, s.now())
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
