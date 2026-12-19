package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Debt struct {
	ID                      uuid.UUID
	HouseholdID             uuid.UUID
	Name                    string
	Creditor                string
	Kind                    string
	OutstandingBalanceCents int64
	InterestRateMonthlyBps  *int
	InstallmentAmountCents  *int64
	InstallmentsRemaining   *int
	DueDay                  *int
	Status                  string
	Notes                   string
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

type DebtInput struct {
	Name                    string
	Creditor                string
	Kind                    string
	OutstandingBalanceCents int64
	InterestRateMonthlyBps  *int
	InstallmentAmountCents  *int64
	InstallmentsRemaining   *int
	DueDay                  *int
	Notes                   string
}

type DebtUpdate struct {
	Name                       *string
	Creditor                   *string
	Kind                       *string
	InterestRateMonthlyBps     *int
	InstallmentAmountCents     *int64
	InstallmentsRemaining      *int
	DueDay                     *int
	Notes                      *string
	ClearInterestRate          bool
	ClearInstallmentAmount     bool
	ClearInstallmentsRemaining bool
	ClearDueDay                bool
}

type DebtBalanceUpdate struct {
	ID                   uuid.UUID
	PreviousBalanceCents int64
	NewBalanceCents      int64
	Note                 string
	CreatedAt            time.Time
}

const debtSelect = `
SELECT id, household_id, name, creditor, kind, outstanding_balance_cents,
       interest_rate_monthly_bps, installment_amount_cents, installments_remaining,
       due_day, status, notes, created_at, updated_at
  FROM debts`

func scanDebt(row pgx.Row) (Debt, error) {
	var d Debt
	err := row.Scan(&d.ID, &d.HouseholdID, &d.Name, &d.Creditor, &d.Kind, &d.OutstandingBalanceCents,
		&d.InterestRateMonthlyBps, &d.InstallmentAmountCents, &d.InstallmentsRemaining,
		&d.DueDay, &d.Status, &d.Notes, &d.CreatedAt, &d.UpdatedAt)
	return d, err
}

func GetDebt(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) (Debt, error) {
	d, err := scanDebt(pool.QueryRow(ctx, debtSelect+" WHERE household_id = $1 AND id = $2", householdID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Debt{}, ErrNotFound
	}
	return d, err
}

func ListDebts(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, status string) ([]Debt, error) {
	q := debtSelect + " WHERE household_id = $1"
	args := []any{householdID}
	if status != "" {
		q += " AND status = $2"
		args = append(args, status)
	}
	q += " ORDER BY created_at DESC, id DESC"
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Debt, 0)
	for rows.Next() {
		d, err := scanDebt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func CreateDebt(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, in DebtInput) (Debt, error) {
	id := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO debts (id, household_id, name, creditor, kind, outstanding_balance_cents,
		                    interest_rate_monthly_bps, installment_amount_cents, installments_remaining, due_day, notes)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		id, householdID, in.Name, in.Creditor, in.Kind, in.OutstandingBalanceCents,
		in.InterestRateMonthlyBps, in.InstallmentAmountCents, in.InstallmentsRemaining, in.DueDay, in.Notes)
	if err != nil {
		return Debt{}, err
	}
	return GetDebt(ctx, pool, householdID, id)
}

func UpdateDebt(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID, up DebtUpdate) (Debt, error) {
	d, err := GetDebt(ctx, pool, householdID, id)
	if err != nil {
		return Debt{}, err
	}
	if d.Status != "active" {
		return Debt{}, ErrConflict
	}
	if up.Name != nil {
		d.Name = *up.Name
	}
	if up.Creditor != nil {
		d.Creditor = *up.Creditor
	}
	if up.Kind != nil {
		d.Kind = *up.Kind
	}
	if up.ClearInterestRate {
		d.InterestRateMonthlyBps = nil
	} else if up.InterestRateMonthlyBps != nil {
		d.InterestRateMonthlyBps = up.InterestRateMonthlyBps
	}
	if up.ClearInstallmentAmount {
		d.InstallmentAmountCents = nil
	} else if up.InstallmentAmountCents != nil {
		d.InstallmentAmountCents = up.InstallmentAmountCents
	}
	if up.ClearInstallmentsRemaining {
		d.InstallmentsRemaining = nil
	} else if up.InstallmentsRemaining != nil {
		d.InstallmentsRemaining = up.InstallmentsRemaining
	}
	if up.ClearDueDay {
		d.DueDay = nil
	} else if up.DueDay != nil {
		d.DueDay = up.DueDay
	}
	if up.Notes != nil {
		d.Notes = *up.Notes
	}
	_, err = pool.Exec(ctx,
		`UPDATE debts
		    SET name = $3, creditor = $4, kind = $5, interest_rate_monthly_bps = $6,
		        installment_amount_cents = $7, installments_remaining = $8, due_day = $9,
		        notes = $10, updated_at = now()
		  WHERE household_id = $1 AND id = $2 AND status = 'active'`,
		householdID, id, d.Name, d.Creditor, d.Kind, d.InterestRateMonthlyBps,
		d.InstallmentAmountCents, d.InstallmentsRemaining, d.DueDay, d.Notes)
	if err != nil {
		return Debt{}, err
	}
	return GetDebt(ctx, pool, householdID, id)
}

func DeleteDebt(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) error {
	ct, err := pool.Exec(ctx, `DELETE FROM debts WHERE household_id = $1 AND id = $2`, householdID, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func GetDebtDetail(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) (Debt, []DebtBalanceUpdate, []Transaction, error) {
	d, err := GetDebt(ctx, pool, householdID, id)
	if err != nil {
		return Debt{}, nil, nil, err
	}

	updates := make([]DebtBalanceUpdate, 0)
	rows, err := pool.Query(ctx,
		`SELECT id, previous_balance_cents, new_balance_cents, note, created_at
		   FROM debt_balance_updates WHERE debt_id = $1 ORDER BY created_at DESC, id DESC`, id)
	if err != nil {
		return Debt{}, nil, nil, err
	}
	for rows.Next() {
		var u DebtBalanceUpdate
		if err := rows.Scan(&u.ID, &u.PreviousBalanceCents, &u.NewBalanceCents, &u.Note, &u.CreatedAt); err != nil {
			rows.Close()
			return Debt{}, nil, nil, err
		}
		updates = append(updates, u)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return Debt{}, nil, nil, err
	}
	rows.Close()

	payments := make([]Transaction, 0)
	txRows, err := pool.Query(ctx,
		txSelect+" WHERE t.household_id = $1 AND t.debt_id = $2 ORDER BY t.occurred_on DESC, t.created_at DESC, t.id DESC",
		householdID, id)
	if err != nil {
		return Debt{}, nil, nil, err
	}
	for txRows.Next() {
		t, err := scanTransaction(txRows)
		if err != nil {
			txRows.Close()
			return Debt{}, nil, nil, err
		}
		payments = append(payments, t)
	}
	if err := txRows.Err(); err != nil {
		txRows.Close()
		return Debt{}, nil, nil, err
	}
	txRows.Close()
	return d, updates, payments, nil
}

func PayDebt(ctx context.Context, pool *pgxpool.Pool, householdID, createdBy, debtID, bankAccountID, categoryID uuid.UUID, amount int64, occurredOn time.Time, description string) (Debt, Transaction, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Debt{}, Transaction{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var name, status string
	var outstanding int64
	err = tx.QueryRow(ctx,
		`SELECT name, status, outstanding_balance_cents FROM debts
		  WHERE household_id = $1 AND id = $2 FOR UPDATE`, householdID, debtID,
	).Scan(&name, &status, &outstanding)
	if errors.Is(err, pgx.ErrNoRows) {
		return Debt{}, Transaction{}, ErrNotFound
	}
	if err != nil {
		return Debt{}, Transaction{}, err
	}
	if status != "active" {
		return Debt{}, Transaction{}, ErrConflict
	}
	if amount <= 0 || amount > outstanding {
		return Debt{}, Transaction{}, ErrInvalidAmount
	}
	if description == "" {
		description = "Pagamento dívida: " + name
	}
	txID := uuid.New()
	if _, err := tx.Exec(ctx,
		`INSERT INTO transactions (id, household_id, kind, amount_cents, occurred_on, description, category_id, bank_account_id, debt_id, created_by)
		 VALUES ($1,$2,'expense',$3,$4,$5,$6,$7,$8,$9)`,
		txID, householdID, amount, occurredOn, description, categoryID, bankAccountID, debtID, createdBy,
	); err != nil {
		return Debt{}, Transaction{}, err
	}
	newBalance := outstanding - amount
	newStatus := "active"
	if newBalance == 0 {
		newStatus = "settled"
	}
	if _, err := tx.Exec(ctx,
		`UPDATE debts SET outstanding_balance_cents = $3, status = $4,
		        installments_remaining = CASE
		          WHEN installments_remaining IS NULL THEN NULL
		          ELSE GREATEST(installments_remaining - 1, 0)
		        END,
		        updated_at = now()
		  WHERE household_id = $1 AND id = $2`, householdID, debtID, newBalance, newStatus); err != nil {
		return Debt{}, Transaction{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Debt{}, Transaction{}, err
	}
	d, err := GetDebt(ctx, pool, householdID, debtID)
	if err != nil {
		return Debt{}, Transaction{}, err
	}
	t, err := GetTransaction(ctx, pool, householdID, txID)
	return d, t, err
}

func UpdateDebtBalance(ctx context.Context, pool *pgxpool.Pool, householdID, debtID uuid.UUID, newBalance int64, note string) (Debt, DebtBalanceUpdate, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Debt{}, DebtBalanceUpdate{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	var previous int64
	err = tx.QueryRow(ctx,
		`SELECT status, outstanding_balance_cents FROM debts
		  WHERE household_id = $1 AND id = $2 FOR UPDATE`, householdID, debtID,
	).Scan(&status, &previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return Debt{}, DebtBalanceUpdate{}, ErrNotFound
	}
	if err != nil {
		return Debt{}, DebtBalanceUpdate{}, err
	}
	if status != "active" {
		return Debt{}, DebtBalanceUpdate{}, ErrConflict
	}
	if newBalance < 0 {
		return Debt{}, DebtBalanceUpdate{}, ErrInvalidAmount
	}
	u := DebtBalanceUpdate{ID: uuid.New(), PreviousBalanceCents: previous, NewBalanceCents: newBalance, Note: note}
	if err := tx.QueryRow(ctx,
		`INSERT INTO debt_balance_updates (id, debt_id, previous_balance_cents, new_balance_cents, note)
		 VALUES ($1,$2,$3,$4,$5) RETURNING created_at`,
		u.ID, debtID, u.PreviousBalanceCents, u.NewBalanceCents, u.Note,
	).Scan(&u.CreatedAt); err != nil {
		return Debt{}, DebtBalanceUpdate{}, err
	}
	newStatus := "active"
	if newBalance == 0 {
		newStatus = "settled"
	}
	if _, err := tx.Exec(ctx,
		`UPDATE debts SET outstanding_balance_cents = $3, status = $4, updated_at = now()
		  WHERE household_id = $1 AND id = $2`, householdID, debtID, newBalance, newStatus); err != nil {
		return Debt{}, DebtBalanceUpdate{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Debt{}, DebtBalanceUpdate{}, err
	}
	d, err := GetDebt(ctx, pool, householdID, debtID)
	return d, u, err
}
