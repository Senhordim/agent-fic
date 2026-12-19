package intel

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

type CashflowEvent struct {
	Date        time.Time
	Type        string
	Description string
	AmountCents int64
	CountsAs    string // income | outflow
}

type CashflowBucket struct {
	Date          time.Time
	IncomesCents  int64
	OutflowsCents int64
	BalanceCents  int64
}

type CashflowResult struct {
	Days                 int
	From, To             time.Time
	StartingBalanceCents int64
	EndingBalanceCents   int64
	LowestBalanceCents   int64
	LowestBalanceDate    time.Time
	FirstNegativeDate    *time.Time
	Buckets              []CashflowBucket
	Events               []CashflowEvent
}

// Cashflow projeta o saldo diário para [today, today+days-1] considerando apenas
// compromissos conhecidos: entradas futuras previstas, faturas de cartão em aberto
// e parcelas de dívidas ativas.
func Cashflow(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, today time.Time, days int) (CashflowResult, error) {
	from := today
	to := today.AddDate(0, 0, days-1)
	res := CashflowResult{Days: days, From: from, To: to, Events: make([]CashflowEvent, 0)}

	accs, err := store.ListBankAccounts(ctx, pool, householdID, false)
	if err != nil {
		return CashflowResult{}, err
	}
	for _, a := range accs {
		res.StartingBalanceCents += a.BalanceCents
	}

	// Entradas futuras previstas
	fis, err := store.ListFutureIncomes(ctx, pool, householdID, "expected")
	if err != nil {
		return CashflowResult{}, err
	}
	for _, f := range fis {
		if f.Recurrence == "monthly" {
			occ := finance.NextMonthlyAfter(f.ExpectedOn, today.AddDate(0, 0, -1))
			for !occ.After(to) {
				res.Events = append(res.Events, CashflowEvent{
					Date: occ, Type: "future_income", Description: "Entrada prevista: " + f.Description,
					AmountCents: f.AmountCents, CountsAs: "income",
				})
				occ = finance.NextMonthlyAfter(f.ExpectedOn, occ)
			}
		} else {
			d := f.ExpectedOn
			if d.Before(today) {
				d = today
			}
			if !d.After(to) {
				res.Events = append(res.Events, CashflowEvent{
					Date: d, Type: "future_income", Description: "Entrada prevista: " + f.Description,
					AmountCents: f.AmountCents, CountsAs: "income",
				})
			}
		}
	}

	// Faturas de cartão em aberto com vencimento no horizonte
	cards, err := store.ListCreditCards(ctx, pool, householdID, false)
	if err != nil {
		return CashflowResult{}, err
	}
	for _, c := range cards {
		invs, err := store.CardInvoices(ctx, pool, householdID, c.ID, today)
		if err != nil {
			return CashflowResult{}, err
		}
		for _, inv := range invs {
			if inv.OutstandingCents <= 0 {
				continue
			}
			due := inv.DueDate
			if due.Before(today) {
				due = today
			}
			if due.After(to) {
				continue
			}
			res.Events = append(res.Events, CashflowEvent{
				Date: due, Type: "card_invoice",
				Description: fmt.Sprintf("Fatura %s %s", c.Name, inv.ClosingDate.Format("02/01")),
				AmountCents: inv.OutstandingCents, CountsAs: "outflow",
			})
		}
	}

	// Parcelas de dívidas ativas
	debts, err := store.ListDebts(ctx, pool, householdID, "active")
	if err != nil {
		return CashflowResult{}, err
	}
	monthFirst, _ := finance.MonthRange(today)
	for _, d := range debts {
		if d.DueDay == nil || d.InstallmentAmountCents == nil || d.OutstandingBalanceCents <= 0 {
			continue
		}
		remaining := -1
		if d.InstallmentsRemaining != nil {
			remaining = *d.InstallmentsRemaining
		}
		if remaining == 0 {
			continue
		}
		balanceLeft := d.OutstandingBalanceCents
		count := 0
		for m := 0; m < 24 && balanceLeft > 0; m++ {
			base := finance.AddMonths(monthFirst, m)
			due := time.Date(base.Year(), base.Month(), *d.DueDay, 0, 0, 0, 0, time.UTC)
			if due.Before(today) {
				continue
			}
			if due.After(to) {
				break
			}
			if remaining >= 0 && count >= remaining {
				break
			}
			monthStart, monthEnd := finance.MonthRange(base)
			var paidThisMonth bool
			if err := pool.QueryRow(ctx,
				`SELECT EXISTS(SELECT 1 FROM transactions
				   WHERE household_id = $1 AND debt_id = $2
				     AND occurred_on BETWEEN $3::date AND $4::date)`,
				householdID, d.ID, monthStart, monthEnd).Scan(&paidThisMonth); err != nil {
				return CashflowResult{}, err
			}
			if paidThisMonth {
				continue
			}
			amt := *d.InstallmentAmountCents
			if amt > balanceLeft {
				amt = balanceLeft
			}
			if amt <= 0 {
				break
			}
			res.Events = append(res.Events, CashflowEvent{
				Date: due, Type: "debt_installment", Description: "Parcela dívida: " + d.Name,
				AmountCents: amt, CountsAs: "outflow",
			})
			balanceLeft -= amt
			count++
		}
	}

	sort.SliceStable(res.Events, func(i, j int) bool {
		a, b := res.Events[i], res.Events[j]
		if !a.Date.Equal(b.Date) {
			return a.Date.Before(b.Date)
		}
		if a.Type != b.Type {
			return a.Type < b.Type
		}
		return a.Description < b.Description
	})

	incomes := map[string]int64{}
	outflows := map[string]int64{}
	for _, e := range res.Events {
		key := finance.FormatDate(e.Date)
		if e.CountsAs == "income" {
			incomes[key] += e.AmountCents
		} else {
			outflows[key] += e.AmountCents
		}
	}

	balance := res.StartingBalanceCents
	res.Buckets = make([]CashflowBucket, 0, days)
	for i := 0; i < days; i++ {
		date := from.AddDate(0, 0, i)
		key := finance.FormatDate(date)
		inc, out := incomes[key], outflows[key]
		balance += inc - out
		res.Buckets = append(res.Buckets, CashflowBucket{Date: date, IncomesCents: inc, OutflowsCents: out, BalanceCents: balance})
		if i == 0 || balance < res.LowestBalanceCents {
			res.LowestBalanceCents = balance
			res.LowestBalanceDate = date
		}
		if balance < 0 && res.FirstNegativeDate == nil {
			d := date
			res.FirstNegativeDate = &d
		}
	}
	res.EndingBalanceCents = balance
	return res, nil
}
