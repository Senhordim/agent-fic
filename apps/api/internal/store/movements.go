package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
)

type Movement struct {
	EntryType       string
	ID              uuid.UUID
	Kind            string
	Description     string
	AmountCents     int64
	OccurredOn      time.Time
	Category        *Category
	BankAccountID   *uuid.UUID
	BankAccountName string
	CreditCardID    *uuid.UUID
	CreditCardName  string
	TransferGroupID *uuid.UUID
	CardPaymentID   *uuid.UUID
	FutureIncomeID  *uuid.UUID
	DebtID          *uuid.UUID
	CreatedAt       time.Time
}

type MovementFilter struct {
	From, To      *time.Time
	Kind          string
	CategoryID    *uuid.UUID
	BankAccountID *uuid.UUID
	CreditCardID  *uuid.UUID
	Search        string
	Uncategorized bool
	Limit         int
	Cursor        string
}

const movementUnion = `(
  SELECT 'transaction'::text AS entry_type, t.id, t.kind, t.description, t.amount_cents, t.occurred_on,
         t.category_id, c.name AS cat_name, c.kind AS cat_kind, c.color AS cat_color, c.icon AS cat_icon,
         c.archived_at AS cat_archived_at, c.created_at AS cat_created_at,
         t.bank_account_id, a.name AS bank_account_name,
         NULL::uuid AS credit_card_id, ''::text AS credit_card_name,
         t.transfer_group_id, t.card_payment_id, t.future_income_id, t.debt_id, t.created_at
    FROM transactions t
    JOIN bank_accounts a ON a.id = t.bank_account_id
    LEFT JOIN categories c ON c.id = t.category_id
   WHERE t.household_id = $1
  UNION ALL
  SELECT 'purchase'::text, p.id, 'expense'::text, p.description, p.total_amount_cents, p.purchase_date,
         p.category_id, c.name, c.kind, c.color, c.icon, c.archived_at, c.created_at,
         NULL::uuid, ''::text,
         p.credit_card_id, cc.name,
         NULL::uuid, NULL::uuid, NULL::uuid, NULL::uuid, p.created_at
    FROM purchases p
    JOIN credit_cards cc ON cc.id = p.credit_card_id
    JOIN categories c ON c.id = p.category_id
   WHERE p.household_id = $1
)`

func scanMovement(row pgx.Row, householdID uuid.UUID) (Movement, error) {
	var m Movement
	var catID *uuid.UUID
	var cName, cKind, cColor, cIcon *string
	var cArchived, cCreated *time.Time
	err := row.Scan(&m.EntryType, &m.ID, &m.Kind, &m.Description, &m.AmountCents, &m.OccurredOn,
		&catID, &cName, &cKind, &cColor, &cIcon, &cArchived, &cCreated,
		&m.BankAccountID, &m.BankAccountName, &m.CreditCardID, &m.CreditCardName,
		&m.TransferGroupID, &m.CardPaymentID, &m.FutureIncomeID, &m.DebtID, &m.CreatedAt)
	if err != nil {
		return Movement{}, err
	}
	if catID != nil && cName != nil {
		cat := Category{ID: *catID, HouseholdID: householdID, Name: *cName, Kind: *cKind, Color: *cColor, Icon: *cIcon, ArchivedAt: cArchived}
		if cCreated != nil {
			cat.CreatedAt = *cCreated
		}
		m.Category = &cat
	}
	return m, nil
}

// ListMovements devolve a união ordenada de transactions e purchases (mais recentes primeiro).
func ListMovements(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, f MovementFilter) ([]Movement, string, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	where := []string{"TRUE"}
	args := []any{householdID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.From != nil {
		add("m.occurred_on >= $%d::date", *f.From)
	}
	if f.To != nil {
		add("m.occurred_on <= $%d::date", *f.To)
	}
	if f.Kind != "" {
		add("m.kind = $%d", f.Kind)
	}
	if f.CategoryID != nil {
		add("m.category_id = $%d", *f.CategoryID)
	}
	if f.BankAccountID != nil {
		add("m.bank_account_id = $%d", *f.BankAccountID)
	}
	if f.CreditCardID != nil {
		add("m.credit_card_id = $%d", *f.CreditCardID)
	}
	if f.Search != "" {
		add(`m.description ILIKE $%d ESCAPE '\'`, "%"+escapeLike(f.Search)+"%")
	}
	if f.Uncategorized {
		where = append(where, `m.transfer_group_id IS NULL AND m.card_payment_id IS NULL
		  AND m.future_income_id IS NULL AND m.debt_id IS NULL
		  AND (m.category_id IS NULL OR lower(trim(m.cat_name)) IN ('outros', 'outros ganhos'))
		  AND NOT (translate(lower(m.description), 'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc') ~ '`+finance.InvestmentSQLPattern+`')`)
	}
	if f.Cursor != "" {
		d, c, i, err := DecodeCursor(f.Cursor)
		if err != nil {
			return nil, "", err
		}
		args = append(args, d, c, i)
		n := len(args)
		where = append(where, fmt.Sprintf("(m.occurred_on, m.created_at, m.id) < ($%d::date, $%d::timestamptz, $%d::uuid)", n-2, n-1, n))
	}
	q := "SELECT m.* FROM " + movementUnion + " m WHERE " + strings.Join(where, " AND ") +
		fmt.Sprintf(" ORDER BY m.occurred_on DESC, m.created_at DESC, m.id DESC LIMIT %d", limit+1)
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := make([]Movement, 0, limit+1)
	for rows.Next() {
		m, err := scanMovement(rows, householdID)
		if err != nil {
			return nil, "", err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > limit {
		out = out[:limit]
		last := out[len(out)-1]
		next = EncodeCursor(last.OccurredOn, last.CreatedAt, last.ID)
	}
	return out, next, nil
}

type MovementSummary struct {
	IncomeCents  int64
	ExpenseCents int64
	NetCents     int64
}

// MovementTotals soma receitas e despesas de todos os movimentos que casam com
// o filtro (sem paginação), excluindo transferências e investimentos.
func MovementTotals(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, f MovementFilter) (MovementSummary, error) {
	var out MovementSummary
	where := []string{"TRUE"}
	args := []any{householdID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.From != nil {
		add("m.occurred_on >= $%d::date", *f.From)
	}
	if f.To != nil {
		add("m.occurred_on <= $%d::date", *f.To)
	}
	if f.Kind != "" {
		add("m.kind = $%d", f.Kind)
	}
	if f.CategoryID != nil {
		add("m.category_id = $%d", *f.CategoryID)
	}
	if f.BankAccountID != nil {
		add("m.bank_account_id = $%d", *f.BankAccountID)
	}
	if f.CreditCardID != nil {
		add("m.credit_card_id = $%d", *f.CreditCardID)
	}
	if f.Search != "" {
		add(`m.description ILIKE $%d ESCAPE '\'`, "%"+escapeLike(f.Search)+"%")
	}
	if f.Uncategorized {
		where = append(where, `m.transfer_group_id IS NULL AND m.card_payment_id IS NULL
		  AND m.future_income_id IS NULL AND m.debt_id IS NULL
		  AND (m.category_id IS NULL OR lower(trim(m.cat_name)) IN ('outros', 'outros ganhos'))
		  AND NOT (translate(lower(m.description), 'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc') ~ '`+finance.InvestmentSQLPattern+`')`)
	}
	flow := "m.card_payment_id IS NULL AND " + NonFlowCondition("m")
	q := `SELECT
	  COALESCE(SUM(CASE WHEN m.kind = 'income' AND ` + flow + ` THEN m.amount_cents ELSE 0 END), 0),
	  COALESCE(SUM(CASE WHEN m.kind = 'expense' AND ` + flow + ` THEN m.amount_cents ELSE 0 END), 0)
	  FROM ` + movementUnion + ` m WHERE ` + strings.Join(where, " AND ")
	if err := pool.QueryRow(ctx, q, args...).Scan(&out.IncomeCents, &out.ExpenseCents); err != nil {
		return out, err
	}
	out.NetCents = out.IncomeCents - out.ExpenseCents
	return out, nil
}
