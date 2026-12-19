package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
)

type CardPayment struct {
	ID            uuid.UUID
	HouseholdID   uuid.UUID
	CreditCardID  uuid.UUID
	BankAccountID uuid.UUID
	ClosingDate   time.Time
	PaidOn        time.Time
	AmountCents   int64
	CreatedAt     time.Time
}

// PayCardInvoice paga (parcial ou totalmente) a fatura de um cartão identificada
// por closingDate, debitando a conta bancária escolhida.
func PayCardInvoice(ctx context.Context, pool *pgxpool.Pool, householdID, createdBy, cardID uuid.UUID, closingDate time.Time, bankAccountID uuid.UUID, amountCents *int64, paidOn time.Time) (CardPayment, Transaction, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return CardPayment{}, Transaction{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var cardName string
	err = tx.QueryRow(ctx,
		`SELECT name FROM credit_cards WHERE household_id = $1 AND id = $2`, householdID, cardID,
	).Scan(&cardName)
	if errors.Is(err, pgx.ErrNoRows) {
		return CardPayment{}, Transaction{}, ErrNotFound
	}
	if err != nil {
		return CardPayment{}, Transaction{}, err
	}
	// serializa pagamentos concorrentes da mesma fatura
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "card-invoice:"+cardID.String()); err != nil {
		return CardPayment{}, Transaction{}, err
	}

	invs, err := CardInvoices(ctx, pool, householdID, cardID, finance.Today(time.Now()))
	if err != nil {
		return CardPayment{}, Transaction{}, err
	}
	var target *Invoice
	for i := range invs {
		if finance.FormatDate(invs[i].ClosingDate) == finance.FormatDate(closingDate) {
			target = &invs[i]
			break
		}
	}
	if target == nil {
		return CardPayment{}, Transaction{}, ErrNotFound
	}
	if target.OutstandingCents == 0 {
		return CardPayment{}, Transaction{}, ErrConflict
	}
	amount := target.OutstandingCents
	if amountCents != nil {
		amount = *amountCents
	}
	if amount <= 0 || amount > target.OutstandingCents {
		return CardPayment{}, Transaction{}, ErrInvalidAmount
	}

	payment := CardPayment{
		ID:            uuid.New(),
		HouseholdID:   householdID,
		CreditCardID:  cardID,
		BankAccountID: bankAccountID,
		ClosingDate:   closingDate,
		PaidOn:        paidOn,
		AmountCents:   amount,
	}
	err = tx.QueryRow(ctx,
		`INSERT INTO card_payments (id, household_id, credit_card_id, closing_date, bank_account_id, amount_cents, paid_on, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING created_at`,
		payment.ID, payment.HouseholdID, payment.CreditCardID, payment.ClosingDate, payment.BankAccountID, payment.AmountCents, payment.PaidOn, createdBy,
	).Scan(&payment.CreatedAt)
	if err != nil {
		return CardPayment{}, Transaction{}, err
	}

	txID := uuid.New()
	description := fmt.Sprintf("Pagamento fatura %s %s", cardName, closingDate.Format("02/01/2006"))
	if _, err := tx.Exec(ctx,
		`INSERT INTO transactions (id, household_id, kind, amount_cents, occurred_on, description, category_id, bank_account_id, card_payment_id, created_by)
		 VALUES ($1,$2,'expense',$3,$4,$5,NULL,$6,$7,$8)`,
		txID, householdID, amount, paidOn, description, bankAccountID, payment.ID, createdBy,
	); err != nil {
		return CardPayment{}, Transaction{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return CardPayment{}, Transaction{}, err
	}
	t, err := GetTransaction(ctx, pool, householdID, txID)
	if err != nil {
		return CardPayment{}, Transaction{}, err
	}
	return payment, t, nil
}
