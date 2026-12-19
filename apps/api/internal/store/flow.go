package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
)

const (
	sqlAccentFrom = `'áàâãäéèêëíìîïóòôõöúùûüç'`
	sqlAccentTo   = `'aaaaaeeeeiiiiooooouuuuc'`
)

// NotInvestmentCondition devolve a condição SQL que exclui aplicações/resgates
// pela descrição, usando a mesma lista de termos de finance.IsInvestmentDescription.
func NotInvestmentCondition(alias string) string {
	return fmt.Sprintf(
		`NOT (translate(lower(%[1]s.description), %[2]s, %[3]s) ~ '%[4]s')`,
		alias, sqlAccentFrom, sqlAccentTo, finance.InvestmentSQLPattern,
	)
}

// NonFlowCondition exclui transferências entre contas próprias e investimentos
// dos agregados financeiros (receitas, despesas, sobra, score e alertas).
func NonFlowCondition(alias string) string {
	return fmt.Sprintf("%s.transfer_group_id IS NULL AND %s", alias, NotInvestmentCondition(alias))
}

type FlowBreakdown struct {
	IncomeCents          int64
	BankExpenseCents     int64
	DebtExpenseCents     int64
	PurchaseExpenseCents int64
}

// TotalExpenseCents é o gasto realizado no período, incluindo pagamentos de
// dívidas e compras de cartão (exclui investimentos e transferências).
func (f FlowBreakdown) TotalExpenseCents() int64 {
	return f.BankExpenseCents + f.DebtExpenseCents + f.PurchaseExpenseCents
}

// FlowBetween é a fonte única do fluxo realizado em [from, to]: receitas,
// despesas bancárias (sem pagamentos de dívida), pagamentos de dívidas e
// compras de cartão. Usado pelo resumo do dashboard e pela referência do score.
func FlowBetween(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, from, to time.Time) (FlowBreakdown, error) {
	var out FlowBreakdown
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_cents), 0) FROM transactions t
		  WHERE t.household_id = $1 AND t.kind = 'income' AND t.category_id IS NOT NULL
		    AND `+NonFlowCondition("t")+`
		    AND t.occurred_on BETWEEN $2::date AND $3::date`, householdID, from, to,
	).Scan(&out.IncomeCents); err != nil {
		return out, err
	}
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_cents), 0) FROM transactions t
		  WHERE t.household_id = $1 AND t.kind = 'expense' AND t.category_id IS NOT NULL
		    AND t.debt_id IS NULL AND `+NonFlowCondition("t")+`
		    AND t.occurred_on BETWEEN $2::date AND $3::date`, householdID, from, to,
	).Scan(&out.BankExpenseCents); err != nil {
		return out, err
	}
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_cents), 0) FROM transactions t
		  WHERE t.household_id = $1 AND t.kind = 'expense' AND t.category_id IS NOT NULL
		    AND t.debt_id IS NOT NULL AND `+NonFlowCondition("t")+`
		    AND t.occurred_on BETWEEN $2::date AND $3::date`, householdID, from, to,
	).Scan(&out.DebtExpenseCents); err != nil {
		return out, err
	}
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(total_amount_cents), 0) FROM purchases p
		  WHERE p.household_id = $1 AND p.purchase_date BETWEEN $2::date AND $3::date`, householdID, from, to,
	).Scan(&out.PurchaseExpenseCents); err != nil {
		return out, err
	}
	return out, nil
}

// CountUncategorizedMovements conta movimentos do período sem categoria
// (category_id nulo ou categoria "Outros"/"Outros ganhos"), excluindo
// transferências, pagamentos de fatura, lançamentos vinculados e investimentos.
func CountUncategorizedMovements(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, from, to time.Time) (int, error) {
	var n int
	q := `SELECT (
	  SELECT count(*) FROM transactions t
	  LEFT JOIN categories c ON c.id = t.category_id
	  WHERE t.household_id = $1 AND t.occurred_on BETWEEN $2::date AND $3::date
	    AND t.transfer_group_id IS NULL AND t.card_payment_id IS NULL
	    AND t.future_income_id IS NULL AND t.debt_id IS NULL
	    AND ` + NonFlowCondition("t") + `
	    AND (t.category_id IS NULL OR lower(trim(c.name)) IN ('outros', 'outros ganhos'))
	) + (
	  SELECT count(*) FROM purchases p
	  JOIN categories c ON c.id = p.category_id
	  WHERE p.household_id = $1 AND p.purchase_date BETWEEN $2::date AND $3::date
	    AND lower(trim(c.name)) = 'outros'
	)`
	if err := pool.QueryRow(ctx, q, householdID, from, to).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}
