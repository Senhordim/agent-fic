package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
)

type DashboardAccount struct {
	ID           uuid.UUID
	Name         string
	Type         string
	BalanceCents int64
}

type DashboardCard struct {
	ID             uuid.UUID
	Name           string
	LimitCents     int64
	UsedCents      int64
	AvailableCents int64
	CurrentInvoice Invoice
}

type MonthSummary struct {
	From         time.Time
	To           time.Time
	IncomeCents  int64
	ExpenseCents int64
	NetCents     int64
}

type Dashboard struct {
	Month                 string
	BalanceTotalCents     int64
	Accounts              []DashboardAccount
	CardsUsedTotalCents   int64
	Cards                 []DashboardCard
	DebtsActiveTotalCents int64
	MonthSummary          MonthSummary
	RecentMovements       []Movement
}

func GetDashboard(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, monthFirst, monthLast, today time.Time) (Dashboard, error) {
	d := Dashboard{
		Month:           finance.FormatDate(monthFirst)[:7],
		Accounts:        make([]DashboardAccount, 0),
		Cards:           make([]DashboardCard, 0),
		RecentMovements: make([]Movement, 0),
	}

	accounts, err := ListBankAccounts(ctx, pool, householdID, false)
	if err != nil {
		return Dashboard{}, err
	}
	for _, a := range accounts {
		d.Accounts = append(d.Accounts, DashboardAccount{ID: a.ID, Name: a.Name, Type: a.Type, BalanceCents: a.BalanceCents})
		d.BalanceTotalCents += a.BalanceCents
	}

	cards, err := ListCreditCards(ctx, pool, householdID, false)
	if err != nil {
		return Dashboard{}, err
	}
	for _, c := range cards {
		invs, err := CardInvoices(ctx, pool, householdID, c.ID, today)
		if err != nil {
			return Dashboard{}, err
		}
		currentClosing := finance.InvoiceClosingDate(today, c.ClosingDay)
		var current Invoice
		for _, inv := range invs {
			if finance.FormatDate(inv.ClosingDate) == finance.FormatDate(currentClosing) {
				current = inv
				break
			}
		}
		d.Cards = append(d.Cards, DashboardCard{
			ID: c.ID, Name: c.Name, LimitCents: c.LimitCents, UsedCents: c.UsedCents,
			AvailableCents: c.AvailableCents, CurrentInvoice: current,
		})
		d.CardsUsedTotalCents += c.UsedCents
	}

	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(outstanding_balance_cents), 0) FROM debts
		  WHERE household_id = $1 AND status = 'active'`, householdID,
	).Scan(&d.DebtsActiveTotalCents); err != nil {
		return Dashboard{}, err
	}

	var income, bankExpense, purchases int64
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_cents), 0) FROM transactions
		  WHERE household_id = $1 AND kind = 'income' AND category_id IS NOT NULL
		    AND occurred_on BETWEEN $2::date AND $3::date`, householdID, monthFirst, monthLast,
	).Scan(&income); err != nil {
		return Dashboard{}, err
	}
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_cents), 0) FROM transactions
		  WHERE household_id = $1 AND kind = 'expense' AND category_id IS NOT NULL
		    AND occurred_on BETWEEN $2::date AND $3::date`, householdID, monthFirst, monthLast,
	).Scan(&bankExpense); err != nil {
		return Dashboard{}, err
	}
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(total_amount_cents), 0) FROM purchases
		  WHERE household_id = $1 AND purchase_date BETWEEN $2::date AND $3::date`, householdID, monthFirst, monthLast,
	).Scan(&purchases); err != nil {
		return Dashboard{}, err
	}
	d.MonthSummary = MonthSummary{
		From: monthFirst, To: monthLast,
		IncomeCents:  income,
		ExpenseCents: bankExpense + purchases,
	}
	d.MonthSummary.NetCents = d.MonthSummary.IncomeCents - d.MonthSummary.ExpenseCents

	recent, _, err := ListMovements(ctx, pool, householdID, MovementFilter{Limit: 10})
	if err != nil {
		return Dashboard{}, err
	}
	d.RecentMovements = recent
	return d, nil
}
