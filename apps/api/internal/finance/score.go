package finance

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	ScoreVersion           = "v1"
	BandSaudavel           = "saudavel"
	BandAtencao            = "atencao"
	BandCritico            = "critico"
	MinCardPaymentPct      = 15
	DebtFallbackPct        = 5
	DebtFallbackFloorCents = 5000
)

type ScoreInputs struct {
	MonthlyIncomeCents           int64
	MonthlyExpenseCents          int64
	MonthlyDebtInstallmentsCents int64
	CardOutstandingCents         int64
	DebtOutstandingCents         int64
	BalanceTotalCents            int64
}

type ScoreComponent struct {
	Key         string  `json:"key"`
	Label       string  `json:"label"`
	Weight      int     `json:"weight"`
	Score       int     `json:"score"`
	Value       float64 `json:"value"`
	HasData     bool    `json:"has_data"`
	Explanation string  `json:"explanation"`
}

type ScoreResult struct {
	Score      int
	Band       string
	HasData    bool
	Components []ScoreComponent
}

// MinCardPayment: pagamento mínimo da fatura = 15% do saldo em aberto dos cartões (round half up).
func MinCardPayment(cardOutstandingCents int64) int64 {
	if cardOutstandingCents <= 0 {
		return 0
	}
	return (cardOutstandingCents*MinCardPaymentPct + 50) / 100
}

// DebtMinPayment: parcela mínima da dívida = installment_amount_cents ou 5% do saldo
// (mínimo R$ 50,00), sempre limitada ao saldo devedor.
func DebtMinPayment(installment *int64, balanceCents int64) int64 {
	if balanceCents <= 0 {
		return 0
	}
	var pay int64
	if installment != nil {
		pay = *installment
	} else {
		pay = (balanceCents*DebtFallbackPct + 50) / 100
		if pay < DebtFallbackFloorCents {
			pay = DebtFallbackFloorCents
		}
	}
	if pay > balanceCents {
		pay = balanceCents
	}
	if pay < 0 {
		pay = 0
	}
	return pay
}

func BandFor(score int) string {
	switch {
	case score >= 70:
		return BandSaudavel
	case score >= 40:
		return BandAtencao
	default:
		return BandCritico
	}
}

func BandRank(band string) int {
	switch band {
	case BandSaudavel:
		return 2
	case BandAtencao:
		return 1
	default:
		return 0
	}
}

func commitmentScore(r float64) int {
	return clampLinearScore(100*(0.50-r)/0.40, r <= 0.10, r >= 0.50)
}

func slackScore(r float64) int {
	return clampLinearScore(100*(r+0.10)/0.30, r >= 0.20, r <= -0.10)
}

func liquidityScore(r float64) int {
	return clampLinearScore(100*r/3.0, r >= 3, r <= 0)
}

func debtRatioScore(r float64) int {
	return clampLinearScore(100*(1-r), r <= 0, r >= 1)
}

func clampLinearScore(v float64, full, zero bool) int {
	if zero && !full {
		return 0
	}
	if full {
		return 100
	}
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	return int(math.Round(v))
}

func round4(r float64) float64 { return math.Round(r*10000) / 10000 }

func pct(r float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(r*100, 'f', 1, 64), ".", ",") + "%"
}

func decimal1(v float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(v, 'f', 1, 64), ".", ",")
}

func Score(in ScoreInputs) ScoreResult {
	income := float64(in.MonthlyIncomeCents)
	minCard := MinCardPayment(in.CardOutstandingCents)
	commitCents := float64(in.MonthlyDebtInstallmentsCents + minCard)

	// Componentes que dependem de dívidas/cartões só fazem sentido quando existe
	// algum compromisso cadastrado. Sem isso, ficam "sem dados" e não entram na
	// média (pesos redistribuídos entre os componentes válidos).
	hasDebtData := income > 0 && (in.MonthlyDebtInstallmentsCents > 0 || in.CardOutstandingCents > 0 || in.DebtOutstandingCents > 0)
	hasCommitments := in.MonthlyDebtInstallmentsCents > 0 || minCard > 0

	commitComp := ScoreComponent{
		Key: "comprometimento_renda", Label: "Comprometimento de renda", Weight: 30,
		Explanation: "Sem dívidas ou faturas em aberto cadastradas.",
	}
	if hasDebtData {
		rCommit := commitCents / income
		commitComp.HasData = true
		commitComp.Score = commitmentScore(rCommit)
		commitComp.Value = round4(rCommit)
		commitComp.Explanation = fmt.Sprintf("Parcelas de dívidas e pagamento mínimo das faturas comprometem %s da renda mensal.", pct(rCommit))
	}

	slackComp := ScoreComponent{
		Key: "folga_mensal", Label: "Folga mensal (3 meses)", Weight: 20,
		Explanation: "Sem despesas ou compromissos registrados para calcular a folga.",
	}
	if income > 0 && (in.MonthlyExpenseCents > 0 || hasCommitments) {
		rSlack := (income - float64(in.MonthlyExpenseCents) - commitCents) / income
		slackComp.HasData = true
		slackComp.Score = slackScore(rSlack)
		slackComp.Value = round4(rSlack)
		slackComp.Explanation = fmt.Sprintf("Sobra %s da renda de referência (média dos 3 meses anteriores) após despesas, parcelas e fatura mínima.", pct(rSlack))
	}

	liqComp := ScoreComponent{
		Key: "liquidez", Label: "Liquidez", Weight: 25,
		Explanation: "Sem despesas médias registradas para calcular a liquidez.",
	}
	if in.MonthlyExpenseCents > 0 {
		rLiq := float64(in.BalanceTotalCents) / float64(in.MonthlyExpenseCents)
		liqComp.HasData = true
		liqComp.Score = liquidityScore(rLiq)
		liqComp.Value = round4(rLiq)
		liqComp.Explanation = fmt.Sprintf("O saldo em contas cobre %s meses de despesas médias.", decimal1(rLiq))
	}

	debtComp := ScoreComponent{
		Key: "peso_dividas", Label: "Peso das dívidas", Weight: 25,
		Explanation: "Sem dívidas ou faturas em aberto cadastradas.",
	}
	if hasDebtData {
		totalDebt := float64(in.CardOutstandingCents + in.DebtOutstandingCents)
		rDebt := totalDebt / (income * 12)
		debtComp.HasData = true
		debtComp.Score = debtRatioScore(rDebt)
		debtComp.Value = round4(rDebt)
		debtComp.Explanation = fmt.Sprintf("As dívidas equivalem a %s da renda anual.", pct(rDebt))
	}

	components := []ScoreComponent{commitComp, slackComp, liqComp, debtComp}
	total, weightSum := 0, 0
	for _, c := range components {
		if !c.HasData {
			continue
		}
		total += c.Score * c.Weight
		weightSum += c.Weight
	}
	if weightSum == 0 {
		return ScoreResult{Components: components}
	}
	final := int(math.Round(float64(total) / float64(weightSum)))
	return ScoreResult{Score: final, Band: BandFor(final), HasData: true, Components: components}
}
