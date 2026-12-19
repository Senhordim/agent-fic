package finance

import (
	"sort"

	"github.com/google/uuid"
)

const MaxSimulationMonths = 600

type SimDebt struct {
	ID                     uuid.UUID
	Name                   string
	BalanceCents           int64
	RateMonthlyBps         *int
	InstallmentAmountCents *int64
}

type SimTimelinePoint struct {
	Month             int   `json:"month"`
	TotalBalanceCents int64 `json:"total_balance_cents"`
	InterestCents     int64 `json:"interest_cents"`
	PaidCents         int64 `json:"paid_cents"`
}

type SimDebtSummary struct {
	DebtID             uuid.UUID `json:"debt_id"`
	Name               string    `json:"name"`
	PayoffMonth        int       `json:"payoff_month"`
	TotalInterestCents int64     `json:"total_interest_cents"`
	TotalPaidCents     int64     `json:"total_paid_cents"`
}

type SimResult struct {
	Strategy           string             `json:"strategy"`
	Order              []uuid.UUID        `json:"order"`
	Months             int                `json:"months"`
	TotalInterestCents int64              `json:"total_interest_cents"`
	TotalPaidCents     int64              `json:"total_paid_cents"`
	Unpayable          bool               `json:"unpayable"`
	Timeline           []SimTimelinePoint `json:"timeline"`
	Debts              []SimDebtSummary   `json:"debts"`
}

// OrderForStrategy devolve a ordem de prioridade para "avalanche" (maior juros,
// empate por saldo desc) ou "snowball" (menor saldo, empate por juros desc).
// Desempate final por id (string) para determinismo.
func OrderForStrategy(debts []SimDebt, strategy string) []uuid.UUID {
	sorted := make([]SimDebt, len(debts))
	copy(sorted, debts)
	bps := func(d SimDebt) int {
		if d.RateMonthlyBps == nil {
			return 0
		}
		return *d.RateMonthlyBps
	}
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if strategy == "snowball" {
			if a.BalanceCents != b.BalanceCents {
				return a.BalanceCents < b.BalanceCents
			}
			if bps(a) != bps(b) {
				return bps(a) > bps(b)
			}
		} else {
			if bps(a) != bps(b) {
				return bps(a) > bps(b)
			}
			if a.BalanceCents != b.BalanceCents {
				return a.BalanceCents > b.BalanceCents
			}
		}
		return a.ID.String() < b.ID.String()
	})
	out := make([]uuid.UUID, len(sorted))
	for i, d := range sorted {
		out[i] = d.ID
	}
	return out
}

// SimulateDebts simula mês a mês a quitação das dívidas seguindo `order`.
// Orçamento mensal fixo = extraMonthlyCents + Σ parcelas mínimas iniciais
// (installment_amount_cents ou 5% do saldo inicial, piso R$ 50, limitado ao saldo).
// Parcelas mínimas são pagas em todas as dívidas ativas; o que sobra (aporte extra
// + mínimos liberados por dívidas quitadas) vai para a dívida priorizada, transbordando
// para a próxima. Juros mensais = round(saldo * bps / 10000).
func SimulateDebts(debts []SimDebt, order []uuid.UUID, extraMonthlyCents int64) SimResult {
	res := SimResult{
		Order:    make([]uuid.UUID, 0, len(debts)),
		Timeline: make([]SimTimelinePoint, 0),
		Debts:    make([]SimDebtSummary, 0, len(debts)),
	}
	if extraMonthlyCents < 0 {
		extraMonthlyCents = 0
	}
	if len(debts) == 0 {
		return res
	}

	byID := make(map[uuid.UUID]SimDebt, len(debts))
	for _, d := range debts {
		byID[d.ID] = d
	}
	// ordem final: ids informados (válidos) + restantes na ordem de entrada
	seen := map[uuid.UUID]bool{}
	fullOrder := make([]uuid.UUID, 0, len(debts))
	for _, id := range order {
		if _, ok := byID[id]; ok && !seen[id] {
			seen[id] = true
			fullOrder = append(fullOrder, id)
		}
	}
	for _, d := range debts {
		if !seen[d.ID] {
			fullOrder = append(fullOrder, d.ID)
		}
	}
	res.Order = fullOrder
	priority := make(map[uuid.UUID]int, len(fullOrder))
	for i, id := range fullOrder {
		priority[id] = i
	}

	type state struct {
		debt       SimDebt
		bps        int
		balance    int64
		minPayment int64
		payoff     int
		interest   int64
		paid       int64
	}
	states := make([]*state, len(debts))
	indexByID := make(map[uuid.UUID]*state, len(debts))
	var budget int64 = extraMonthlyCents
	for i, d := range debts {
		bps := 0
		if d.RateMonthlyBps != nil {
			bps = *d.RateMonthlyBps
		}
		st := &state{debt: d, bps: bps, balance: d.BalanceCents, minPayment: DebtMinPayment(d.InstallmentAmountCents, d.BalanceCents)}
		budget += st.minPayment
		states[i] = st
		indexByID[d.ID] = st
	}

	ordered := make([]*state, len(fullOrder))
	for i, id := range fullOrder {
		ordered[i] = indexByID[id]
	}

	anyPositive := func() bool {
		for _, st := range ordered {
			if st.balance > 0 {
				return true
			}
		}
		return false
	}

	month := 0
	for anyPositive() && month < MaxSimulationMonths {
		month++
		var totalBalance, monthInterest, monthPaid int64

		// 1) juros sobre saldos positivos
		for _, st := range ordered {
			if st.balance <= 0 {
				continue
			}
			interest := (st.balance*int64(st.bps) + 5000) / 10000
			st.balance += interest
			st.interest += interest
			monthInterest += interest
		}

		// 2) mínimos de cada dívida ativa
		remainingBudget := budget
		for _, st := range ordered {
			if st.balance <= 0 {
				continue
			}
			pay := st.minPayment
			if pay > st.balance {
				pay = st.balance
			}
			st.balance -= pay
			st.paid += pay
			remainingBudget -= pay
			monthPaid += pay
			if st.balance == 0 && st.payoff == 0 {
				st.payoff = month
			}
		}

		// 3) sobra para a dívida priorizada, transbordando para a próxima
		for _, st := range ordered {
			if remainingBudget <= 0 {
				break
			}
			if st.balance <= 0 {
				continue
			}
			pay := remainingBudget
			if pay > st.balance {
				pay = st.balance
			}
			st.balance -= pay
			st.paid += pay
			remainingBudget -= pay
			monthPaid += pay
			if st.balance == 0 && st.payoff == 0 {
				st.payoff = month
			}
		}

		for _, st := range ordered {
			totalBalance += st.balance
		}
		res.Timeline = append(res.Timeline, SimTimelinePoint{
			Month: month, TotalBalanceCents: totalBalance, InterestCents: monthInterest, PaidCents: monthPaid,
		})
		res.TotalInterestCents += monthInterest
		res.TotalPaidCents += monthPaid
	}

	res.Months = month
	res.Unpayable = anyPositive()
	res.Debts = make([]SimDebtSummary, 0, len(states))
	for _, st := range ordered {
		if st.balance > 0 && st.payoff == 0 {
			st.payoff = month
		}
		res.Debts = append(res.Debts, SimDebtSummary{
			DebtID: st.debt.ID, Name: st.debt.Name, PayoffMonth: st.payoff,
			TotalInterestCents: st.interest, TotalPaidCents: st.paid,
		})
	}
	return res
}
