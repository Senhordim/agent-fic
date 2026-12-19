package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
)

type FutureIncome struct {
	ID                    uuid.UUID
	HouseholdID           uuid.UUID
	Description           string
	AmountCents           int64
	ExpectedOn            time.Time
	CategoryID            uuid.UUID
	Category              Category
	Recurrence            string
	Status                string
	ReceivedTransactionID *uuid.UUID
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type FutureIncomeInput struct {
	Description string
	AmountCents int64
	ExpectedOn  time.Time
	CategoryID  uuid.UUID
	Recurrence  string
}

type FutureIncomeUpdate struct {
	Description *string
	AmountCents *int64
	ExpectedOn  *time.Time
	CategoryID  *uuid.UUID
	Recurrence  *string
}

const futureIncomeSelect = `
SELECT f.id, f.household_id, f.description, f.amount_cents, f.expected_on, f.category_id,
       c.name, c.kind, c.color, c.icon, c.archived_at, c.created_at,
       f.recurrence, f.status, f.received_transaction_id, f.created_at, f.updated_at
  FROM future_incomes f
  JOIN categories c ON c.id = f.category_id`

func scanFutureIncome(row pgx.Row) (FutureIncome, error) {
	var f FutureIncome
	var c Category
	err := row.Scan(&f.ID, &f.HouseholdID, &f.Description, &f.AmountCents, &f.ExpectedOn, &f.CategoryID,
		&c.Name, &c.Kind, &c.Color, &c.Icon, &c.ArchivedAt, &c.CreatedAt,
		&f.Recurrence, &f.Status, &f.ReceivedTransactionID, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return FutureIncome{}, err
	}
	c.ID = f.CategoryID
	c.HouseholdID = f.HouseholdID
	f.Category = c
	return f, nil
}

func GetFutureIncome(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) (FutureIncome, error) {
	f, err := scanFutureIncome(pool.QueryRow(ctx, futureIncomeSelect+" WHERE f.household_id = $1 AND f.id = $2", householdID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return FutureIncome{}, ErrNotFound
	}
	return f, err
}

func ListFutureIncomes(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, status string) ([]FutureIncome, error) {
	q := futureIncomeSelect + " WHERE f.household_id = $1"
	args := []any{householdID}
	if status != "" {
		q += " AND f.status = $2"
		args = append(args, status)
	}
	q += " ORDER BY f.expected_on ASC, f.created_at ASC"
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]FutureIncome, 0)
	for rows.Next() {
		f, err := scanFutureIncome(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func CreateFutureIncome(ctx context.Context, pool *pgxpool.Pool, householdID, createdBy uuid.UUID, in FutureIncomeInput) (FutureIncome, error) {
	id := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO future_incomes (id, household_id, description, amount_cents, expected_on, category_id, recurrence, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		id, householdID, in.Description, in.AmountCents, in.ExpectedOn, in.CategoryID, in.Recurrence, createdBy)
	if err != nil {
		return FutureIncome{}, err
	}
	return GetFutureIncome(ctx, pool, householdID, id)
}

func UpdateFutureIncome(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID, up FutureIncomeUpdate) (FutureIncome, error) {
	f, err := GetFutureIncome(ctx, pool, householdID, id)
	if err != nil {
		return FutureIncome{}, err
	}
	if f.Status != "expected" {
		return FutureIncome{}, ErrConflict
	}
	if up.Description != nil {
		f.Description = *up.Description
	}
	if up.AmountCents != nil {
		f.AmountCents = *up.AmountCents
	}
	if up.ExpectedOn != nil {
		f.ExpectedOn = *up.ExpectedOn
	}
	if up.CategoryID != nil {
		f.CategoryID = *up.CategoryID
	}
	if up.Recurrence != nil {
		f.Recurrence = *up.Recurrence
	}
	_, err = pool.Exec(ctx,
		`UPDATE future_incomes
		    SET description = $3, amount_cents = $4, expected_on = $5, category_id = $6,
		        recurrence = $7, updated_at = now()
		  WHERE household_id = $1 AND id = $2 AND status = 'expected'`,
		householdID, id, f.Description, f.AmountCents, f.ExpectedOn, f.CategoryID, f.Recurrence)
	if err != nil {
		return FutureIncome{}, err
	}
	return GetFutureIncome(ctx, pool, householdID, id)
}

func DeleteFutureIncome(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) error {
	ct, err := pool.Exec(ctx,
		`DELETE FROM future_incomes WHERE household_id = $1 AND id = $2 AND status <> 'received'`, householdID, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM future_incomes WHERE household_id = $1 AND id = $2)`, householdID, id).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrConflict
		}
		return ErrNotFound
	}
	return nil
}

func ReceiveFutureIncome(ctx context.Context, pool *pgxpool.Pool, householdID, createdBy, id, bankAccountID uuid.UUID, occurredOn time.Time, amountCents *int64) (FutureIncome, Transaction, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return FutureIncome{}, Transaction{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var description, recurrence, status string
	var expectedAmount int64
	var expectedOn time.Time
	var categoryID uuid.UUID
	err = tx.QueryRow(ctx,
		`SELECT description, amount_cents, expected_on, category_id, recurrence, status
		   FROM future_incomes WHERE household_id = $1 AND id = $2 FOR UPDATE`, householdID, id,
	).Scan(&description, &expectedAmount, &expectedOn, &categoryID, &recurrence, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return FutureIncome{}, Transaction{}, ErrNotFound
	}
	if err != nil {
		return FutureIncome{}, Transaction{}, err
	}
	if status != "expected" {
		return FutureIncome{}, Transaction{}, ErrConflict
	}
	amount := expectedAmount
	if amountCents != nil {
		amount = *amountCents
	}
	if amount <= 0 {
		return FutureIncome{}, Transaction{}, ErrInvalidAmount
	}

	txID := uuid.New()
	if _, err := tx.Exec(ctx,
		`INSERT INTO transactions (id, household_id, kind, amount_cents, occurred_on, description, category_id, bank_account_id, future_income_id, created_by)
		 VALUES ($1,$2,'income',$3,$4,$5,$6,$7,$8,$9)`,
		txID, householdID, amount, occurredOn, description, categoryID, bankAccountID, id, createdBy,
	); err != nil {
		return FutureIncome{}, Transaction{}, err
	}
	if recurrence == "monthly" {
		after := occurredOn
		if after.Before(expectedOn) {
			after = expectedOn
		}
		next := finance.NextMonthlyAfter(expectedOn, after)
		if _, err := tx.Exec(ctx,
			`UPDATE future_incomes SET expected_on = $3, received_transaction_id = $4, updated_at = now()
			  WHERE household_id = $1 AND id = $2`, householdID, id, next, txID); err != nil {
			return FutureIncome{}, Transaction{}, err
		}
	} else {
		if _, err := tx.Exec(ctx,
			`UPDATE future_incomes SET status = 'received', received_transaction_id = $3, updated_at = now()
			  WHERE household_id = $1 AND id = $2`, householdID, id, txID); err != nil {
			return FutureIncome{}, Transaction{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return FutureIncome{}, Transaction{}, err
	}
	f, err := GetFutureIncome(ctx, pool, householdID, id)
	if err != nil {
		return FutureIncome{}, Transaction{}, err
	}
	t, err := GetTransaction(ctx, pool, householdID, txID)
	return f, t, err
}

func CancelFutureIncome(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) (FutureIncome, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return FutureIncome{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM future_incomes WHERE household_id = $1 AND id = $2 FOR UPDATE`, householdID, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return FutureIncome{}, ErrNotFound
	}
	if err != nil {
		return FutureIncome{}, err
	}
	if status != "expected" {
		return FutureIncome{}, ErrConflict
	}
	if _, err := tx.Exec(ctx, `UPDATE future_incomes SET status = 'cancelled', updated_at = now() WHERE household_id = $1 AND id = $2`, householdID, id); err != nil {
		return FutureIncome{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return FutureIncome{}, err
	}
	return GetFutureIncome(ctx, pool, householdID, id)
}
