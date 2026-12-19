package intel

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

type ScoreInputs struct {
	finance.ScoreInputs
	IncomeSource string // history | future_incomes | ""
	HasIncome    bool
}

// ScoreInputsFor reúne os insumos do score de saúde conforme o Contract Decisions:
// renda de referência (média dos 3 meses completos anteriores ou entradas futuras
// previstas no mês), despesas médias, parcelas mínimas, dívidas e saldos.
func ScoreInputsFor(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, today time.Time) (ScoreInputs, error) {
	out := ScoreInputs{}
	monthStart, _ := finance.MonthRange(today)

	var incomeSum, expenseBankSum, purchasesSum int64
	for i := 3; i >= 1; i-- {
		first := finance.AddMonths(monthStart, -i)
		_, last := finance.MonthRange(first)
		var inc, exp, pur int64
		if err := pool.QueryRow(ctx,
			`SELECT COALESCE(SUM(amount_cents), 0) FROM transactions
			  WHERE household_id = $1 AND kind = 'income' AND category_id IS NOT NULL
			    AND occurred_on BETWEEN $2::date AND $3::date`, householdID, first, last).Scan(&inc); err != nil {
			return out, err
		}
		if err := pool.QueryRow(ctx,
			`SELECT COALESCE(SUM(amount_cents), 0) FROM transactions
			  WHERE household_id = $1 AND kind = 'expense' AND category_id IS NOT NULL AND debt_id IS NULL
			    AND occurred_on BETWEEN $2::date AND $3::date`, householdID, first, last).Scan(&exp); err != nil {
			return out, err
		}
		if err := pool.QueryRow(ctx,
			`SELECT COALESCE(SUM(total_amount_cents), 0) FROM purchases
			  WHERE household_id = $1 AND purchase_date BETWEEN $2::date AND $3::date`, householdID, first, last).Scan(&pur); err != nil {
			return out, err
		}
		incomeSum += inc
		expenseBankSum += exp
		purchasesSum += pur
	}

	monthFirst, monthLast := finance.MonthRange(today)
	var expectedFuture int64
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_cents), 0) FROM future_incomes
		  WHERE household_id = $1 AND status = 'expected' AND expected_on BETWEEN $2::date AND $3::date`,
		householdID, monthFirst, monthLast).Scan(&expectedFuture); err != nil {
		return out, err
	}

	out.MonthlyExpenseCents = (expenseBankSum + purchasesSum) / 3
	out.MonthlyIncomeCents = incomeSum / 3
	if out.MonthlyIncomeCents > 0 {
		out.IncomeSource = "history"
	} else if expectedFuture > 0 {
		out.MonthlyIncomeCents = expectedFuture
		out.IncomeSource = "future_incomes"
	}
	out.HasIncome = out.MonthlyIncomeCents > 0

	accs, err := store.ListBankAccounts(ctx, pool, householdID, false)
	if err != nil {
		return out, err
	}
	for _, a := range accs {
		out.BalanceTotalCents += a.BalanceCents
	}

	cards, err := store.ListCreditCards(ctx, pool, householdID, false)
	if err != nil {
		return out, err
	}
	for _, c := range cards {
		invs, err := store.CardInvoices(ctx, pool, householdID, c.ID, today)
		if err != nil {
			return out, err
		}
		for _, inv := range invs {
			out.CardOutstandingCents += inv.OutstandingCents
		}
	}

	debts, err := store.ListDebts(ctx, pool, householdID, "active")
	if err != nil {
		return out, err
	}
	for _, d := range debts {
		out.DebtOutstandingCents += d.OutstandingBalanceCents
		out.MonthlyDebtInstallmentsCents += finance.DebtMinPayment(d.InstallmentAmountCents, d.OutstandingBalanceCents)
	}
	return out, nil
}
