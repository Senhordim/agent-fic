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

// ReverseCardPayment remove o pagamento da fatura e o lançamento vinculado.
func ReverseCardPayment(ctx context.Context, pool *pgxpool.Pool, householdID, paymentID uuid.UUID) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var txID uuid.UUID
	err = tx.QueryRow(ctx,
		`SELECT t.id FROM card_payments p JOIN transactions t ON t.card_payment_id = p.id
		  WHERE p.household_id = $1 AND p.id = $2 FOR UPDATE OF p`,
		householdID, paymentID).Scan(&txID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM transactions WHERE household_id = $1 AND id = $2`, householdID, txID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM card_payments WHERE household_id = $1 AND id = $2`, householdID, paymentID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ReverseDebtPayment remove o lançamento de pagamento e restaura saldo, status e parcelas.
func ReverseDebtPayment(ctx context.Context, pool *pgxpool.Pool, householdID, debtID, txID uuid.UUID) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var amount int64
	err = tx.QueryRow(ctx,
		`SELECT amount_cents FROM transactions
		  WHERE household_id = $1 AND id = $2 AND debt_id = $3 FOR UPDATE`,
		householdID, txID, debtID).Scan(&amount)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	var status string
	var balance int64
	err = tx.QueryRow(ctx,
		`SELECT status, outstanding_balance_cents FROM debts
		  WHERE household_id = $1 AND id = $2 FOR UPDATE`, householdID, debtID).Scan(&status, &balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM transactions WHERE household_id = $1 AND id = $2`, householdID, txID); err != nil {
		return err
	}
	newBalance := balance + amount
	if _, err := tx.Exec(ctx,
		`UPDATE debts SET outstanding_balance_cents = $3, status = 'active',
		        installments_remaining = CASE
		          WHEN installments_remaining IS NULL THEN NULL
		          ELSE installments_remaining + 1
		        END,
		        updated_at = now()
		  WHERE household_id = $1 AND id = $2`, householdID, debtID, newBalance); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ReverseFutureIncomeReceive remove o recebimento e restaura status/expected_on.
func ReverseFutureIncomeReceive(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var recurrence string
	var expectedOn time.Time
	var receivedTx *uuid.UUID
	err = tx.QueryRow(ctx,
		`SELECT recurrence, expected_on, received_transaction_id FROM future_incomes
		  WHERE household_id = $1 AND id = $2 FOR UPDATE`, householdID, id).Scan(&recurrence, &expectedOn, &receivedTx)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if receivedTx == nil {
		return ErrConflict
	}
	ct, err := tx.Exec(ctx,
		`DELETE FROM transactions WHERE household_id = $1 AND id = $2 AND future_income_id = $3`,
		householdID, *receivedTx, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrConflict
	}
	if recurrence == "monthly" {
		prev := finance.AddMonthsClamped(expectedOn, -1)
		if _, err := tx.Exec(ctx,
			`UPDATE future_incomes SET expected_on = $3, status = 'expected',
			        received_transaction_id = NULL, updated_at = now()
			  WHERE household_id = $1 AND id = $2`, householdID, id, prev); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx,
			`UPDATE future_incomes SET status = 'expected', received_transaction_id = NULL, updated_at = now()
			  WHERE household_id = $1 AND id = $2`, householdID, id); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
