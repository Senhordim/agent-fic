package httpapi

import (
	"net/http"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/intel"
)

func (s *Server) handleHealthScore(w http.ResponseWriter, r *http.Request, ac authCtx) {
	now := s.now()
	res, err := intel.HealthScore(r.Context(), s.pool, *ac.HouseholdID, finance.Today(now), now)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
