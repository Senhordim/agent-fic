package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BankAccount struct {
	ID                  uuid.UUID
	HouseholdID         uuid.UUID
	Name                string
	Institution         string
	Type                string
	InitialBalanceCents int64
	BalanceCents        int64
	ArchivedAt          *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type AccountInput struct {
	Name                string
	Institution         string
	Type                string
	InitialBalanceCents int64
}

type AccountUpdate struct {
	Name                *string
	Institution         *string
	Type                *string
	InitialBalanceCents *int64
	Archived            *bool
}

const accountSelect = `
SELECT a.id, a.household_id, a.name, a.institution, a.type, a.initial_balance_cents,
       a.initial_balance_cents + COALESCE(SUM(CASE t.kind WHEN 'income' THEN t.amount_cents ELSE -t.amount_cents END), 0) AS balance_cents,
       a.archived_at, a.created_at, a.updated_at
  FROM bank_accounts a
  LEFT JOIN transactions t ON t.bank_account_id = a.id`

func scanAccount(row pgx.Row) (BankAccount, error) {
	var a BankAccount
	err := row.Scan(&a.ID, &a.HouseholdID, &a.Name, &a.Institution, &a.Type, &a.InitialBalanceCents,
		&a.BalanceCents, &a.ArchivedAt, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func ListBankAccounts(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, includeArchived bool) ([]BankAccount, error) {
	q := accountSelect + " WHERE a.household_id = $1"
	if !includeArchived {
		q += " AND a.archived_at IS NULL"
	}
	q += " GROUP BY a.id ORDER BY lower(a.name)"
	rows, err := pool.Query(ctx, q, householdID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BankAccount, 0)
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func GetBankAccount(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) (BankAccount, error) {
	q := accountSelect + " WHERE a.household_id = $1 AND a.id = $2 GROUP BY a.id"
	a, err := scanAccount(pool.QueryRow(ctx, q, householdID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return BankAccount{}, ErrNotFound
	}
	return a, err
}

func CreateBankAccount(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, in AccountInput) (BankAccount, error) {
	a := BankAccount{
		ID:                  uuid.New(),
		HouseholdID:         householdID,
		Name:                in.Name,
		Institution:         in.Institution,
		Type:                in.Type,
		InitialBalanceCents: in.InitialBalanceCents,
		BalanceCents:        in.InitialBalanceCents,
	}
	err := pool.QueryRow(ctx,
		`INSERT INTO bank_accounts (id, household_id, name, institution, type, initial_balance_cents)
		 VALUES ($1,$2,$3,$4,$5,$6) RETURNING created_at, updated_at`,
		a.ID, a.HouseholdID, a.Name, a.Institution, a.Type, a.InitialBalanceCents,
	).Scan(&a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return BankAccount{}, ErrDuplicate
		}
		return BankAccount{}, err
	}
	return a, nil
}

func UpdateBankAccount(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID, up AccountUpdate) (BankAccount, error) {
	a, err := GetBankAccount(ctx, pool, householdID, id)
	if err != nil {
		return BankAccount{}, err
	}
	if up.Name != nil {
		a.Name = *up.Name
	}
	if up.Institution != nil {
		a.Institution = *up.Institution
	}
	if up.Type != nil {
		a.Type = *up.Type
	}
	if up.InitialBalanceCents != nil {
		a.InitialBalanceCents = *up.InitialBalanceCents
	}
	if up.Archived != nil {
		if *up.Archived {
			if a.ArchivedAt == nil {
				now := time.Now().UTC()
				a.ArchivedAt = &now
			}
		} else {
			a.ArchivedAt = nil
		}
	}
	_, err = pool.Exec(ctx,
		`UPDATE bank_accounts
		    SET name = $3, institution = $4, type = $5, initial_balance_cents = $6,
		        archived_at = $7, updated_at = now()
		  WHERE household_id = $1 AND id = $2`,
		householdID, id, a.Name, a.Institution, a.Type, a.InitialBalanceCents, a.ArchivedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return BankAccount{}, ErrDuplicate
		}
		return BankAccount{}, err
	}
	return GetBankAccount(ctx, pool, householdID, id)
}
