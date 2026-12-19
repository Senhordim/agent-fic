package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

func chatThreadToJSON(t store.ChatThread) map[string]any {
	return map[string]any{
		"id": t.ID.String(), "title": t.Title,
		"created_at": t.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at": t.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *Server) handleListChatThreads(w http.ResponseWriter, r *http.Request, ac authCtx) {
	items, err := store.ListChatThreads(r.Context(), s.pool, *ac.HouseholdID, ac.UserID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, t := range items {
		out = append(out, chatThreadToJSON(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) handleCreateChatThread(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		Title *string `json:"title"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	title := ""
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
		if !validNameLen(title, 0, 80) {
			writeError(w, http.StatusBadRequest, codeValidation, "título deve ter até 80 caracteres")
			return
		}
	}
	t, err := store.CreateChatThread(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, title, s.now())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, chatThreadToJSON(t))
}

func (s *Server) handleGetChatThread(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "conversa não encontrada")
		return
	}
	t, err := store.GetChatThread(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "conversa não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	msgs, err := store.ListChatMessages(r.Context(), s.pool, id)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	outMsgs := make([]map[string]any, 0, len(msgs))
	for _, m := range msgs {
		outMsgs = append(outMsgs, map[string]any{"id": m.MessageID, "role": m.Role, "parts": json.RawMessage(m.Parts)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"thread": chatThreadToJSON(t), "messages": outMsgs})
}

func (s *Server) handleUpdateChatThread(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "conversa não encontrada")
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	title := strings.TrimSpace(req.Title)
	if !validNameLen(title, 1, 80) {
		writeError(w, http.StatusBadRequest, codeValidation, "título deve ter entre 1 e 80 caracteres")
		return
	}
	t, err := store.UpdateChatThreadTitle(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, id, title, s.now())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "conversa não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, chatThreadToJSON(t))
}

func (s *Server) handleDeleteChatThread(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "conversa não encontrada")
		return
	}
	if err := store.DeleteChatThread(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "conversa não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handlePutChatMessages(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "conversa não encontrada")
		return
	}
	var req struct {
		Messages []struct {
			ID    string          `json:"id"`
			Role  string          `json:"role"`
			Parts json.RawMessage `json:"parts"`
		} `json:"messages"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	inputs := make([]store.ChatMessageInput, 0, len(req.Messages))
	for _, m := range req.Messages {
		mid := strings.TrimSpace(m.ID)
		if mid == "" || len(mid) > 120 {
			writeError(w, http.StatusBadRequest, codeValidation, "id de mensagem inválido")
			return
		}
		if m.Role != "user" && m.Role != "assistant" {
			writeError(w, http.StatusBadRequest, codeValidation, "role deve ser user ou assistant")
			return
		}
		trimmed := bytes.TrimSpace(m.Parts)
		if len(trimmed) == 0 || trimmed[0] != '[' || !json.Valid(trimmed) {
			writeError(w, http.StatusBadRequest, codeValidation, "parts deve ser um array JSON")
			return
		}
		inputs = append(inputs, store.ChatMessageInput{MessageID: mid, Role: m.Role, Parts: trimmed})
	}
	saved, err := store.PutChatMessages(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, id, inputs, s.now())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "conversa não encontrada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": saved})
}

func (s *Server) handleCreateLLMUsage(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		ThreadID     *uuid.UUID `json:"thread_id"`
		Model        string     `json:"model"`
		InputTokens  int        `json:"input_tokens"`
		OutputTokens int        `json:"output_tokens"`
		CostUSD      float64    `json:"cost_usd"`
		LatencyMs    int        `json:"latency_ms"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	modelName := strings.TrimSpace(req.Model)
	if !validNameLen(modelName, 1, 100) {
		writeError(w, http.StatusBadRequest, codeValidation, "model é obrigatório")
		return
	}
	if req.InputTokens < 0 || req.OutputTokens < 0 || req.CostUSD < 0 || req.LatencyMs < 0 {
		writeError(w, http.StatusBadRequest, codeValidation, "valores não podem ser negativos")
		return
	}
	var threadID *uuid.UUID
	if req.ThreadID != nil {
		if _, err := store.GetChatThread(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, *req.ThreadID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusBadRequest, codeValidation, "thread_id inválido")
				return
			}
			s.internalError(w, r, err)
			return
		}
		threadID = req.ThreadID
	}
	id, err := store.InsertLLMUsage(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, threadID, modelName,
		req.InputTokens, req.OutputTokens, req.CostUSD, req.LatencyMs, s.now())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id.String()})
}

func (s *Server) handleReserveLLMUsage(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		ThreadID *uuid.UUID `json:"thread_id"`
		Model    string     `json:"model"`
		Limit    int        `json:"limit"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	modelName := strings.TrimSpace(req.Model)
	if !validNameLen(modelName, 1, 100) {
		writeError(w, http.StatusBadRequest, codeValidation, "model é obrigatório")
		return
	}
	if req.Limit == 0 {
		req.Limit = 20
	}
	if req.Limit < 1 || req.Limit > 1000 {
		writeError(w, http.StatusBadRequest, codeValidation, "limit deve estar entre 1 e 1000")
		return
	}
	var threadID *uuid.UUID
	if req.ThreadID != nil {
		if _, err := store.GetChatThread(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, *req.ThreadID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusBadRequest, codeValidation, "thread_id inválido")
				return
			}
			s.internalError(w, r, err)
			return
		}
		threadID = req.ThreadID
	}
	now := s.now()
	id, used, allowed, err := store.ReserveLLMUsage(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, threadID, modelName, req.Limit, now.Add(-time.Hour), now)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if !allowed {
		writeError(w, http.StatusTooManyRequests, codeRateLimited, "Limite de mensagens por hora atingido. Tente novamente mais tarde.")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id.String(), "used": used, "limit": req.Limit})
}

func (s *Server) handleUpdateLLMUsage(w http.ResponseWriter, r *http.Request, ac authCtx) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "uso não encontrado")
		return
	}
	var req struct {
		Model        string  `json:"model"`
		InputTokens  int     `json:"input_tokens"`
		OutputTokens int     `json:"output_tokens"`
		CostUSD      float64 `json:"cost_usd"`
		LatencyMs    int     `json:"latency_ms"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	modelName := strings.TrimSpace(req.Model)
	if !validNameLen(modelName, 1, 100) {
		writeError(w, http.StatusBadRequest, codeValidation, "model é obrigatório")
		return
	}
	if req.InputTokens < 0 || req.OutputTokens < 0 || req.CostUSD < 0 || req.LatencyMs < 0 {
		writeError(w, http.StatusBadRequest, codeValidation, "valores não podem ser negativos")
		return
	}
	if err := store.CompleteLLMUsage(r.Context(), s.pool, ac.UserID, id, modelName, req.InputTokens, req.OutputTokens, req.CostUSD, req.LatencyMs); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, codeNotFound, "uso não encontrado")
			return
		}
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleLLMUsageSummary(w http.ResponseWriter, r *http.Request, ac authCtx) {
	today := finance.Today(s.now())
	var first, last time.Time
	month := strings.TrimSpace(r.URL.Query().Get("month"))
	if month == "" {
		first, last = finance.MonthRange(today)
	} else {
		var err error
		first, last, err = finance.ParseMonth(month)
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "mês inválido; use YYYY-MM")
			return
		}
	}
	calls, inTok, outTok, cost, err := store.LLMUsageSummary(r.Context(), s.pool, *ac.HouseholdID, first, last.AddDate(0, 0, 1))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	dayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, finance.Location())
	tCalls, tIn, tOut, tCost, err := store.LLMUsageSummary(r.Context(), s.pool, *ac.HouseholdID, dayStart.UTC(), dayStart.AddDate(0, 0, 1).UTC())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"month": finance.FormatDate(first)[:7], "calls": calls,
		"input_tokens": inTok, "output_tokens": outTok, "cost_usd": cost,
		"today": map[string]any{
			"date": finance.FormatDate(today), "calls": tCalls,
			"input_tokens": tIn, "output_tokens": tOut, "cost_usd": tCost,
		},
	})
}

func (s *Server) handleChatRateLimit(w http.ResponseWriter, r *http.Request, ac authCtx) {
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 1000 {
			writeError(w, http.StatusBadRequest, codeValidation, "limit deve estar entre 1 e 1000")
			return
		}
		limit = n
	}
	used, err := store.CountLLMUsageSince(r.Context(), s.pool, ac.UserID, s.now().Add(-time.Hour))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"allowed": used < limit, "used": used, "limit": limit, "window_minutes": 60,
	})
}
