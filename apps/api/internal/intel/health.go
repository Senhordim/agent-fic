package intel

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
)

const (
	StatusOK                = "ok"
	StatusInsufficientData  = "insufficient_data"
	MissingIncomeMessage    = "registre receitas/despesas ou cadastre uma entrada futura prevista para este mês"
	MissingScoreDataMessage = "registre despesas ou cadastre dívidas e cartões para calcular o score"
)

type HealthInputsJSON struct {
	MonthlyIncomeCents           int64  `json:"monthly_income_cents"`
	IncomeSource                 string `json:"income_source"`
	MonthlyExpenseCents          int64  `json:"monthly_expense_cents"`
	MonthlyDebtInstallmentsCents int64  `json:"monthly_debt_installments_cents"`
	MinCardPaymentCents          int64  `json:"min_card_payment_cents"`
	CardOutstandingCents         int64  `json:"card_outstanding_cents"`
	DebtOutstandingCents         int64  `json:"debt_outstanding_cents"`
	BalanceTotalCents            int64  `json:"balance_total_cents"`
}

type HealthScoreResult struct {
	Status       string                   `json:"status"`
	Score        *int                     `json:"score,omitempty"`
	Band         string                   `json:"band,omitempty"`
	ScoreVersion string                   `json:"score_version"`
	ComputedAt   string                   `json:"computed_at"`
	Components   []finance.ScoreComponent `json:"components,omitempty"`
	Inputs       *HealthInputsJSON        `json:"inputs,omitempty"`
	Missing      []string                 `json:"missing,omitempty"`
}

func healthScoreFromInputs(in ScoreInputs, computedAt time.Time) HealthScoreResult {
	res := HealthScoreResult{
		ScoreVersion: finance.ScoreVersion,
		ComputedAt:   computedAt.UTC().Format(time.RFC3339),
	}
	if !in.HasIncome {
		res.Status = StatusInsufficientData
		res.Missing = []string{MissingIncomeMessage}
		return res
	}
	sc := finance.Score(in.ScoreInputs)
	if !sc.HasData {
		res.Status = StatusInsufficientData
		res.Components = sc.Components
		res.Missing = []string{MissingScoreDataMessage}
		return res
	}
	score := sc.Score
	res.Status = StatusOK
	res.Score = &score
	res.Band = sc.Band
	res.Components = sc.Components
	res.Inputs = &HealthInputsJSON{
		MonthlyIncomeCents:           in.MonthlyIncomeCents,
		IncomeSource:                 in.IncomeSource,
		MonthlyExpenseCents:          in.MonthlyExpenseCents,
		MonthlyDebtInstallmentsCents: in.MonthlyDebtInstallmentsCents,
		MinCardPaymentCents:          finance.MinCardPayment(in.CardOutstandingCents),
		CardOutstandingCents:         in.CardOutstandingCents,
		DebtOutstandingCents:         in.DebtOutstandingCents,
		BalanceTotalCents:            in.BalanceTotalCents,
	}
	return res
}

func HealthScore(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, today time.Time, computedAt time.Time) (HealthScoreResult, error) {
	// today costuma ser o mesmo dia de computedAt; SnapshotFor usa o fuso de
	// America/Sao_Paulo a partir de computedAt para manter uma única fonte.
	snap, err := SnapshotFor(ctx, pool, householdID, computedAt)
	if err != nil {
		return HealthScoreResult{}, err
	}
	_ = today
	return snap.Health, nil
}
