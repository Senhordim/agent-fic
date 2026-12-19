package httpapi

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"agentfic/api/internal/store"
)

func (s *Server) handleReverseCardPayment(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "pagamento não encontrado")
		return
	}
	if err := store.ReverseCardPayment(r.Context(), s.pool, *ac.HouseholdID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "pagamento não encontrado")
			return
		}
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleReverseDebtPayment(w http.ResponseWriter, r *http.Request, ac authCtx) {
	debtID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "dívida não encontrada")
		return
	}
	txID, err := uuid.Parse(r.PathValue("paymentId"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "pagamento não encontrado")
		return
	}
	if err := store.ReverseDebtPayment(r.Context(), s.pool, *ac.HouseholdID, debtID, txID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "pagamento não encontrado")
			return
		}
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleReverseFutureIncomeReceive(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "entrada não encontrada")
		return
	}
	if err := store.ReverseFutureIncomeReceive(r.Context(), s.pool, *ac.HouseholdID, id); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, codeNotFound, "entrada não encontrada")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, codeConflict, "entrada não está recebida")
		default:
			s.internalError(w, r, err)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
