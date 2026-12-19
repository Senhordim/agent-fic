package httpapi

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/ofx"
	"agentfic/api/internal/store"
)

const maxOFXFileSize = 2 << 20

func ofxDeleteBlockReason(cardPaymentID, futureIncomeID, debtID, transferGroupID *uuid.UUID) string {
	switch {
	case cardPaymentID != nil:
		return "Vinculado a pagamento de fatura"
	case futureIncomeID != nil:
		return "Vinculado a entrada futura"
	case debtID != nil:
		return "Vinculado a dívida"
	case transferGroupID != nil:
		return "Faz parte de transferência entre contas"
	}
	return ""
}

func defaultOFXCategory(categories []store.Category, kind string) uuid.UUID {
	wantName := "Outros"
	if kind == "income" {
		wantName = "Outros ganhos"
	}
	for _, c := range categories {
		if c.Kind == kind && c.Name == wantName {
			return c.ID
		}
	}
	for _, c := range categories {
		if c.Kind == kind {
			return c.ID
		}
	}
	return uuid.Nil
}

func ofxPreviewSuggestion(
	history map[string]map[string]map[uuid.UUID]int,
	cats map[uuid.UUID]store.Category,
	kind, description string,
	fallback uuid.UUID,
) (uuid.UUID, string) {
	byDesc := history[kind][ofx.NormalizeDescription(description)]
	var best uuid.UUID
	bestCount := 0
	for cid, count := range byDesc {
		c, ok := cats[cid]
		if !ok || c.Kind != kind {
			continue
		}
		if count > bestCount || (count == bestCount && (best == uuid.Nil || cid.String() < best.String())) {
			best = cid
			bestCount = count
		}
	}
	if best != uuid.Nil {
		return best, "history"
	}
	if fallback != uuid.Nil {
		return fallback, "default"
	}
	return uuid.Nil, "default"
}

func (s *Server) handleOFXPreview(w http.ResponseWriter, r *http.Request, ac authCtx) {
	r.Body = http.MaxBytesReader(w, r.Body, maxOFXFileSize+256*1024)
	if err := r.ParseMultipartForm(maxOFXFileSize + 256*1024); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) || strings.Contains(err.Error(), "request body too large") {
			writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "arquivo OFX muito grande (máximo 2 MiB)")
			return
		}
		writeError(w, http.StatusBadRequest, codeValidation, "envio inválido")
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}

	accountID, err := uuid.Parse(strings.TrimSpace(r.FormValue("bank_account_id")))
	if err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, "conta bancária inválida")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, "arquivo OFX é obrigatório")
		return
	}
	defer func() { _ = file.Close() }()
	if header.Size > maxOFXFileSize {
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "arquivo OFX muito grande (máximo 2 MiB)")
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, maxOFXFileSize+1))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if len(data) > maxOFXFileSize {
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "arquivo OFX muito grande (máximo 2 MiB)")
		return
	}

	account, err := store.GetBankAccount(r.Context(), s.pool, *ac.HouseholdID, accountID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusBadRequest, codeValidation, "conta bancária inválida ou arquivada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	if account.ArchivedAt != nil {
		writeError(w, http.StatusBadRequest, codeValidation, "conta bancária inválida ou arquivada")
		return
	}

	stmt, err := ofx.Parse(data)
	if err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, err.Error())
		return
	}

	existing, err := store.ListExistingForReconciliation(r.Context(), s.pool, *ac.HouseholdID, accountID, stmt.PeriodStart, stmt.PeriodEnd)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	matchInput := make([]ofx.ExistingTxn, 0, len(existing))
	for _, e := range existing {
		matchInput = append(matchInput, ofx.ExistingTxn{
			ID: e.ID, OccurredOn: e.OccurredOn, AmountCents: e.AmountCents,
			Kind: e.Kind, Description: e.Description, ImportFitID: e.ImportFitID, Ignored: e.Ignored,
		})
	}
	outcome := ofx.Match(stmt.Entries, matchInput)

	categories, err := store.ListCategories(r.Context(), s.pool, *ac.HouseholdID, "", false)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	catByID := make(map[uuid.UUID]store.Category, len(categories))
	for _, c := range categories {
		catByID[c.ID] = c
	}
	historyRows, err := store.ListCategoryHistory(r.Context(), s.pool, *ac.HouseholdID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	rules, err := store.ListCategoryRules(r.Context(), s.pool, *ac.HouseholdID, "")
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	ruleByKey := make(map[string]uuid.UUID, len(rules))
	for _, rule := range rules {
		c, ok := catByID[rule.CategoryID]
		if !ok || c.Kind != rule.Kind || c.ArchivedAt != nil {
			continue
		}
		ruleByKey[rule.Kind+"|"+rule.MatchKey] = rule.CategoryID
	}
	history := make(map[string]map[string]map[uuid.UUID]int)
	for _, h := range historyRows {
		byDesc := history[h.Kind]
		if byDesc == nil {
			byDesc = make(map[string]map[uuid.UUID]int)
			history[h.Kind] = byDesc
		}
		key := ofx.NormalizeDescription(h.Description)
		byIDs := byDesc[key]
		if byIDs == nil {
			byIDs = make(map[uuid.UUID]int)
			byDesc[key] = byIDs
		}
		byIDs[h.CategoryID]++
	}

	entriesOut := make([]map[string]any, 0, len(stmt.Entries))
	newCount, matchedCount, alreadyCount := 0, 0, 0
	for i, e := range stmt.Entries {
		status := outcome.Statuses[i]
		switch status {
		case ofx.StatusNew:
			newCount++
		case ofx.StatusMatchedExisting:
			matchedCount++
		case ofx.StatusAlreadyImported:
			alreadyCount++
		}
		var matchedTxn any
		if id, ok := outcome.MatchedTxnID[i]; ok {
			matchedTxn = id.String()
		}
		fallback := defaultOFXCategory(categories, e.Kind)
		var suggested uuid.UUID
		var source string
		if ruleCat, ok := ruleByKey[e.Kind+"|"+finance.CounterpartyKey(e.Description)]; ok {
			suggested, source = ruleCat, "rule"
		} else {
			suggested, source = ofxPreviewSuggestion(history, catByID, e.Kind, e.Description, fallback)
		}
		var suggestedJSON any
		if suggested != uuid.Nil {
			suggestedJSON = suggested.String()
		}
		displayTitle, displaySubtitle := finance.DisplayBankDescription(e.Description)
		entriesOut = append(entriesOut, map[string]any{
			"display_title": displayTitle, "display_subtitle": displaySubtitle,
			"index": i, "fitid": e.FitID, "trntype": e.TRNType,
			"occurred_on": finance.FormatDate(e.OccurredOn), "amount_cents": e.AmountCents,
			"kind": e.Kind, "description": e.Description, "memo": e.Memo, "name": e.Name,
			"status": status, "matched_transaction_id": matchedTxn,
			"suggested_category_id": suggestedJSON, "suggestion_source": source,
		})
	}

	unmatchedOut := make([]map[string]any, 0)
	for _, e := range existing {
		if e.Ignored || outcome.MatchedExisting[e.ID] {
			continue
		}
		var catJSON any
		if e.CategoryID != nil {
			if c, ok := catByID[*e.CategoryID]; ok {
				catJSON = categoryToJSON(c)
			}
		}
		reason := ofxDeleteBlockReason(e.CardPaymentID, e.FutureIncomeID, e.DebtID, e.TransferGroupID)
		var reasonJSON any
		if reason != "" {
			reasonJSON = reason
		}
		unmatchedOut = append(unmatchedOut, map[string]any{
			"id": e.ID.String(), "occurred_on": finance.FormatDate(e.OccurredOn),
			"kind": e.Kind, "amount_cents": e.AmountCents, "description": e.Description,
			"category": catJSON, "can_delete": reason == "", "delete_block_reason": reasonJSON,
		})
	}

	fileName := filepath.Base(strings.TrimSpace(header.Filename))
	if fileName == "." || fileName == "" {
		fileName = "extrato.ofx"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"file": map[string]any{
			"name": fileName, "bank_id": stmt.BankID, "account_id": stmt.AccountID,
			"account_type": stmt.AccountType,
			"period_start": finance.FormatDate(stmt.PeriodStart),
			"period_end":   finance.FormatDate(stmt.PeriodEnd),
		},
		"summary": map[string]any{
			"total": len(stmt.Entries), "new": newCount,
			"matched_existing": matchedCount, "already_imported": alreadyCount,
			"unmatched_existing": len(unmatchedOut), "ignored_zero": stmt.IgnoredZero,
		},
		"entries":            entriesOut,
		"unmatched_existing": unmatchedOut,
	})
}

type ofxImportEntryRequest struct {
	FitID       string    `json:"fitid"`
	OccurredOn  string    `json:"occurred_on"`
	Kind        string    `json:"kind"`
	AmountCents int64     `json:"amount_cents"`
	Description string    `json:"description"`
	CategoryID  uuid.UUID `json:"category_id"`
}

type ofxMatchedExistingRequest struct {
	FitID         string    `json:"fitid"`
	TransactionID uuid.UUID `json:"transaction_id"`
}

type ofxExistingDecisionRequest struct {
	TransactionID uuid.UUID `json:"transaction_id"`
	Action        string    `json:"action"`
}

type ofxImportRequest struct {
	BankAccountID     uuid.UUID                    `json:"bank_account_id"`
	FileName          string                       `json:"file_name"`
	PeriodStart       string                       `json:"period_start"`
	PeriodEnd         string                       `json:"period_end"`
	Entries           []ofxImportEntryRequest      `json:"entries"`
	MatchedExisting   []ofxMatchedExistingRequest  `json:"matched_existing"`
	ExistingDecisions []ofxExistingDecisionRequest `json:"existing_decisions"`
}

func (s *Server) handleOFXImport(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req ofxImportRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.BankAccountID == uuid.Nil {
		writeError(w, http.StatusBadRequest, codeValidation, "conta bancária inválida")
		return
	}
	if req.PeriodStart != "" || req.PeriodEnd != "" {
		from, err1 := finance.ParseDate(req.PeriodStart)
		to, err2 := finance.ParseDate(req.PeriodEnd)
		if err1 != nil || err2 != nil || from.After(to) {
			writeError(w, http.StatusBadRequest, codeValidation, "período inválido")
			return
		}
	}

	entries := make([]store.OFXImportEntry, 0, len(req.Entries))
	for i, e := range req.Entries {
		date, err := finance.ParseDate(strings.TrimSpace(e.OccurredOn))
		if err != nil {
			writeError(w, http.StatusBadRequest, codeValidation, "data inválida em entries["+strconv.Itoa(i)+"]")
			return
		}
		entries = append(entries, store.OFXImportEntry{
			FitID: e.FitID, OccurredOn: date, Kind: e.Kind,
			AmountCents: e.AmountCents, Description: e.Description, CategoryID: e.CategoryID,
		})
	}
	matched := make([]store.OFXMatchedExisting, 0, len(req.MatchedExisting))
	for _, m := range req.MatchedExisting {
		matched = append(matched, store.OFXMatchedExisting{FitID: m.FitID, TransactionID: m.TransactionID})
	}
	decisions := make([]store.OFXExistingDecision, 0, len(req.ExistingDecisions))
	for _, d := range req.ExistingDecisions {
		decisions = append(decisions, store.OFXExistingDecision{TransactionID: d.TransactionID, Action: d.Action})
	}

	res, err := store.ApplyOFXImport(r.Context(), s.pool, *ac.HouseholdID, ac.UserID, store.OFXImportRequest{
		BankAccountID: req.BankAccountID, Entries: entries,
		MatchedExisting: matched, ExistingDecisions: decisions,
	}, s.now())
	if err != nil {
		var ve store.ValidationError
		if errors.As(err, &ve) {
			writeError(w, http.StatusBadRequest, codeValidation, ve.Message)
			return
		}
		var le store.TransactionLinkedError
		if errors.As(err, &le) {
			writeError(w, http.StatusConflict, "transaction_linked", le.Message)
			return
		}
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleOFXLastImport(w http.ResponseWriter, r *http.Request, ac authCtx) {
	last, err := store.LastOFXImportAt(r.Context(), s.pool, *ac.HouseholdID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	var lastJSON any
	if last != nil {
		lastJSON = last.UTC().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, map[string]any{"last_imported_at": lastJSON})
}
