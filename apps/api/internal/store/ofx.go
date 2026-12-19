package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ValidationError struct{ Message string }

func (e ValidationError) Error() string { return e.Message }

type TransactionLinkedError struct{ Message string }

func (e TransactionLinkedError) Error() string { return e.Message }

type ExistingForReconciliation struct {
	ID              uuid.UUID
	OccurredOn      time.Time
	AmountCents     int64
	Kind            string
	Description     string
	CategoryID      *uuid.UUID
	ImportFitID     *string
	Ignored         bool
	CardPaymentID   *uuid.UUID
	FutureIncomeID  *uuid.UUID
	DebtID          *uuid.UUID
	TransferGroupID *uuid.UUID
}

type CategoryHistoryRow struct {
	Kind        string
	Description string
	CategoryID  uuid.UUID
}

func ListExistingForReconciliation(ctx context.Context, pool *pgxpool.Pool, householdID, bankAccountID uuid.UUID, from, to time.Time) ([]ExistingForReconciliation, error) {
	rows, err := pool.Query(ctx,
		`SELECT id, occurred_on, amount_cents, kind, description, category_id, import_fitid,
		        reconciliation_ignored_at IS NOT NULL, card_payment_id, future_income_id, debt_id, transfer_group_id
		   FROM transactions
		  WHERE household_id = $1 AND bank_account_id = $2
		    AND occurred_on BETWEEN $3::date AND $4::date
		  ORDER BY occurred_on, created_at, id`,
		householdID, bankAccountID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ExistingForReconciliation, 0)
	for rows.Next() {
		var e ExistingForReconciliation
		if err := rows.Scan(&e.ID, &e.OccurredOn, &e.AmountCents, &e.Kind, &e.Description, &e.CategoryID,
			&e.ImportFitID, &e.Ignored, &e.CardPaymentID, &e.FutureIncomeID, &e.DebtID, &e.TransferGroupID); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func ListCategoryHistory(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID) ([]CategoryHistoryRow, error) {
	rows, err := pool.Query(ctx,
		`SELECT kind, description, category_id
		   FROM transactions
		  WHERE household_id = $1 AND category_id IS NOT NULL
		  ORDER BY created_at DESC
		  LIMIT 5000`, householdID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CategoryHistoryRow, 0)
	for rows.Next() {
		var r CategoryHistoryRow
		if err := rows.Scan(&r.Kind, &r.Description, &r.CategoryID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type OFXImportEntry struct {
	FitID       string
	OccurredOn  time.Time
	Kind        string
	AmountCents int64
	Description string
	CategoryID  uuid.UUID
}

type OFXMatchedExisting struct {
	FitID         string
	TransactionID uuid.UUID
}

type OFXExistingDecision struct {
	TransactionID uuid.UUID
	Action        string
}

type OFXImportRequest struct {
	BankAccountID     uuid.UUID
	Entries           []OFXImportEntry
	MatchedExisting   []OFXMatchedExisting
	ExistingDecisions []OFXExistingDecision
}

type OFXImportResult struct {
	Imported        int `json:"imported"`
	AlreadyExisting int `json:"already_existing"`
	Matched         int `json:"matched"`
	Deleted         int `json:"deleted"`
	Ignored         int `json:"ignored"`
	Kept            int `json:"kept"`
}

type categoryInfo struct {
	kind     string
	archived bool
}

func validateOFXEntry(e OFXImportEntry, cats map[uuid.UUID]categoryInfo) (OFXImportEntry, error) {
	e.FitID = strings.TrimSpace(e.FitID)
	if e.FitID == "" || utf8.RuneCountInString(e.FitID) > 200 {
		return e, ValidationError{Message: "FITID inválido"}
	}
	e.Description = strings.TrimSpace(e.Description)
	if n := utf8.RuneCountInString(e.Description); n < 1 || n > 120 {
		return e, ValidationError{Message: "descrição deve ter entre 1 e 120 caracteres"}
	}
	if e.AmountCents <= 0 {
		return e, ValidationError{Message: "valor deve ser maior que zero"}
	}
	if e.Kind != "income" && e.Kind != "expense" {
		return e, ValidationError{Message: "tipo deve ser income ou expense"}
	}
	if e.OccurredOn.IsZero() {
		return e, ValidationError{Message: "data inválida"}
	}
	if e.CategoryID == uuid.Nil {
		return e, ValidationError{Message: "categoria é obrigatória"}
	}
	cat, ok := cats[e.CategoryID]
	if !ok {
		return e, ValidationError{Message: "categoria inválida"}
	}
	if cat.archived {
		return e, ValidationError{Message: "categoria arquivada"}
	}
	if cat.kind != e.Kind {
		return e, ValidationError{Message: "categoria incompatível com o tipo do lançamento"}
	}
	return e, nil
}

func deleteBlockReason(cardPaymentID, futureIncomeID, debtID, transferGroupID *uuid.UUID) string {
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

func ApplyOFXImport(ctx context.Context, pool *pgxpool.Pool, householdID, userID uuid.UUID, req OFXImportRequest, now time.Time) (OFXImportResult, error) {
	var result OFXImportResult
	tx, err := pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var archived *time.Time
	err = tx.QueryRow(ctx,
		`SELECT archived_at FROM bank_accounts WHERE household_id = $1 AND id = $2`,
		householdID, req.BankAccountID).Scan(&archived)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, ValidationError{Message: "conta bancária inválida ou arquivada"}
	}
	if err != nil {
		return result, err
	}
	if archived != nil {
		return result, ValidationError{Message: "conta bancária inválida ou arquivada"}
	}

	catRows, err := tx.Query(ctx, `SELECT id, kind, archived_at FROM categories WHERE household_id = $1`, householdID)
	if err != nil {
		return result, err
	}
	cats := make(map[uuid.UUID]categoryInfo)
	for catRows.Next() {
		var id uuid.UUID
		var kind string
		var arch *time.Time
		if err := catRows.Scan(&id, &kind, &arch); err != nil {
			catRows.Close()
			return result, err
		}
		cats[id] = categoryInfo{kind: kind, archived: arch != nil}
	}
	if err := catRows.Err(); err != nil {
		catRows.Close()
		return result, err
	}
	catRows.Close()

	normalized := make([]OFXImportEntry, 0, len(req.Entries))
	seenFitIDs := make(map[string]bool)
	for _, e := range req.Entries {
		ne, err := validateOFXEntry(e, cats)
		if err != nil {
			return result, err
		}
		if seenFitIDs[ne.FitID] {
			return result, ValidationError{Message: "FITID duplicado no pedido de importação"}
		}
		seenFitIDs[ne.FitID] = true
		normalized = append(normalized, ne)
	}

	existingFitIDs := make(map[string]bool)
	fitRows, err := tx.Query(ctx,
		`SELECT import_fitid FROM transactions WHERE bank_account_id = $1 AND import_fitid IS NOT NULL`,
		req.BankAccountID)
	if err != nil {
		return result, err
	}
	for fitRows.Next() {
		var fitid string
		if err := fitRows.Scan(&fitid); err != nil {
			fitRows.Close()
			return result, err
		}
		existingFitIDs[fitid] = true
	}
	if err := fitRows.Err(); err != nil {
		fitRows.Close()
		return result, err
	}
	fitRows.Close()

	for _, m := range req.MatchedExisting {
		fitid := strings.TrimSpace(m.FitID)
		if fitid == "" || utf8.RuneCountInString(fitid) > 200 {
			return result, ValidationError{Message: "FITID inválido em matched_existing"}
		}
		if m.TransactionID == uuid.Nil || existingFitIDs[fitid] {
			continue
		}
		ct, err := tx.Exec(ctx,
			`UPDATE transactions SET import_fitid = $4, updated_at = $5
			  WHERE household_id = $1 AND bank_account_id = $2 AND id = $3 AND import_fitid IS NULL`,
			householdID, req.BankAccountID, m.TransactionID, fitid, now.UTC())
		if err != nil {
			return result, err
		}
		if ct.RowsAffected() > 0 {
			result.Matched++
			existingFitIDs[fitid] = true
		}
	}

	for _, d := range req.ExistingDecisions {
		if d.TransactionID == uuid.Nil {
			return result, ValidationError{Message: "lançamento inválido para conciliação"}
		}
		if d.Action != "keep" && d.Action != "delete" && d.Action != "ignore" {
			return result, ValidationError{Message: "ação de conciliação inválida"}
		}
		var cardPaymentID, futureIncomeID, debtID, transferGroupID *uuid.UUID
		err := tx.QueryRow(ctx,
			`SELECT card_payment_id, future_income_id, debt_id, transfer_group_id
			   FROM transactions
			  WHERE household_id = $1 AND bank_account_id = $2 AND id = $3
			  FOR UPDATE`, householdID, req.BankAccountID, d.TransactionID).
			Scan(&cardPaymentID, &futureIncomeID, &debtID, &transferGroupID)
		if errors.Is(err, pgx.ErrNoRows) {
			return result, ValidationError{Message: "lançamento não encontrado para conciliação"}
		}
		if err != nil {
			return result, err
		}
		switch d.Action {
		case "keep":
			result.Kept++
		case "ignore":
			if _, err := tx.Exec(ctx,
				`UPDATE transactions
				    SET reconciliation_ignored_at = COALESCE(reconciliation_ignored_at, $2), updated_at = $2
				  WHERE household_id = $1 AND id = $3`, householdID, now.UTC(), d.TransactionID); err != nil {
				return result, err
			}
			result.Ignored++
		case "delete":
			if reason := deleteBlockReason(cardPaymentID, futureIncomeID, debtID, transferGroupID); reason != "" {
				return result, TransactionLinkedError{Message: reason}
			}
			if _, err := tx.Exec(ctx,
				`DELETE FROM transactions WHERE household_id = $1 AND id = $2`, householdID, d.TransactionID); err != nil {
				return result, err
			}
			result.Deleted++
		}
	}

	for _, e := range normalized {
		if existingFitIDs[e.FitID] {
			result.AlreadyExisting++
			continue
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO transactions
			   (id, household_id, kind, amount_cents, occurred_on, description, category_id,
			    bank_account_id, import_fitid, created_by, created_at, updated_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11)`,
			uuid.New(), householdID, e.Kind, e.AmountCents, e.OccurredOn, e.Description,
			e.CategoryID, req.BankAccountID, e.FitID, userID, now.UTC()); err != nil {
			return result, fmt.Errorf("inserir lançamento importado: %w", err)
		}
		existingFitIDs[e.FitID] = true
		result.Imported++
	}

	if err := tx.Commit(ctx); err != nil {
		return OFXImportResult{}, err
	}
	return result, nil
}

// LastOFXImportAt devolve a data/hora do último lançamento importado de extrato
// (transactions com import_fitid), ou nil quando nunca houve importação.
func LastOFXImportAt(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID) (*time.Time, error) {
	var t *time.Time
	if err := pool.QueryRow(ctx,
		`SELECT max(created_at) FROM transactions
		  WHERE household_id = $1 AND import_fitid IS NOT NULL`, householdID).Scan(&t); err != nil {
		return nil, err
	}
	return t, nil
}
