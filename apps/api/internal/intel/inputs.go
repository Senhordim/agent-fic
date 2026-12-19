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
	incomeMonths, expenseMonths := 0, 0
	for i := 3; i >= 1; i-- {
		first := finance.AddMonths(monthStart, -i)
		_, last := finance.MonthRange(first)
		flow, err := store.FlowBetween(ctx, pool, householdID, first, last)
		if err != nil {
			return out, err
		}
		incomeSum += flow.IncomeCents
		if flow.IncomeCents > 0 {
			incomeMonths++
		}
		monthExpense := flow.BankExpenseCents + flow.PurchaseExpenseCents
		expenseBankSum += flow.BankExpenseCents
		purchasesSum += flow.PurchaseExpenseCents
		if monthExpense > 0 {
			expenseMonths++
		}
	}
	if incomeMonths == 0 {
		incomeMonths = 1
	}
	if expenseMonths == 0 {
		expenseMonths = 1
	}

	monthFirst, monthLast := finance.MonthRange(today)
	var expectedFuture int64
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_cents), 0) FROM future_incomes
		  WHERE household_id = $1 AND status = 'expected' AND expected_on BETWEEN $2::date AND $3::date`,
		householdID, monthFirst, monthLast).Scan(&expectedFuture); err != nil {
		return out, err
	}

	out.MonthlyExpenseCents = (expenseBankSum + purchasesSum) / int64(expenseMonths)
	out.MonthlyIncomeCents = incomeSum / int64(incomeMonths)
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
