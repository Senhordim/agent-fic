package intel

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

type ValidationError struct{ Message string }

func (e ValidationError) Error() string { return e.Message }

type SimulateRequest struct {
	Strategy          string
	CustomOrder       []uuid.UUID
	ExtraMonthlyCents int64
}

type SimComparison struct {
	BestByTotalInterest string `json:"best_by_total_interest"`
	BestByMonths        string `json:"best_by_months"`
	InterestSavedCents  int64  `json:"interest_saved_cents"`
}

type SimulateResult struct {
	Assumptions    []string                     `json:"assumptions"`
	Alert          *string                      `json:"alert"`
	ExtraRequested int64                        `json:"extra_monthly_cents_requested"`
	ExtraUsed      int64                        `json:"extra_monthly_cents_used"`
	Strategies     map[string]finance.SimResult `json:"strategies"`
	Comparison     SimComparison                `json:"comparison"`
}

func betterInterest(a, b finance.SimResult) bool {
	if a.Unpayable != b.Unpayable {
		return !a.Unpayable
	}
	if a.TotalInterestCents != b.TotalInterestCents {
		return a.TotalInterestCents < b.TotalInterestCents
	}
	return a.Months < b.Months
}

func betterMonths(a, b finance.SimResult) bool {
	if a.Unpayable != b.Unpayable {
		return !a.Unpayable
	}
	if a.Months != b.Months {
		return a.Months < b.Months
	}
	return a.TotalInterestCents < b.TotalInterestCents
}

// Simulate calcula as estratégias de quitação (avalanche, snowball e custom quando
// fornecida) para as dívidas ativas da casa, com a checagem de folga mensal.
func Simulate(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, today time.Time, req SimulateRequest) (SimulateResult, error) {
	if req.Strategy != "avalanche" && req.Strategy != "snowball" && req.Strategy != "custom" {
		return SimulateResult{}, ValidationError{Message: "strategy deve ser avalanche, snowball ou custom"}
	}
	if req.ExtraMonthlyCents < 0 {
		return SimulateResult{}, ValidationError{Message: "extra_monthly_cents não pode ser negativo"}
	}

	debts, err := store.ListDebts(ctx, pool, householdID, "active")
	if err != nil {
		return SimulateResult{}, err
	}
	simDebts := make([]finance.SimDebt, 0, len(debts))
	active := make(map[uuid.UUID]bool, len(debts))
	missingRate := false
	for _, d := range debts {
		active[d.ID] = true
		if d.InterestRateMonthlyBps == nil {
			missingRate = true
		}
		simDebts = append(simDebts, finance.SimDebt{
			ID: d.ID, Name: d.Name, BalanceCents: d.OutstandingBalanceCents,
			RateMonthlyBps: d.InterestRateMonthlyBps, InstallmentAmountCents: d.InstallmentAmountCents,
		})
	}
	assumptions := make([]string, 0, 1)
	if missingRate {
		assumptions = append(assumptions, "taxa_ausente")
	}

	// validação de custom_order
	wantCustom := req.Strategy == "custom" || len(req.CustomOrder) > 0
	var customOrder []uuid.UUID
	if wantCustom {
		if req.Strategy == "custom" && len(req.CustomOrder) == 0 && len(simDebts) > 0 {
			return SimulateResult{}, ValidationError{Message: "custom_order é obrigatório para strategy custom"}
		}
		seen := make(map[uuid.UUID]bool, len(req.CustomOrder))
		for _, id := range req.CustomOrder {
			if !active[id] {
				return SimulateResult{}, ValidationError{Message: "custom_order contém dívida inexistente ou inativa"}
			}
			if seen[id] {
				return SimulateResult{}, ValidationError{Message: "custom_order contém dívida duplicada"}
			}
			seen[id] = true
		}
		if len(req.CustomOrder) > 0 && len(seen) != len(simDebts) {
			return SimulateResult{}, ValidationError{Message: "custom_order deve conter todas as dívidas ativas"}
		}
		customOrder = req.CustomOrder
	}

	// folga mensal: parcelas mínimas das dívidas vs (renda de referência − despesas médias)
	extraUsed := req.ExtraMonthlyCents
	var alert *string
	inputs, err := ScoreInputsFor(ctx, pool, householdID, today)
	if err != nil {
		return SimulateResult{}, err
	}
	if inputs.HasIncome {
		freeIncome := inputs.MonthlyIncomeCents - inputs.MonthlyExpenseCents
		if inputs.MonthlyDebtInstallmentsCents > freeIncome {
			extraUsed = 0
			msg := "As parcelas mínimas das dívidas excedem a folga mensal; simulação feita sem aporte extra."
			alert = &msg
		}
	}

	strategies := make(map[string]finance.SimResult, 3)
	keys := make([]string, 0, 3)

	av := finance.SimulateDebts(simDebts, finance.OrderForStrategy(simDebts, "avalanche"), extraUsed)
	av.Strategy = "avalanche"
	strategies["avalanche"] = av
	keys = append(keys, "avalanche")

	sn := finance.SimulateDebts(simDebts, finance.OrderForStrategy(simDebts, "snowball"), extraUsed)
	sn.Strategy = "snowball"
	strategies["snowball"] = sn
	keys = append(keys, "snowball")

	if wantCustom {
		cu := finance.SimulateDebts(simDebts, customOrder, extraUsed)
		cu.Strategy = "custom"
		strategies["custom"] = cu
		keys = append(keys, "custom")
	}

	bestInterest := keys[0]
	bestMonths := keys[0]
	for _, k := range keys[1:] {
		if betterInterest(strategies[k], strategies[bestInterest]) {
			bestInterest = k
		}
		if betterMonths(strategies[k], strategies[bestMonths]) {
			bestMonths = k
		}
	}
	var minInt, maxInt int64
	payable := 0
	for _, k := range keys {
		r := strategies[k]
		if r.Unpayable {
			continue
		}
		if payable == 0 || r.TotalInterestCents < minInt {
			minInt = r.TotalInterestCents
		}
		if payable == 0 || r.TotalInterestCents > maxInt {
			maxInt = r.TotalInterestCents
		}
		payable++
	}
	saved := int64(0)
	if payable >= 2 {
		saved = maxInt - minInt
	}

	return SimulateResult{
		Assumptions:    assumptions,
		Alert:          alert,
		ExtraRequested: req.ExtraMonthlyCents,
		ExtraUsed:      extraUsed,
		Strategies:     strategies,
		Comparison: SimComparison{
			BestByTotalInterest: bestInterest,
			BestByMonths:        bestMonths,
			InterestSavedCents:  saved,
		},
	}, nil
}
