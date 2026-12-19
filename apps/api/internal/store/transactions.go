package store

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
)

type Transaction struct {
	ID              uuid.UUID
	HouseholdID     uuid.UUID
	Kind            string
	AmountCents     int64
	OccurredOn      time.Time
	Description     string
	CategoryID      *uuid.UUID
	Category        *Category
	BankAccountID   uuid.UUID
	BankAccountName string
	TransferGroupID *uuid.UUID
	CardPaymentID   *uuid.UUID
	FutureIncomeID  *uuid.UUID
	DebtID          *uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type TransactionInput struct {
	Kind          string
	AmountCents   int64
	OccurredOn    time.Time
	Description   string
	CategoryID    uuid.UUID
	BankAccountID uuid.UUID
}

type TransactionUpdate struct {
	AmountCents   *int64
	OccurredOn    *time.Time
	Description   *string
	CategoryID    *uuid.UUID
	BankAccountID *uuid.UUID
}

type TransactionFilter struct {
	From, To      *time.Time
	Kind          string
	CategoryID    *uuid.UUID
	BankAccountID *uuid.UUID
	Search        string
	Limit         int
	Cursor        string
}

type Cursor struct {
	D string `json:"d"`
	C string `json:"c"`
	I string `json:"i"`
}

func EncodeCursor(d, c time.Time, i uuid.UUID) string {
	b, _ := json.Marshal(Cursor{D: finance.FormatDate(d), C: c.UTC().Format(time.RFC3339Nano), I: i.String()})
	return base64.RawURLEncoding.EncodeToString(b)
}

func DecodeCursor(s string) (d time.Time, c time.Time, i uuid.UUID, err error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, time.Time{}, uuid.Nil, ErrBadCursor
	}
	var cur Cursor
	if err := json.Unmarshal(raw, &cur); err != nil {
		return time.Time{}, time.Time{}, uuid.Nil, ErrBadCursor
	}
	if d, err = finance.ParseDate(cur.D); err != nil {
		return time.Time{}, time.Time{}, uuid.Nil, ErrBadCursor
	}
	if c, err = time.Parse(time.RFC3339Nano, cur.C); err != nil {
		return time.Time{}, time.Time{}, uuid.Nil, ErrBadCursor
	}
	if i, err = uuid.Parse(cur.I); err != nil {
		return time.Time{}, time.Time{}, uuid.Nil, ErrBadCursor
	}
	return d, c, i, nil
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

const txSelect = `
SELECT t.id, t.household_id, t.kind, t.amount_cents, t.occurred_on, t.description,
       t.category_id, c.name, c.kind, c.color, c.icon, c.archived_at, c.created_at,
       t.bank_account_id, a.name,
       t.transfer_group_id, t.card_payment_id, t.future_income_id, t.debt_id,
       t.created_at, t.updated_at
  FROM transactions t
  JOIN bank_accounts a ON a.id = t.bank_account_id
  LEFT JOIN categories c ON c.id = t.category_id`

func scanTransaction(row pgx.Row) (Transaction, error) {
	var t Transaction
	var cName, cKind, cColor, cIcon *string
	var cArchived, cCreated *time.Time
	err := row.Scan(&t.ID, &t.HouseholdID, &t.Kind, &t.AmountCents, &t.OccurredOn, &t.Description,
		&t.CategoryID, &cName, &cKind, &cColor, &cIcon, &cArchived, &cCreated,
		&t.BankAccountID, &t.BankAccountName,
		&t.TransferGroupID, &t.CardPaymentID, &t.FutureIncomeID, &t.DebtID,
		&t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return Transaction{}, err
	}
	if t.CategoryID != nil && cName != nil {
		t.Category = &Category{
			ID:          *t.CategoryID,
			HouseholdID: t.HouseholdID,
			Name:        *cName,
			Kind:        *cKind,
			Color:       *cColor,
			Icon:        *cIcon,
			ArchivedAt:  cArchived,
		}
		if cCreated != nil {
			t.Category.CreatedAt = *cCreated
		}
	}
	return t, nil
}

func GetTransaction(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) (Transaction, error) {
	t, err := scanTransaction(pool.QueryRow(ctx, txSelect+" WHERE t.household_id = $1 AND t.id = $2", householdID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	return t, err
}

func ListTransactions(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, f TransactionFilter) ([]Transaction, string, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	where := []string{"t.household_id = $1"}
	args := []any{householdID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.From != nil {
		add("t.occurred_on >= $%d::date", *f.From)
	}
	if f.To != nil {
		add("t.occurred_on <= $%d::date", *f.To)
	}
	if f.Kind != "" {
		add("t.kind = $%d", f.Kind)
	}
	if f.CategoryID != nil {
		add("t.category_id = $%d", *f.CategoryID)
	}
	if f.BankAccountID != nil {
		add("t.bank_account_id = $%d", *f.BankAccountID)
	}
	if f.Search != "" {
		add(`t.description ILIKE $%d ESCAPE '\'`, "%"+escapeLike(f.Search)+"%")
	}
	if f.Cursor != "" {
		d, c, i, err := DecodeCursor(f.Cursor)
		if err != nil {
			return nil, "", err
		}
		args = append(args, d, c, i)
		n := len(args)
		where = append(where, fmt.Sprintf("(t.occurred_on, t.created_at, t.id) < ($%d::date, $%d::timestamptz, $%d::uuid)", n-2, n-1, n))
	}
	q := txSelect + " WHERE " + strings.Join(where, " AND ") +
		fmt.Sprintf(" ORDER BY t.occurred_on DESC, t.created_at DESC, t.id DESC LIMIT %d", limit+1)
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := make([]Transaction, 0, limit+1)
	for rows.Next() {
		t, err := scanTransaction(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, t)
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

func CreateTransaction(ctx context.Context, pool *pgxpool.Pool, householdID, createdBy uuid.UUID, in TransactionInput) (Transaction, error) {
	id := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO transactions (id, household_id, kind, amount_cents, occurred_on, description, category_id, bank_account_id, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		id, householdID, in.Kind, in.AmountCents, in.OccurredOn, in.Description, in.CategoryID, in.BankAccountID, createdBy)
	if err != nil {
		return Transaction{}, err
	}
	return GetTransaction(ctx, pool, householdID, id)
}

func UpdateTransaction(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID, up TransactionUpdate) (Transaction, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Transaction{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var tg, cp, fi, db *uuid.UUID
	err = tx.QueryRow(ctx,
		`SELECT transfer_group_id, card_payment_id, future_income_id, debt_id
		   FROM transactions WHERE household_id = $1 AND id = $2 FOR UPDATE`, householdID, id,
	).Scan(&tg, &cp, &fi, &db)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	if err != nil {
		return Transaction{}, err
	}
	if tg != nil || cp != nil || fi != nil || db != nil {
		return Transaction{}, ErrLinked
	}

	sets := []string{}
	args := []any{householdID, id}
	addSet := func(col string, v any) {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	if up.AmountCents != nil {
		addSet("amount_cents", *up.AmountCents)
	}
	if up.OccurredOn != nil {
		addSet("occurred_on", *up.OccurredOn)
	}
	if up.Description != nil {
		addSet("description", *up.Description)
	}
	if up.CategoryID != nil {
		addSet("category_id", *up.CategoryID)
	}
	if up.BankAccountID != nil {
		addSet("bank_account_id", *up.BankAccountID)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = now()")
		q := "UPDATE transactions SET " + strings.Join(sets, ", ") + " WHERE household_id = $1 AND id = $2"
		if _, err := tx.Exec(ctx, q, args...); err != nil {
			return Transaction{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Transaction{}, err
	}
	return GetTransaction(ctx, pool, householdID, id)
}

func DeleteTransaction(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var tg, cp, fi, db *uuid.UUID
	err = tx.QueryRow(ctx,
		`SELECT transfer_group_id, card_payment_id, future_income_id, debt_id
		   FROM transactions WHERE household_id = $1 AND id = $2 FOR UPDATE`, householdID, id,
	).Scan(&tg, &cp, &fi, &db)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if cp != nil || fi != nil || db != nil {
		return ErrLinked
	}
	if tg != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM transactions WHERE household_id = $1 AND transfer_group_id = $2`, householdID, *tg); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `DELETE FROM transactions WHERE household_id = $1 AND id = $2`, householdID, id); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func CreateTransfer(ctx context.Context, pool *pgxpool.Pool, householdID, createdBy, fromAccountID, toAccountID uuid.UUID, amount int64, occurredOn time.Time, description string) (from, to Transaction, err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Transaction{}, Transaction{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	accountName := func(id uuid.UUID) (string, error) {
		var name string
		err := tx.QueryRow(ctx, `SELECT name FROM bank_accounts WHERE household_id = $1 AND id = $2`, householdID, id).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return name, err
	}
	fromName, err := accountName(fromAccountID)
	if err != nil {
		return Transaction{}, Transaction{}, err
	}
	toName, err := accountName(toAccountID)
	if err != nil {
		return Transaction{}, Transaction{}, err
	}
	fromDesc, toDesc := description, description
	if fromDesc == "" {
		fromDesc = "Transferência para " + toName
		toDesc = "Transferência de " + fromName
	}

	group := uuid.New()
	fromID, toID := uuid.New(), uuid.New()
	insert := `INSERT INTO transactions (id, household_id, kind, amount_cents, occurred_on, description, bank_account_id, transfer_group_id, created_by)
	           VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`
	if _, err := tx.Exec(ctx, insert, fromID, householdID, "expense", amount, occurredOn, fromDesc, fromAccountID, group, createdBy); err != nil {
		return Transaction{}, Transaction{}, err
	}
	if _, err := tx.Exec(ctx, insert, toID, householdID, "income", amount, occurredOn, toDesc, toAccountID, group, createdBy); err != nil {
		return Transaction{}, Transaction{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Transaction{}, Transaction{}, err
	}
	from, err = GetTransaction(ctx, pool, householdID, fromID)
	if err != nil {
		return Transaction{}, Transaction{}, err
	}
	to, err = GetTransaction(ctx, pool, householdID, toID)
	return from, to, err
}
