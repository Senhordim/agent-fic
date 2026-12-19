package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreditCard struct {
	ID               uuid.UUID
	HouseholdID      uuid.UUID
	Name             string
	Issuer           string
	LimitCents       int64
	ClosingDay       int
	DueDay           int
	PaymentAccountID *uuid.UUID
	UsedCents        int64
	AvailableCents   int64
	ArchivedAt       *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type CardInput struct {
	Name             string
	Issuer           string
	LimitCents       int64
	ClosingDay       int
	DueDay           int
	PaymentAccountID *uuid.UUID
}

type CardUpdate struct {
	Name                *string
	Issuer              *string
	LimitCents          *int64
	ClosingDay          *int
	DueDay              *int
	PaymentAccountID    *uuid.UUID
	ClearPaymentAccount bool
	Archived            *bool
}

const cardSelect = `
SELECT c.id, c.household_id, c.name, c.issuer, c.limit_cents, c.closing_day, c.due_day, c.payment_account_id,
       GREATEST(0,
         COALESCE((SELECT SUM(p.total_amount_cents) FROM purchases p WHERE p.credit_card_id = c.id), 0)
         - COALESCE((SELECT SUM(cp.amount_cents) FROM card_payments cp WHERE cp.credit_card_id = c.id), 0)
       ) AS used_cents,
       c.archived_at, c.created_at, c.updated_at
  FROM credit_cards c`

func scanCard(row pgx.Row) (CreditCard, error) {
	var c CreditCard
	err := row.Scan(&c.ID, &c.HouseholdID, &c.Name, &c.Issuer, &c.LimitCents, &c.ClosingDay, &c.DueDay,
		&c.PaymentAccountID, &c.UsedCents, &c.ArchivedAt, &c.CreatedAt, &c.UpdatedAt)
	if err == nil {
		c.AvailableCents = c.LimitCents - c.UsedCents
	}
	return c, err
}

func ListCreditCards(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, includeArchived bool) ([]CreditCard, error) {
	q := cardSelect + " WHERE c.household_id = $1"
	if !includeArchived {
		q += " AND c.archived_at IS NULL"
	}
	q += " ORDER BY lower(c.name)"
	rows, err := pool.Query(ctx, q, householdID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CreditCard, 0)
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func GetCreditCard(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) (CreditCard, error) {
	q := fmt.Sprintf("%s WHERE c.household_id = $1 AND c.id = $2", cardSelect)
	c, err := scanCard(pool.QueryRow(ctx, q, householdID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return CreditCard{}, ErrNotFound
	}
	return c, err
}

func CreateCreditCard(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, in CardInput) (CreditCard, error) {
	id := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO credit_cards (id, household_id, name, issuer, limit_cents, closing_day, due_day, payment_account_id)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		id, householdID, in.Name, in.Issuer, in.LimitCents, in.ClosingDay, in.DueDay, in.PaymentAccountID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return CreditCard{}, ErrDuplicate
		}
		return CreditCard{}, err
	}
	return GetCreditCard(ctx, pool, householdID, id)
}

func UpdateCreditCard(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID, up CardUpdate) (CreditCard, error) {
	c, err := GetCreditCard(ctx, pool, householdID, id)
	if err != nil {
		return CreditCard{}, err
	}
	if up.Name != nil {
		c.Name = *up.Name
	}
	if up.Issuer != nil {
		c.Issuer = *up.Issuer
	}
	if up.LimitCents != nil {
		c.LimitCents = *up.LimitCents
	}
	if up.ClosingDay != nil {
		if *up.ClosingDay != c.ClosingDay {
			var hasPayments bool
			if err := pool.QueryRow(ctx,
				`SELECT EXISTS(SELECT 1 FROM card_payments WHERE household_id = $1 AND credit_card_id = $2)`,
				householdID, id).Scan(&hasPayments); err != nil {
				return CreditCard{}, err
			}
			if hasPayments {
				return CreditCard{}, ErrCardHasPayments
			}
		}
		c.ClosingDay = *up.ClosingDay
	}
	if up.DueDay != nil {
		c.DueDay = *up.DueDay
	}
	if up.ClearPaymentAccount {
		c.PaymentAccountID = nil
	} else if up.PaymentAccountID != nil {
		c.PaymentAccountID = up.PaymentAccountID
	}
	if up.Archived != nil {
		if *up.Archived {
			if c.UsedCents > 0 {
				return CreditCard{}, ErrConflict
			}
			if c.ArchivedAt == nil {
				now := time.Now().UTC()
				c.ArchivedAt = &now
			}
		} else {
			c.ArchivedAt = nil
		}
	}
	_, err = pool.Exec(ctx,
		`UPDATE credit_cards
		    SET name = $3, issuer = $4, limit_cents = $5, closing_day = $6, due_day = $7,
		        payment_account_id = $8, archived_at = $9, updated_at = now()
		  WHERE household_id = $1 AND id = $2`,
		householdID, id, c.Name, c.Issuer, c.LimitCents, c.ClosingDay, c.DueDay, c.PaymentAccountID, c.ArchivedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return CreditCard{}, ErrDuplicate
		}
		return CreditCard{}, err
	}
	return GetCreditCard(ctx, pool, householdID, id)
}
